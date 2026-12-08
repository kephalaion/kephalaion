package replica

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/kephalaion/kephalaion/internal/fusion"
	"github.com/kephalaion/kephalaion/internal/sections"
)

// Suche im Volltextindex über docs/ (Task 033, Task 046, index.go): FTS5 mit
// bm25(), Teilanfragen je Formulierung (query.go), zusammengeführt per
// gewichteter RRF (internal/fusion); Gewichte und Parameter nach Messung
// (docs/indizierung.md, „Suche messen“).

// MaxQueryWords begrenzt die Wörter einer Anfrage; der Rest fällt weg.
const MaxQueryWords = 32

// SearchParams sind die freien Parameter der Suche. Werkzeug und
// Messprogramm (tools/searcheval) gehen denselben Weg; die Standardwerte
// (DefaultSearchParams) sind die gemessenen. Die JSON-Namen sind die des
// Messprogramms (-params).
type SearchParams struct {
	// Weights sind die Gewichte der Spalten von sections_fts in bm25().
	Weights ColumnWeights `json:"weights"`
	// LeadDoc und OtherDoc sind die Faktoren, mit denen die Felder des
	// Dokuments (title, questions, description, hints) in den Rang eines
	// Abschnitts eingehen: beim ersten Abschnitt LeadDoc, sonst OtherDoc.
	// So heben sie nicht jeden Abschnitt eines Dokuments gleich.
	LeadDoc  float64 `json:"lead_doc"`
	OtherDoc float64 `json:"other_doc"`
	// DocFields sagt, woraus der Rang der Felder des Dokuments kommt (Task
	// 053): DocFieldsSection aus der Zeile des Abschnitts, wie bis dahin —
	// bm25 normiert über die Länge der ganzen Zeile, ein kurzer Abschnitt
	// bekommt aus denselben Feldern mehr als ein langer. DocFieldsDocument
	// nimmt den Rang der Dokumentzeile (docs_fts), in der nur die Felder
	// stehen; er ist in jedem Abschnitt des Dokuments gleich. Welche
	// Abschnitte eine Teilanfrage trifft, ändert keiner der Werte.
	// Leer gilt als DocFieldsSection. Steht der Index nicht auf der Fassung
	// dieses Binarys (Replica aus Fassung 2 vor dem nächsten Schreiben, mit
	// oder ohne docs_fts), ordnet DocFieldsDocument wie DocFieldsSection.
	DocFields string `json:"doc_fields"`
	// MaxHitsPerDocument ist, wie viele Abschnitte eines Dokuments eine
	// Liste höchstens trägt.
	MaxHitsPerDocument int `json:"max_hits_per_document"`
	// NearBest und NearBestMax sind der zweite Durchgang der Auswahl (Task
	// 052): Über MaxHitsPerDocument hinaus nimmt die Liste noch bis zu
	// NearBestMax weitere Abschnitte eines Dokuments, deren Wert in der
	// Fusion mindestens NearBest mal so hoch ist wie der seines besten
	// Abschnitts; sie stehen an ihrem Platz in der Fusion. NearBest 0 schaltet
	// den zweiten Durchgang ab.
	NearBest    float64 `json:"near_best"`
	NearBestMax int     `json:"near_best_max"`
	// Also und AlsoMax (Task 053): Ein Treffer nennt bis zu AlsoMax weitere
	// Abschnitte seines Dokuments, deren Wert in der Fusion mindestens Also
	// mal so hoch ist wie seiner (Hit.Also). Sie belegen keinen Platz, die
	// Rangfolge bleibt. Also 0 schaltet es ab.
	Also    float64 `json:"also"`
	AlsoMax int     `json:"also_max"`
	// StopWords: Füllwörter fallen aus der Anfrage, nie alle.
	StopWords bool `json:"stop_words"`
	// WeightAll, WeightAny und WeightIdent sind die Gewichte der
	// Teilanfragen in der Fusion: alle Begriffe (AND), irgendeiner (OR),
	// nur die Bezeichner als Phrase.
	WeightAll   float64 `json:"weight_all"`
	WeightAny   float64 `json:"weight_any"`
	WeightIdent float64 `json:"weight_ident"`
	// IdentParts: Die OR-Anfrage trägt auch die Teilwörter der Bezeichner.
	IdentParts bool `json:"ident_parts"`
	// IdentForms: Ein Bezeichner trifft auch seine Formen in der Spalte
	// idents (zusammengeschrieben, Teilwörter von camelCase).
	IdentForms bool `json:"ident_forms"`
	// IdentFirst: Treffer der Bezeichner-Anfrage stehen vor allen anderen.
	IdentFirst bool `json:"ident_first"`
	// RRFK ist k der Reciprocal Rank Fusion.
	RRFK float64 `json:"rrf_k"`
	// Depth ist, wie viele Abschnitte je Teilanfrage in die Fusion gehen.
	Depth int `json:"depth"`
	// FirstQuery ist der Faktor der ersten Formulierung, wenn es mehrere
	// gibt; die übrigen zählen mit 1.
	FirstQuery float64 `json:"first_query"`
}

