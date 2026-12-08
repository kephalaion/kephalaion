package replica

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/kephalaion/kephalaion/internal/contract"
	"github.com/kephalaion/kephalaion/internal/frontmatter"
	"github.com/kephalaion/kephalaion/internal/sections"
)

// Der Volltextindex über docs/ (Task 033, docs/indizierung.md, „Der Index:
// FTS5 im Node“): je Abschnitt eines Markdown-Dokuments unter docs/ eine
// Zeile in sections und eine in sections_fts (FTS5, porter unicode61) mit
// derselben rowid. Er wird in apply nachgezogen, in derselben Transaktion,
// in der die Zeilen geschrieben werden — so passt er immer zur Replica.
// Nicht im Index sind index.md, docs/README.md und Mahnungen
// (contract.IsSystemDoc), Löschmarken und Dokumente außerhalb von docs/.

// KeySectionsVersion ist der Schlüssel der Fassung der Zerlegung in db_info
// (sections.Version). Weicht sie ab, baut apply den Index neu.
const KeySectionsVersion = "sections_version"

// indexSchema ist das DDL des Index, Teil von schema.
const indexSchema = `
CREATE TABLE sections (
  id          INTEGER PRIMARY KEY,
  doc_id      TEXT NOT NULL,
  collection  TEXT NOT NULL,
  name        TEXT NOT NULL,
  ord         INTEGER NOT NULL,
  anchor      TEXT NOT NULL,
  heading     TEXT NOT NULL,
  headings    TEXT NOT NULL,
  title       TEXT NOT NULL,
  description TEXT NOT NULL
);
CREATE INDEX sections_doc ON sections(doc_id);
CREATE INDEX sections_name ON sections(collection, name);
CREATE VIRTUAL TABLE sections_fts USING fts5(title, headings, questions, description, hints, body, heading, idents,
  tokenize = 'porter unicode61');
CREATE VIRTUAL TABLE docs_fts USING fts5(title, questions, description, hints, tokenize = 'porter unicode61');
`

// Die Spalten von sections_fts (Fassung 2 der Zerlegung, Task 046): title,
// questions, description und hints gehören dem Dokument und stehen an jedem
// Abschnitt; headings sind die Überschriften über dem Abschnitt, heading
// seine eigene, body sein Text, idents die Bezeichner aus Überschrift und
// Text in zusätzlichen Formen (identIndexText). Neue Spalten kommen hinten
// dazu: Ein älteres Binary schreibt seine Spalten mit Namen und läuft weiter.
//
// docs_fts (Fassung 3, Task 053) hält je Dokument eine Zeile nur mit seinen
// Feldern, die Dokumentzeile; ihre rowid ist die id seines ersten Abschnitts.
// Ihr bm25-Rang hängt nicht an der Länge eines Abschnitts (SearchParams.
// DocFields, „document“). sections_fts bleibt, wie sie ist: Was eine Anfrage
// trifft und wie sie ohne DocFields ordnet, ändert die Dokumentzeile nicht.
//
// Ein Binary der Fassung 2 kennt docs_fts nicht. Baut es den Index neu,
// schreibt es Fassung 2, und der Neubau hier folgt aus der Fassung. Leert es
// die Replica aber (reset), leert es nur sections und sections_fts und lässt
// die Fassung 3 stehen: Die Dokumentzeilen stehen dann ohne ihren Abschnitt
// da, und die ids in sections beginnen wieder bei 1. Solche verwaisten
// Dokumentzeilen erkennt ensureIndex (qDocRowsOrphaned) und baut neu.

// qDocRowsOrphaned fragt, ob eine Dokumentzeile verwaist ist: An ihrer rowid
// steht kein erster Abschnitt eines Dokuments.
const qDocRowsOrphaned = `SELECT EXISTS (SELECT 1 FROM docs_fts d
	LEFT JOIN sections s ON s.id = d.rowid AND s.ord = 0 WHERE s.id IS NULL)`

// qIndexDrop entfernt den Index; ensureIndex legt ihn danach mit indexSchema
// neu an, so folgt das Schema der Fassung der Zerlegung.
const qIndexDrop = `DROP TABLE IF EXISTS sections_fts; DROP TABLE IF EXISTS docs_fts; DROP TABLE IF EXISTS sections`

