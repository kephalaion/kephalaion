package replica

import (
	"bytes"
	"context"
	"reflect"
	"strconv"
	"testing"

	"github.com/kephalaion/kephalaion/internal/contract"
	"github.com/kephalaion/kephalaion/internal/sections"
)

// indexed liest die Abschnitte im Index als „Collection Name#Anker“, nach
// Collection, Name und Reihenfolge.
func indexed(t *testing.T, r *Replica) []string {
	t.Helper()
	rows, err := r.db.Query(`SELECT collection, name, anchor FROM sections ORDER BY collection, name, ord`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var c, n, a string
		if err := rows.Scan(&c, &n, &a); err != nil {
			t.Fatal(err)
		}
		out = append(out, c+" "+n+"#"+a)
	}
	var fts int
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM sections_fts`).Scan(&fts); err != nil {
		t.Fatal(err)
	}
	if fts != len(out) {
		t.Errorf("sections_fts hat %d Zeilen, sections %d", fts, len(out))
	}
	// Je Dokument eine Dokumentzeile, an der id seines ersten Abschnitts.
	var docRows, docs, first int
	if err := r.db.QueryRow(`SELECT (SELECT COUNT(*) FROM docs_fts), (SELECT COUNT(DISTINCT doc_id) FROM sections),
		(SELECT COUNT(*) FROM docs_fts JOIN sections s ON s.id = docs_fts.rowid WHERE s.ord = 0)`).Scan(&docRows, &docs,
		&first); err != nil {
		t.Fatal(err)
	}
	if docRows != docs || first != docs {
		t.Errorf("docs_fts hat %d Zeilen, %d davon am ersten Abschnitt; Dokumente im Index: %d", docRows, first, docs)
	}
	return out
}

// matches zählt die Abschnitte, die eine FTS5-Anfrage findet.
func matches(t *testing.T, r *Replica, query string) int {
	t.Helper()
	var n int
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM sections_fts WHERE sections_fts MATCH ?`, query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func sysRow(id, coll, name string, rev int64, content string) contract.Row {
	r := row(id, coll, name, rev, 1, content)
	r.CreatedBy, r.UpdatedBy = contract.SystemAuthor, contract.SystemAuthor
	return r
}

func applyRows(t *testing.T, r *Replica, rows ...contract.Row) {
	t.Helper()
	if _, err := r.apply(context.Background(), page{rows: rows, advance: map[string]int64{}}); err != nil {
		t.Fatal(err)
	}
}

// Der Index folgt den Zeilen, die apply schreibt: nur Markdown unter docs/,
// ohne index.md, docs/README.md und Mahnungen; Änderung, Umbenennen,
// Löschmarke und das Entfernen einer Collection ziehen ihn nach.
func TestIndexFollowsRows(t *testing.T) {
	doc := "---\ntitle: Guide\nquestions:\n  - How do I install it?\n---\n# Setup\nInstall the binary.\n## Usage\nRun serve.\n"
	r := readReplica(t, 10,
		row("d1", "w", "docs/guide.md", 1, 1, doc),
		row("d2", "w", "docs/a/README.md", 2, 1, "# A\nAbout a.\n"),
		row("d3", "w", "notes/x.md", 3, 1, "# X\noutside\n"),
		row("d4", "w", "docs/pic.svg", 4, 1, "<svg/>"),
		sysRow("s1", "w", "docs/index.md", 5, "# Documents\n"),
		sysRow("s2", "w", "docs/README.md", 6, "# docs\n"),
		sysRow("s3", "w", "docs/b/README.md", 7, "# b\nnotice\n"),
		sysRow("s4", "w", "docs/b/index.md", 8, "# Documents\n"),
		row("d5", "v", "docs/other.md", 9, 1, "# Other\ntext\n"),
	)
	want := []string{"v docs/other.md#other", "w docs/a/README.md#a", "w docs/guide.md#setup", "w docs/guide.md#usage"}
	if got := indexed(t, r); !reflect.DeepEqual(got, want) {
		t.Fatalf("Index:\n%v\nerwartet\n%v", got, want)
	}
	// Felder des Dokuments an jedem Abschnitt, porter: installing → install.
	if n := matches(t, r, "questions:installing"); n != 2 {
		t.Errorf("questions an jedem Abschnitt: %d", n)
	}
	if n := matches(t, r, "title:guide"); n != 2 {
		t.Errorf("title an jedem Abschnitt: %d", n)
	}
	if n := matches(t, r, "body:serve"); n != 1 {
		t.Errorf("body: %d", n)
	}

	// Eine ältere Revision übergeht der Upsert, und der Index bleibt.
	applyRows(t, r, row("d1", "w", "docs/guide.md", 20, 1, "# Neu\nfresh text\n"))
	applyRows(t, r, row("d1", "w", "docs/guide.md", 15, 1, "# Alt\nstale words\n"))
	if n, m := matches(t, r, "fresh"), matches(t, r, "stale"); n != 1 || m != 0 {
		t.Errorf("ältere Revision: fresh %d, stale %d", n, m)
	}
	// Umbenennen innerhalb, dann aus docs/ hinaus; die Mahnung übernommen
	// (updated_by eines Users): jetzt im Index.
	applyRows(t, r, row("d1", "w", "docs/manual/guide.md", 21, 1, "# Neu\nfresh text\n"),
		row("s3", "w", "docs/b/README.md", 22, 1, "# B\nreal readme\n"))
	want = []string{"v docs/other.md#other", "w docs/a/README.md#a", "w docs/b/README.md#b", "w docs/manual/guide.md#neu"}
	if got := indexed(t, r); !reflect.DeepEqual(got, want) {
		t.Errorf("nach rename:\n%v", got)
	}
	applyRows(t, r, row("d1", "w", "alt/guide.md", 23, 1, "# Neu\nfresh text\n"), tomb("d2", "w", "docs/a/README.md", 24))
	want = []string{"v docs/other.md#other", "w docs/b/README.md#b"}
	if got := indexed(t, r); !reflect.DeepEqual(got, want) {
		t.Errorf("nach rename hinaus und Löschmarke:\n%v", got)
	}
	// Collection entfernen: ihre Abschnitte gehen mit.
	if _, err := r.apply(context.Background(), page{drop: []string{"w"}}); err != nil {
		t.Fatal(err)
	}
	if got := indexed(t, r); !reflect.DeepEqual(got, []string{"v docs/other.md#other"}) {
		t.Errorf("nach dropCollection: %v", got)
	}
	// reset leert ihn ganz.
	if err := r.reset(context.Background(), r.HubID()); err != nil {
		t.Fatal(err)
	}
	if got := indexed(t, r); len(got) != 0 {
		t.Errorf("nach reset: %v", got)
	}
}

// Passt die Fassung der Zerlegung nicht, baut apply den Index neu.
func TestIndexVersion(t *testing.T) {
	r := readReplica(t, 10, row("d1", "w", "docs/guide.md", 1, 1, "# A\na\n# B\nb\n"))
	if _, err := r.db.Exec(`DELETE FROM sections; DELETE FROM sections_fts; UPDATE db_info SET value = '0' WHERE key = ?`,
		KeySectionsVersion); err != nil {
		t.Fatal(err)
	}
	applyRows(t, r)
	if got := indexed(t, r); !reflect.DeepEqual(got, []string{"w docs/guide.md#a", "w docs/guide.md#b"}) {
		t.Errorf("neu gebaut: %v", got)
	}
	var v string
	if err := r.db.QueryRow(`SELECT value FROM db_info WHERE key = ?`, KeySectionsVersion).Scan(&v); err != nil ||
		v != strconv.Itoa(sections.Version) {
		t.Errorf("Fassung %q, %v", v, err)
	}
}

// Eine Replica aus der Fassung 2 kennt die Dokumentzeilen (docs_fts) noch
// nicht: Leeren und Zusammenlegen bringen den Index zuerst auf die Fassung
// dieses Binarys, statt an der fehlenden Tabelle zu scheitern.
func TestIndexWithoutDocumentRows(t *testing.T) {
	older := func(t *testing.T) *Replica {
		t.Helper()
		r := readReplica(t, 10, row("d1", "w", "docs/guide.md", 1, 1, "---\ntitle: Guide\n---\n# A\na\n# B\nb\n"))
		applyRows(t, r, row("d2", "w", "docs/more.md", 11, 1, "# More\nwords\n"))
		if _, err := r.db.Exec(`DROP TABLE docs_fts; UPDATE db_info SET value = '2' WHERE key = ?`,
			KeySectionsVersion); err != nil {
			t.Fatal(err)
		}
		return r
	}
	r := older(t)
	if n := segments(t, r); n <= indexMaxSegments {
		t.Fatalf("%d Segmente, erwartet mehr als %d", n, indexMaxSegments)
	}
	if _, err := r.tidyIndex(context.Background()); err != nil {
		t.Fatalf("tidyIndex: %v", err)
	}
	if got := indexed(t, r); len(got) != 3 || segments(t, r) != 1 {
		t.Errorf("nach tidyIndex: %v, %d Segmente", got, segments(t, r))
	}
	var n int
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM docs_fts WHERE docs_fts MATCH 'title : guide'`).Scan(&n); err != nil ||
		n != 1 {
		t.Errorf("Dokumentzeile nach dem Neubau: %d, %v", n, err)
	}
	r = older(t)
	if err := r.reset(context.Background(), r.HubID()); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if got := indexed(t, r); len(got) != 0 {
		t.Errorf("nach reset: %v", got)
	}
}

// Die Spalten je Abschnitt (Fassung 2): eigene Überschrift getrennt von denen
// darüber, Bezeichner in zusätzlichen Formen; ein Index mit dem Schema einer
// älteren Fassung wird beim Neubau neu angelegt.
func TestIndexColumns(t *testing.T) {
	r := readReplica(t, 10, row("d1", "w", "docs/guide.md", 1, 1,
		"# Top\nintro\n## Keys\nSet CACHE_FLUSH_LIMIT and call fooBarService.\n"))
	col := func(column, match string) []string {
		t.Helper()
		rows, err := r.db.Query(`SELECT s.anchor FROM sections_fts JOIN sections s ON s.id = sections_fts.rowid
			WHERE sections_fts MATCH ? ORDER BY s.ord`, column+" : "+match)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var a string
			if err := rows.Scan(&a); err != nil {
				t.Fatal(err)
			}
			out = append(out, a)
		}
		return out
	}
	for _, c := range []struct {
		column, match string
		want          []string
	}{
		{"heading", "keys", []string{"keys"}},
		{"headings", "top", []string{"keys"}},
		{"headings", "keys", nil},
		{"idents", "cacheflushlimit", []string{"keys"}},
		{"idents", `"foo bar service"`, []string{"keys"}},
	} {
		if got := col(c.column, c.match); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s : %s = %v, erwartet %v", c.column, c.match, got, c.want)
		}
	}
	// Ein Index nach altem Schema (ohne heading, idents) und alter Fassung.
	if _, err := r.db.Exec(`DROP TABLE sections_fts; CREATE VIRTUAL TABLE sections_fts USING fts5(title, headings,
		questions, description, hints, body, tokenize = 'porter unicode61'); DELETE FROM sections;
		UPDATE db_info SET value = '1' WHERE key = ?`, KeySectionsVersion); err != nil {
		t.Fatal(err)
	}
	if err := r.EnsureIndex(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := col("heading", "keys"); !reflect.DeepEqual(got, []string{"keys"}) {
		t.Errorf("nach Neubau: %v", got)
	}
}

// segments liest die Zahl der Segmente von sections_fts.
func segments(t *testing.T, r *Replica) int {
	t.Helper()
	n, err := indexSegments(context.Background(), r.db)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Jede Seite, die den Index ändert, hinterlässt ein eigenes Segment in
// sections_fts; apply allein legt sie nicht zusammen. Der Abgleich legt sie
// danach über der Schwelle zusammen (tidyIndex), so bleibt ihre Zahl begrenzt
// (Task 051, docs/indizierung.md, „Zusammenlegen nach dem Abgleich“).
func TestIndexSegmentsBounded(t *testing.T) {
	r := readReplica(t, 10, row("d0", "w", "docs/start.md", 1, 1, "# Start\nfirst words\n"))
	for i := 0; i < 10; i++ {
		applyRows(t, r, row("d"+strconv.Itoa(i%5), "w", "docs/page"+strconv.Itoa(i%5)+".md", int64(10+i), 1,
			"# Page\nchanged text number "+strconv.Itoa(i)+"\n## More\nsecond section\n"))
	}
	if n := segments(t, r); n < 10 {
		t.Errorf("apply allein: %d Segmente nach 10 Seiten, erwartet eines mehr je Seite", n)
	}

	e := newEnv(t, "a")
	var got []int
	for i := 0; i < 12; i++ {
		id := e.hub.put("a", "docs/page"+strconv.Itoa(i)+".md", "# Page\nnew text number "+strconv.Itoa(i)+"\n")
		e.ok()
		e.hub.write(func(rev int64) {
			e.hub.change(rev, id, func(row *contract.Row) { row.Content = str("# Page\nchanged " + strconv.Itoa(i) + "\n") })
		})
		e.ok()
		got = append(got, segments(t, e.replica()))
	}
	for _, n := range got {
		if n != indexMaxSegments {
			t.Fatalf("Segmente nach jedem Abgleich: %v, erwartet je %d", got, indexMaxSegments)
		}
	}
	if hits := matches(t, e.replica(), "changed"); hits != 12 {
		t.Errorf("nach dem Zusammenlegen %d Treffer, erwartet 12", hits)
	}
}

// fillSegments schreibt n Seiten mit je einem neuen Dokument (ab Nummer from)
// direkt in die Replica, ohne Abgleich: n Segmente mehr, nichts
// zusammengelegt.
func fillSegments(t *testing.T, path string, from, n int) {
	t.Helper()
	r, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for i := from; i < from+n; i++ {
		applyRows(t, r, row("x"+strconv.Itoa(i), "a", "docs/extra"+strconv.Itoa(i)+".md", int64(1000+i), 1,
			"# Extra\nmore text "+strconv.Itoa(i)+"\n"))
	}
}

// structure liest die Strukturzeile von sections_fts; jedes Zusammenlegen
// schreibt sie neu.
func structure(t *testing.T, r *Replica) []byte {
	t.Helper()
	var b []byte
	if err := r.db.QueryRow(qIndexStructure).Scan(&b); err != nil {
		t.Fatal(err)
	}
	return b
}

// Ein Abgleich ohne Änderung am Index legt nichts zusammen, solange die Zahl
// der Segmente die Schwelle nicht übersteigt; eine zerfallene Replica über der
// Schwelle legt er auch ohne Änderung einmal ganz zusammen.
func TestIndexTidyWithoutChange(t *testing.T) {
	e := newEnv(t, "a")
	e.hub.put("a", "docs/guide.md", "# Guide\nsome words\n")
	e.ok()
	path := e.nodes.ReplicaPath("privat")
	if n := segments(t, e.replica()); n != indexMaxSegments {
		t.Fatalf("nach dem ersten Abgleich %d Segmente, erwartet %d", n, indexMaxSegments)
	}
	before := structure(t, e.replica())
	if res := e.ok(); res.Pages != 1 || len(res.Collections) != 1 || res.Collections[0].Rows != 0 {
		t.Fatalf("Abgleich ohne Änderung: %+v", res)
	}
	if after := structure(t, e.replica()); !bytes.Equal(before, after) {
		t.Errorf("Abgleich ohne Änderung hat den Index angefasst: Struktur %x, vorher %x", after, before)
	}
	if merged, err := e.replica().tidyIndex(context.Background()); merged || err != nil {
		t.Errorf("tidyIndex an der Schwelle: zusammengelegt %v, %v", merged, err)
	}

	fillSegments(t, path, 0, 3)
	if n := segments(t, e.replica()); n <= indexMaxSegments {
		t.Fatalf("zerfallen: %d Segmente, erwartet mehr als %d", n, indexMaxSegments)
	}
	e.ok()
	if n := segments(t, e.replica()); n != 1 {
		t.Errorf("zerfallene Replica nach dem Abgleich ohne Änderung: %d Segmente, erwartet 1", n)
	}
	if hits := matches(t, e.replica(), "more"); hits != 3 {
		t.Errorf("nach dem Zusammenlegen %d Treffer, erwartet 3", hits)
	}
}

// Ein Binary der Fassung 2 leert eine Replica der Fassung 3 (reset nach
// gewechselter hub_id): Es leert sections und sections_fts, kennt docs_fts
// nicht, lässt die Tabelle stehen und auch die Fassung 3 in db_info. Die
// Dokumentzeilen stehen danach ohne ihren Abschnitt da, und die ids in
// sections beginnen wieder bei 1. Der nächste Abgleich eines Binarys der
// Fassung 3 baut den Index dann neu, statt an einer alten Dokumentzeile zu
// scheitern, und die Suche ordnet wie auf einem frisch gebauten Index — die
// alten Titel tragen hier den Begriff der Anfrage, die neuen nicht.
func TestIndexOrphanedDocumentRows(t *testing.T) {
	ctx := context.Background()
	fresh := []contract.Row{
		row("n1", "w", "docs/alpha.md", 21, 1,
			"---\ntitle: Storage\n---\n# Alpha\nIntro words.\n## Second\nA renewal happens here among several other plain words.\n"),
		row("n2", "w", "docs/beta.md", 22, 1, "---\ntitle: Tokens\n---\n# Beta\nRenewal.\n"),
	}
	r := readReplica(t, 10,
		row("o1", "w", "docs/one.md", 1, 1, "---\ntitle: Renewal notes\n---\n# One\nText.\n"),
		row("o2", "w", "docs/two.md", 2, 1, "---\ntitle: Renewal plan\n---\n# Two\nText.\n"),
		row("o3", "w", "docs/three.md", 3, 1, "---\ntitle: Renewal log\n---\n# Three\nText.\n"),
	)
	staleRows := func() (n int) {
		t.Helper()
		if err := r.db.QueryRow(`SELECT COUNT(*) FROM docs_fts WHERE docs_fts MATCH 'title : renewal'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// Das ältere Binary leert die Replica; von docs_fts weiß es nichts.
	if _, err := r.db.Exec(`DELETE FROM documents; DELETE FROM sync_state; DELETE FROM sections_fts;
		DELETE FROM sections`); err != nil {
		t.Fatal(err)
	}
	var v string
	if err := r.db.QueryRow(`SELECT value FROM db_info WHERE key = ?`, KeySectionsVersion).Scan(&v); err != nil ||
		v != strconv.Itoa(sections.Version) || staleRows() != 3 {
		t.Fatalf("nach dem Leeren: Fassung %q, %d alte Dokumentzeilen, %v", v, staleRows(), err)
	}
	if _, err := r.apply(ctx, page{rows: fresh, advance: map[string]int64{"w": 0}, until: 30, now: 2}); err != nil {
		t.Fatalf("apply nach dem Leeren durch das ältere Binary: %v", err)
	}
	want := []string{"w docs/alpha.md#alpha", "w docs/alpha.md#second", "w docs/beta.md#beta"}
	if got := indexed(t, r); !reflect.DeepEqual(got, want) {
		t.Errorf("Index:\n%v\nerwartet\n%v", got, want)
	}
	if n := staleRows(); n != 0 {
		t.Errorf("%d alte Dokumentzeilen stehen noch", n)
	}
	order := func(r *Replica) []string {
		t.Helper()
		p := DefaultSearchParams()
		p.MaxHitsPerDocument = 3
		hits, err := r.Search(ctx, "w", "docs/", []string{"renewal"}, 10, p)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, h := range hits {
			out = append(out, h.Name+"#"+h.Anchor)
		}
		return out
	}
	// Der kurze Abschnitt steht vorn. Eine alte Dokumentzeile an der id des
	// zweiten Abschnitts von alpha.md höbe diesen mit ihrem Titel davor.
	got, ref := order(r), order(readReplica(t, 30, fresh...))
	if want := []string{"docs/beta.md#beta", "docs/alpha.md#second"}; !reflect.DeepEqual(got, want) ||
		!reflect.DeepEqual(got, ref) {
		t.Errorf("Suche: %v, erwartet %v; frisch gebauter Index: %v", got, want, ref)
	}
}