// Die Werte von SearchParams.DocFields.
const (
	DocFieldsSection  = "section"
	DocFieldsDocument = "document"
)

// ColumnWeights sind die Gewichte der Spalten von sections_fts.
type ColumnWeights struct {
	Title       float64 `json:"title"`
	Headings    float64 `json:"headings"`
	Questions   float64 `json:"questions"`
	Description float64 `json:"description"`
	Hints       float64 `json:"hints"`
	Body        float64 `json:"body"`
	Heading     float64 `json:"heading"`
	Idents      float64 `json:"idents"`
}

// DefaultSearchParams liefert die Standardwerte der Suche, gewählt am
// Goldset auf dem Dev-Split (docs/indizierung.md, „Suche messen“): die eigene
// Überschrift, Titel und questions hoch, die Überschriften darüber und
// description niedrig, der Text halb; die Felder des Dokuments zählen in
// jedem Abschnitt halb, mit dem Rang der Dokumentzeile (Task 053); ein
// Abschnitt je Dokument, der einen weiteren nennt, dessen Wert in der Fusion
// 0,3 des seinen erreicht (Task 053); alle Begriffe zugleich vor irgendeinem.
func DefaultSearchParams() SearchParams {
	return SearchParams{
		Weights: ColumnWeights{Title: 8, Headings: 1, Questions: 8, Description: 1, Hints: 3, Body: 0.5, Heading: 8,
			Idents: 0},
		LeadDoc:            0.5,
		OtherDoc:           0.5,
		DocFields:          DocFieldsDocument,
		MaxHitsPerDocument: 1,
		NearBest:           0,
		NearBestMax:        1,
		Also:               0.3,
		AlsoMax:            1,
		StopWords:          true,
		WeightAll:          1,
		WeightAny:          0.5,
		WeightIdent:        1,
		IdentParts:         true,
		IdentForms:         true,
		RRFK:               1,
		Depth:              50,
		FirstQuery:         3,
	}
}

// searchColumns sind die Spalten eines Treffers aus sections (Alias s).
const searchColumns = `s.id, s.name, s.anchor, s.heading, s.headings, s.title, s.description`