// qIndexOptimize legt die Segmente des Index zu einem zusammen: nach einem
// Neubau, der sonst viele kleine hinterließe, und nach einem Abgleich, der
// den Index geändert hat (tidyIndex). docs_fts geht mit: Jede Transaktion,
// die sections_fts schreibt, schreibt auch dort.
const qIndexOptimize = `INSERT INTO sections_fts(sections_fts) VALUES('optimize');
	INSERT INTO docs_fts(docs_fts) VALUES('optimize')`

// qIndexStructure liest die Strukturzeile von sections_fts: FTS5 hält sie
// unter der rowid 10 in sections_fts_data, mit Zahl der Ebenen und Segmente.
const qIndexStructure = `SELECT block FROM sections_fts_data WHERE id = 10`

const (
	qSecInsert = `INSERT INTO sections (doc_id, collection, name, ord, anchor, heading, headings, title, description)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	qFTSInsert = `INSERT INTO sections_fts (rowid, title, headings, questions, description, hints, body, heading, idents)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	qDocFTSInsert  = `INSERT INTO docs_fts (rowid, title, questions, description, hints) VALUES (?, ?, ?, ?, ?)`
	qDocFTSDelDoc  = `DELETE FROM docs_fts WHERE rowid IN (SELECT id FROM sections WHERE doc_id = ?)`
	qDocFTSDelOf   = `DELETE FROM docs_fts WHERE rowid IN (SELECT id FROM sections WHERE collection = ?)`
	qDocFTSDelAll  = `DELETE FROM docs_fts`
	qFTSDeleteDoc  = `DELETE FROM sections_fts WHERE rowid IN (SELECT id FROM sections WHERE doc_id = ?)`
	qSecDeleteDoc  = `DELETE FROM sections WHERE doc_id = ?`
	qFTSDeleteOf   = `DELETE FROM sections_fts WHERE rowid IN (SELECT id FROM sections WHERE collection = ?)`
	qSecDeleteOf   = `DELETE FROM sections WHERE collection = ?`
	qFTSDeleteAll  = `DELETE FROM sections_fts`
	qSecDeleteAll  = `DELETE FROM sections`
	qInfoSet       = `INSERT INTO db_info (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`
	qInfoGet       = `SELECT COALESCE((SELECT value FROM db_info WHERE key = ?), '')`
	qDocsIndexable = `SELECT ` + documentColumns + ` FROM documents
		WHERE deleted = 0 AND name >= 'docs/' AND name < 'docs0'`
)

// indexable sagt, ob eine Zeile in den Index gehört: ein lebendes
// Markdown-Dokument unter docs/, das nicht dem System gehört.
func indexable(row contract.Row) bool {
	return !row.Deleted && row.Content != nil && contract.InDocs(row.Name) && frontmatter.IsMarkdown(row.Name) &&
		!contract.IsSystemDoc(row.Name, row.UpdatedBy)
}

// reindexRow zieht den Index für eine geschriebene Zeile nach: Die
// Abschnitte der id gehen, und ist die Zeile indizierbar, kommen ihre neuen
// — so folgt der Index Änderung, Löschmarke und Umbenennen.
func reindexRow(ctx context.Context, tx *sql.Tx, row contract.Row) error {
	for _, q := range []string{qDocFTSDelDoc, qFTSDeleteDoc, qSecDeleteDoc} {
		if _, err := tx.ExecContext(ctx, q, row.ID); err != nil {
			return fmt.Errorf("Index für %s leeren: %w", row.Name, err)
		}
	}
	if !indexable(row) {
		return nil
	}
	d := sections.Parse(row.Name, *row.Content)
	questions, hints := strings.Join(d.Questions, "\n"), strings.Join(d.Hints, "\n")
	for i, s := range d.Sections {
		path := s.Headings
		if path == nil {
			path = []string{}
		}
		hs, err := json.Marshal(path)
		if err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, qSecInsert, row.ID, row.Collection, row.Name, i, s.Anchor, s.Heading, string(hs),
			d.Title, d.Description)
		if err != nil {
			return fmt.Errorf("Index für %s schreiben: %w", row.Name, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		if i == 0 {
			if _, err := tx.ExecContext(ctx, qDocFTSInsert, id, d.Title, questions, d.Description, hints); err != nil {
				return fmt.Errorf("Index für %s schreiben: %w", row.Name, err)
			}
		}
		var parents []string
		if len(s.Headings) > 0 && s.Heading != "" {
			parents = s.Headings[:len(s.Headings)-1]
		}
		if _, err := tx.ExecContext(ctx, qFTSInsert, id, d.Title, strings.Join(parents, "\n"), questions,
			d.Description, hints, s.Body, s.Heading, identIndexText(s.Heading+"\n"+s.Body)); err != nil {
			return fmt.Errorf("Index für %s schreiben: %w", row.Name, err)
		}
	}
	return nil
}

// dropIndexOf entfernt die Abschnitte einer Collection.
func dropIndexOf(ctx context.Context, tx *sql.Tx, collection string) error {
	for _, q := range []string{qDocFTSDelOf, qFTSDeleteOf, qSecDeleteOf} {
		if _, err := tx.ExecContext(ctx, q, collection); err != nil {
			return fmt.Errorf("Index von %s entfernen: %w", collection, err)
		}
	}
	return nil
}

// dropIndex leert den Index. Zuerst bringt es ihn auf die Fassung dieses
// Binarys: Eine Replica aus einer älteren Fassung kennt docs_fts noch nicht.
func dropIndex(ctx context.Context, tx *sql.Tx) error {
	if err := ensureIndex(ctx, tx); err != nil {
		return err
	}
	for _, q := range []string{qDocFTSDelAll, qFTSDeleteAll, qSecDeleteAll} {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("Index leeren: %w", err)
		}
	}
	return nil
}