// searchSQL ist die Anfrage an den Index mit den Gewichten aus p: der Rang
// des Abschnitts aus seinen eigenen Spalten, dazu der Rang aus den Feldern
// des Dokuments mit LeadDoc beim ersten Abschnitt, sonst OtherDoc. bm25()
// ist negativ, kleiner ist besser. Woher der Rang der Felder kommt, sagt
// p.DocFields; docMatch sagt, dass die Anfrage vor der Teilanfrage noch
// deren Begriffe mit OR für die Dokumentzeilen erwartet.
//
// CROSS JOIN legt die Reihenfolge des Joins fest, SQLite ordnet ihn dann
// nicht um: FTS5 liefert die Treffer der Teilanfrage in einem Durchgang,
// sections kommt je Treffer über die id dazu. Mit JOIN nimmt SQLite sections
// als äußere Schleife und fragt FTS5 je Abschnitt der Collection neu; bei
// häufigen Begriffen wächst die Arbeit dann quadratisch mit der Zahl der
// Abschnitte. Zeilen, Reihenfolge und Rang sind in beiden Fällen dieselben
// (TestSearchJoinOrder).
func searchSQL(p SearchParams) (query string, docMatch bool, err error) {
	w := p.Weights
	own := fmt.Sprintf(`bm25(sections_fts, 0, %g, 0, 0, 0, %g, %g, %g)`, w.Headings, w.Body, w.Heading, w.Idents)
	doc := fmt.Sprintf(`bm25(sections_fts, %g, 0, %g, %g, %g, 0, 0, 0)`, w.Title, w.Questions, w.Description, w.Hints)
	factor := fmt.Sprintf(`(CASE WHEN s.ord = 0 THEN %g ELSE %g END)`, p.LeadDoc, p.OtherDoc)
	const where = `s.collection = ? AND s.name >= ? AND s.name < ?`
	switch p.DocFields {
	case "", DocFieldsSection:
		return `SELECT ` + searchColumns + `
	FROM sections_fts CROSS JOIN sections s ON s.id = sections_fts.rowid
	WHERE sections_fts MATCH ? AND ` + where + `
	ORDER BY ` + own + `
		+ ` + factor + ` * ` + doc + `, s.name, s.ord
	LIMIT ?`, false, nil
	case DocFieldsDocument:
		// Die Dokumentzeile trägt die rowid des ersten Abschnitts ihres
		// Dokuments. Trifft sie keinen Begriff, zählen die Felder nicht.
		return `WITH d AS MATERIALIZED (SELECT s0.doc_id AS doc_id, ` + fmt.Sprintf(`bm25(docs_fts, %g, %g, %g, %g)`, w.Title,
			w.Questions, w.Description, w.Hints) + ` AS doc
		FROM docs_fts JOIN sections s0 ON s0.id = docs_fts.rowid WHERE docs_fts MATCH ?)
	SELECT ` + searchColumns + `
	FROM sections_fts CROSS JOIN sections s ON s.id = sections_fts.rowid LEFT JOIN d ON d.doc_id = s.doc_id
	WHERE sections_fts MATCH ? AND ` + where + `
	ORDER BY ` + own + `
		+ ` + factor + ` * COALESCE(d.doc, 0), s.name, s.ord
	LIMIT ?`, true, nil
	}
	return "", false, fmt.Errorf("Suche: doc_fields %q: erwartet %s oder %s", p.DocFields, DocFieldsSection,
		DocFieldsDocument)
}

// qExcerpt ist der Auszug eines Abschnitts zu einer Anfrage. Er wird nur für
// die Treffer der Antwort gebildet: snippet() je Zeile vor dem Sortieren
// kostete bei einer breiten Anfrage den größten Teil der Zeit.
const qExcerpt = `SELECT snippet(sections_fts, 5, '', '', '…', 24) FROM sections_fts
	WHERE sections_fts MATCH ? AND rowid = ?`

// Hit ist ein Treffer: ein Abschnitt mit den Feldern seines Dokuments.
type Hit struct {
	Name        string
	Anchor      string
	Heading     string
	Headings    []string
	Title       string
	Description string
	Excerpt     string
	// Text ist der Abschnitt, wie read mit section ihn liefert, nur bei den
	// ersten Treffern (AttachText); Truncated sagt, dass er an einer
	// Zeilengrenze gekürzt ist.
	Text      string
	Truncated bool
	// Also sind weitere Abschnitte desselben Dokuments nahe an diesem
	// Treffer, die nicht selbst in der Liste stehen (SearchParams.Also).
	Also []SectionRef
	// id und match: die Zeile im Index und die Anfrage, die sie fand — für
	// den Auszug.
	id    int64
	match string
}

func (h Hit) key() string { return h.Name + "#" + h.Anchor }

// SectionRef nennt einen Abschnitt im Dokument eines Treffers: Überschrift
// und Anker, wie read mit section ihn nimmt.
type SectionRef struct {
	Heading string
	Anchor  string
}