// EnsureIndex bringt den Index auf die Fassung dieses Binarys, wie es der
// nächste Abgleich täte (ensureIndex) — für das Messprogramm, das eine Kopie
// einer Replica ohne Hub misst.
func (r *Replica) EnsureIndex(ctx context.Context) error {
	return r.inTx(ctx, func(tx *sql.Tx) error { return ensureIndex(ctx, tx) })
}

// ensureIndex baut den Index aus den Zeilen der Replica neu, wenn die
// Fassung der Zerlegung in db_info nicht die dieses Binarys ist, und schreibt
// die Fassung. Die Tabellen entstehen dabei neu aus indexSchema; danach
// werden die Segmente zusammengelegt. Neu baut es auch bei passender Fassung,
// wenn Dokumentzeilen verwaist sind (qDocRowsOrphaned): Jeder Schreibvorgang
// am Index beginnt hier, so schreibt keiner neben veraltete Dokumentzeilen.
func ensureIndex(ctx context.Context, tx *sql.Tx) error {
	var have string
	if err := tx.QueryRowContext(ctx, qInfoGet, KeySectionsVersion).Scan(&have); err != nil {
		return fmt.Errorf("db_info lesen: %w", err)
	}
	want := strconv.Itoa(sections.Version)
	if have == want {
		var orphaned int
		if err := tx.QueryRowContext(ctx, qDocRowsOrphaned).Scan(&orphaned); err != nil {
			return fmt.Errorf("Index prüfen: %w", err)
		}
		if orphaned == 0 {
			return nil
		}
	}
	for _, q := range []string{qIndexDrop, indexSchema} {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("Index neu anlegen: %w", err)
		}
	}
	rows, err := tx.QueryContext(ctx, qDocsIndexable)
	if err != nil {
		return fmt.Errorf("Dokumente lesen: %w", err)
	}
	var docs []contract.Row
	for rows.Next() {
		d, err := scanDocument(rows)
		if err != nil {
			rows.Close()
			return err
		}
		docs = append(docs, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, d := range docs {
		if err := reindexRow(ctx, tx, d); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, qIndexOptimize); err != nil {
		return fmt.Errorf("Index zusammenlegen: %w", err)
	}
	if _, err := tx.ExecContext(ctx, qInfoSet, KeySectionsVersion, want); err != nil {
		return fmt.Errorf("db_info schreiben: %w", err)
	}
	return nil
}

// querier ist, was indexSegments zum Lesen braucht: *sql.DB, *sql.Conn
// oder *sql.Tx.
type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// indexSegments liefert die Zahl der Segmente von sections_fts aus ihrer
// Strukturzeile (FTS5, fts5StructureDecode): vier Bytes Cookie, bei der
// Fassung 2 vier Bytes Kennung, dann als Varint die Zahl der Ebenen und die
// der Segmente. Ohne Strukturzeile (leerer, nie beschriebener Index) 0.
// Jeder Schreibvorgang hinterlässt ein neues kleines Segment; FTS5 legt sie
// nur stufenweise zusammen, so dass sich ohne Zusammenlegen Segmente und
// alte Einträge sammeln und die Suche langsamer wird.
func indexSegments(ctx context.Context, q querier) (int, error) {
	var block []byte
	err := q.QueryRowContext(ctx, qIndexStructure).Scan(&block)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("Struktur des Index lesen: %w", err)
	}
	if len(block) < 4 {
		return 0, fmt.Errorf("Struktur des Index: %d Bytes", len(block))
	}
	b := block[4:]
	if len(b) >= 4 && b[0] == 0xff && b[1] == 0 && b[2] == 0 && b[3] == 1 {
		b = b[4:]
	}
	if _, n := ftsVarint(b); n > 0 {
		if segs, m := ftsVarint(b[n:]); m > 0 {
			return int(segs), nil
		}
	}
	return 0, fmt.Errorf("Struktur des Index nicht lesbar")
}

// ftsVarint liest eine Varint wie SQLite: Gruppen zu sieben Bit, das hohe
// Bit sagt, dass eine folgt; das neunte Byte zählt mit allen acht Bit. n ist
// die Zahl der gelesenen Bytes, 0 bei zu kurzem Puffer.
func ftsVarint(b []byte) (v uint64, n int) {
	for i := 0; i < len(b) && i < 9; i++ {
		if i == 8 {
			return v<<8 | uint64(b[i]), 9
		}
		v = v<<7 | uint64(b[i]&0x7f)
		if b[i]&0x80 == 0 {
			return v, i + 1
		}
	}
	return 0, 0
}

// identIndexText liefert die Bezeichner eines Textes in den Formen, die der
// Tokenizer sonst nicht sähe: zusammengeschrieben (CACHE_FLUSH_LIMIT →
// cacheflushlimit, so trifft der ganze Bezeichner) und in Teilwörtern
// (OrderLineService → order line service, so treffen seine Teile). Je Form eine
// Zeile, jede einmal.
func identIndexText(text string) string {
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, f := range strings.Fields(text) {
		tok := strings.TrimFunc(f, func(r rune) bool { return !isWordRune(r) })
		if tok == "" || !isIdent(tok) {
			continue
		}
		for _, form := range identForms(tok) {
			add(form)
		}
	}
	return strings.Join(out, "\n")
}

// indexMaxSegments ist die Schwelle des Zusammenlegens (Task 051,
// docs/indizierung.md, „Zusammenlegen nach dem Abgleich“): Hat sections_fts
// nach einem Abgleich mehr Segmente, legt der Node sie zu einem zusammen.
// Gemessen an einer Kopie der echten Replica kostet schon ein zweites,
// kleines Segment die Suche fast das Dreifache; die Schwelle ist deshalb
// eins, und jeder Abgleich, der den Index ändert, schließt mit optimize.
const indexMaxSegments = 1

// tidyIndex legt die Segmente von sections_fts zu einem zusammen (FTS5
// optimize), wenn es mehr als indexMaxSegments sind; merged sagt, ob es das
// tat. Der Abgleich ruft es nach seinen Seiten (syncHub), auch wenn keine Seite
// den Index geändert hat: Segmente kommen nur durch Schreiben in den Index
// dazu, ein Abgleich ohne Änderung findet also höchstens die Schwelle und tut
// nichts — außer bei einer schon zerfallenen Replica, etwa von einem älteren
// Binary, die er so einmal ganz zusammenlegt.
//
// Gezählt wird ohne Transaktion; erst über der Schwelle nimmt tidyIndex die
// Schreibsperre, in einer eigenen Transaktion, die zuerst den Eintrag prüft
// (checkOwner) und neu zählt. Lesen geht währenddessen weiter.
func (r *Replica) tidyIndex(ctx context.Context) (merged bool, err error) {
	n, err := indexSegments(ctx, r.db)
	if err != nil || n <= indexMaxSegments {
		return false, err
	}
	err = r.inTx(ctx, func(tx *sql.Tx) error {
		if err := r.checkOwner(ctx, tx); err != nil {
			return err
		}
		// Eine Replica aus einer älteren Fassung kennt docs_fts noch nicht;
		// der Neubau legt schon zusammen.
		if err := ensureIndex(ctx, tx); err != nil {
			return err
		}
		if n, err = indexSegments(ctx, tx); err != nil || n <= indexMaxSegments {
			return err
		}
		if _, err := tx.ExecContext(ctx, qIndexOptimize); err != nil {
			return fmt.Errorf("Index zusammenlegen: %w", err)
		}
		merged = true
		return nil
	})
	return merged, err
}