// Search sucht in den Abschnitten einer Collection unter prefix (ein
// Verzeichnis mit '/' am Ende, mindestens docs/) nach den Formulierungen
// queries: je Formulierung die Teilanfragen aus parseQuery, jede eine Liste
// nach bm25(), alle Listen aller Formulierungen zusammengeführt per
// gewichteter RRF (fusion.RRF), die erste Formulierung mit p.FirstQuery.
// Höchstens limit Treffer, von einem Dokument höchstens p.MaxHitsPerDocument
// und dazu im zweiten Durchgang bis zu p.NearBestMax Abschnitte nahe an
// seinem besten (p.NearBest, Wert in der Fusion). Mit p.Also nennt ein
// Treffer weitere Abschnitte seines Dokuments, die nicht in der Liste stehen
// (Hit.Also). Formulierungen ohne Wort zählen nicht.
//
// extra sind weitere Listen in derselben Fusion, etwa die der semantischen
// Suche (Task 048): Schlüssel name#anchor nach Rang, mit eigenem Gewicht.
// Sie gehen vor dem Vorrang der Bezeichner und vor MaxHitsPerDocument in die
// RRF; ein Abschnitt, den nur eine von ihnen fand, bekommt seine Felder aus
// dem Index, ein Schlüssel, den der Index unter prefix nicht kennt, fällt
// weg. Das Werkzeug search übergibt keine; ohne extra ist das Ergebnis
// dasselbe wie vorher.
func (r *Replica) Search(ctx context.Context, collection, prefix string, queries []string, limit int,
	p SearchParams, extra ...fusion.List) ([]Hit, error) {
	out := []Hit{}
	if limit <= 0 {
		return out, nil
	}
	hi := prefix[:len(prefix)-1] + "0"
	found := map[string]Hit{}
	identKeys := map[string]bool{}
	var lists []fusion.List
	if p.DocFields == DocFieldsDocument {
		ok, err := r.hasDocumentRows(ctx)
		if err != nil {
			return nil, err
		}
		if !ok {
			p.DocFields = DocFieldsSection
		}
	}
	query, withDoc, err := searchSQL(p)
	if err != nil {
		return nil, err
	}
	// anyOf ist die Teilanfrage mit OR statt AND: Die Dokumentzeile trägt nur
	// die Felder des Dokuments, alle Begriffe zugleich stehen dort selten.
	run := func(match, anyOf string, weight float64) ([]string, error) {
		if match == "" || weight <= 0 {
			return nil, nil
		}
		args := []any{match, collection, prefix, hi, max(p.Depth, limit)}
		if withDoc {
			args = append([]any{anyOf}, args...)
		}
		hits, err := r.match(ctx, query, match, args...)
		if err != nil {
			return nil, err
		}
		keys := make([]string, len(hits))
		for i, h := range hits {
			keys[i] = h.key()
			if _, ok := found[keys[i]]; !ok {
				found[keys[i]] = h
			}
		}
		lists = append(lists, fusion.List{Weight: weight, Keys: keys})
		return keys, nil
	}
	var parsed []parsedQuery
	for _, q := range queries {
		if pq := parseQuery(q, p.StopWords); len(pq.terms) > 0 {
			parsed = append(parsed, pq)
		}
	}
	for i, pq := range parsed {
		f := 1.0
		if i == 0 && len(parsed) > 1 {
			f = p.FirstQuery
		}
		if _, err := run(pq.allMatch(p.IdentForms), pq.anyMatch(false, p.IdentForms), f*p.WeightAll); err != nil {
			return nil, err
		}
		ident := pq.identMatch(p.IdentForms)
		keys, err := run(ident, ident, f*p.WeightIdent)
		if err != nil {
			return nil, err
		}
		for _, k := range keys {
			identKeys[k] = true
		}
		anyOf := pq.anyMatch(p.IdentParts, p.IdentForms)
		if _, err := run(anyOf, anyOf, f*p.WeightAny); err != nil {
			return nil, err
		}
	}
	keys, score := fusion.RRFScores(p.RRFK, append(lists, extra...)...)
	if p.IdentFirst && len(identKeys) > 0 {
		sort.SliceStable(keys, func(i, j int) bool { return identKeys[keys[i]] && !identKeys[keys[j]] })
	}
	// Erster Durchgang: je Dokument die besten MaxHitsPerDocument Abschnitte,
	// in der Reihenfolge der Fusion; bestOf ist der Wert des besten. Zweiter
	// Durchgang, im selben Lauf: Ein weiterer Abschnitt nahe am besten seines
	// Dokuments bekommt seinen Platz, bis limit voll ist.
	perDoc, nearDoc := map[string]int{}, map[string]int{}
	bestOf := map[string]float64{}
	for _, k := range keys {
		if len(out) >= limit {
			break
		}
		h, ok := found[k]
		if !ok {
			var err error
			if h, ok, err = r.sectionHit(ctx, collection, prefix, hi, k); err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
		}
		if perDoc[h.Name] >= p.MaxHitsPerDocument {
			if p.NearBest <= 0 || nearDoc[h.Name] >= p.NearBestMax || score[k] < p.NearBest*bestOf[h.Name] {
				continue
			}
			nearDoc[h.Name]++
		} else if perDoc[h.Name] == 0 {
			bestOf[h.Name] = score[k]
		}
		perDoc[h.Name]++
		excerpt, err := r.excerpt(ctx, h)
		if err != nil {
			return nil, err
		}
		h.Excerpt = excerpt
		out = append(out, h)
	}
	if p.Also > 0 && p.AlsoMax > 0 {
		section := func(k string) (Hit, bool, error) {
			if h, ok := found[k]; ok {
				return h, true, nil
			}
			return r.sectionHit(ctx, collection, prefix, hi, k)
		}
		if err := attachAlso(out, keys, score, p, section); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// qHasDocumentRows fragt, ob der Index die Dokumentzeilen hat: Die Tabelle
// docs_fts gibt es, und die Fassung der Zerlegung in db_info ist die
// übergebene.
const qHasDocumentRows = `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'docs_fts'
	AND (SELECT value FROM db_info WHERE key = ?) = ?`

// hasDocumentRows sagt, ob der Index die Dokumentzeilen hat und sie zu ihm
// passen: Er steht auf der Fassung dieses Binarys, wie ensureIndex sie prüft.
// Eine Replica aus der Fassung 2 der Zerlegung bekommt die Tabelle erst mit
// dem nächsten Schreiben (ensureIndex). Die Tabelle allein sagt es nicht: Ein
// Binary der Fassung 2, das nach einem der Fassung 3 läuft, baut sections und
// sections_fts neu, lässt docs_fts stehen und schreibt Fassung 2 — die
// Dokumentzeilen sind dann veraltet. In beiden Fällen ordnet die Suche bis
// zum Neubau mit DocFieldsSection.
func (r *Replica) hasDocumentRows(ctx context.Context) (bool, error) {
	var n int
	if err := r.db.QueryRowContext(ctx, qHasDocumentRows, KeySectionsVersion, strconv.Itoa(sections.Version)).Scan(
		&n); err != nil {
		return false, fmt.Errorf("Suche: Index lesen: %w", err)
	}
	return n > 0, nil
}

// attachAlso setzt Hit.Also: Jeder Abschnitt der Fusion (keys nach Rang, score
// sein Wert), der nicht selbst in out steht, geht an den ersten Treffer
// seines Dokuments, dessen Wert er mit p.Also erreicht und der noch keine
// p.AlsoMax trägt — in der Reihenfolge der Fusion, jeder höchstens einmal.
// section liest die Felder eines Abschnitts zu seinem Schlüssel.
func attachAlso(out []Hit, keys []string, score map[string]float64, p SearchParams,
	section func(key string) (Hit, bool, error)) error {
	listed := map[string]bool{}
	byDoc := map[string][]int{}
	for i, h := range out {
		listed[h.key()] = true
		byDoc[h.Name] = append(byDoc[h.Name], i)
	}
	for _, k := range keys {
		i := strings.LastIndexByte(k, '#')
		if i < 0 || listed[k] {
			continue
		}
		for _, at := range byDoc[k[:i]] {
			if len(out[at].Also) >= p.AlsoMax || score[k] < p.Also*score[out[at].key()] {
				continue
			}
			h, ok, err := section(k)
			if err != nil {
				return err
			}
			if ok {
				out[at].Also = append(out[at].Also, SectionRef{Heading: h.Heading, Anchor: h.Anchor})
			}
			break
		}
	}
	return nil
}

// qSectionHit liest die Felder eines Abschnitts über seinen Schlüssel, unter
// einem Verzeichnis; bei zwei lebenden Zeilen desselben Namens die jüngste.
const qSectionHit = `SELECT s.id, s.name, s.anchor, s.heading, s.headings, s.title, s.description
	FROM sections s WHERE s.collection = ? AND s.name = ? AND s.anchor = ? AND s.name >= ? AND s.name < ?
	ORDER BY s.id DESC LIMIT 1`

// qBody ist der Text eines Abschnitts im Index, für den Auszug ohne Anfrage.
const qBody = `SELECT body FROM sections_fts WHERE rowid = ?`

// excerptWords ist die Länge eines Auszugs ohne Anfrage in Wörtern, so lang
// wie der von snippet().
const excerptWords = 24

// sectionHit liest den Treffer zu einem Schlüssel name#anchor aus dem Index,
// für einen Abschnitt, den nur eine weitere Liste fand; ok ist false, wenn
// der Index ihn unter prefix nicht kennt.
func (r *Replica) sectionHit(ctx context.Context, collection, prefix, hi, key string) (Hit, bool, error) {
	i := strings.LastIndexByte(key, '#')
	if i < 0 {
		return Hit{}, false, nil
	}
	h := Hit{}
	var headings string
	err := r.db.QueryRowContext(ctx, qSectionHit, collection, key[:i], key[i+1:], prefix, hi).Scan(&h.id, &h.Name,
		&h.Anchor, &h.Heading, &headings, &h.Title, &h.Description)
	if errors.Is(err, sql.ErrNoRows) {
		return Hit{}, false, nil
	}
	if err != nil {
		return Hit{}, false, fmt.Errorf("Suche: %w", err)
	}
	if err := json.Unmarshal([]byte(headings), &h.Headings); err != nil {
		return Hit{}, false, fmt.Errorf("Suche: Überschriften von %s: %w", h.Name, err)
	}
	return h, true, nil
}

// excerpt ist der Auszug eines Treffers: zur Anfrage, die ihn fand, sonst
// der Anfang seines Textes.
func (r *Replica) excerpt(ctx context.Context, h Hit) (string, error) {
	if h.match != "" {
		var excerpt string
		if err := r.db.QueryRowContext(ctx, qExcerpt, h.match, h.id).Scan(&excerpt); err != nil {
			return "", fmt.Errorf("Suche: Auszug: %w", err)
		}
		return strings.Join(strings.Fields(excerpt), " "), nil
	}
	var body string
	if err := r.db.QueryRowContext(ctx, qBody, h.id).Scan(&body); err != nil {
		return "", fmt.Errorf("Suche: Auszug: %w", err)
	}
	words := strings.Fields(body)
	if len(words) > excerptWords {
		return strings.Join(words[:excerptWords], " ") + "…", nil
	}
	return strings.Join(words, " "), nil
}

// match fragt den Index mit einer Anfrage aus searchSQL und ihren Argumenten
// ab: die Abschnitte nach Rang, je Abschnitt einmal. match ist die
// Teilanfrage an FTS5, für den Auszug.
func (r *Replica) match(ctx context.Context, query, match string, args ...any) ([]Hit, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("Suche: %w", err)
	}
	defer rows.Close()
	var out []Hit
	for rows.Next() {
		h := Hit{match: match}
		var headings string
		if err := rows.Scan(&h.id, &h.Name, &h.Anchor, &h.Heading, &headings, &h.Title, &h.Description); err != nil {
			return nil, fmt.Errorf("Suche: %w", err)
		}
		if err := json.Unmarshal([]byte(headings), &h.Headings); err != nil {
			return nil, fmt.Errorf("Suche: Überschriften von %s: %w", h.Name, err)
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
