package replica

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/kephalaion/kephalaion/internal/contract"
	"github.com/kephalaion/kephalaion/internal/fusion"
)

func TestParseQuery(t *testing.T) {
	type want struct{ all, any, ident string }
	for in, w := range map[string]want{
		"How do I install it?": {all: `"install"`, any: `"install"`},
		// Nur Füllwörter: Die Anfrage bleibt.
		"what is this": {all: `"what" AND "is" AND "this"`, any: `"what" OR "is" OR "this"`},
		// Syntax von FTS5 fällt heraus, Doppelte fallen weg.
		`NEAR("a" b) OR -x* col:y`: {all: `"NEAR" AND "b" AND "x" AND "col:y"`,
			any: `"NEAR" OR "b" OR "x" OR "col:y" OR "col" OR "y"`, ident: `"col:y"`},
		"Wie groß ist die index.md?": {all: `"groß" AND "index.md"`, any: `"groß" OR "index.md" OR "index" OR "md"`,
			ident: `"index.md"`},
		"CACHE_FLUSH_LIMIT": {all: `"CACHE_FLUSH_LIMIT"`, any: `"CACHE_FLUSH_LIMIT" OR "CACHE" OR "FLUSH" OR "LIMIT"`,
			ident: `"CACHE_FLUSH_LIMIT"`},
		"where is fooBarService used": {all: `"fooBarService"`, any: `"fooBarService" OR "foo" OR "Bar" OR "Service"`, ident: `"fooBarService"`},
		"port 10.0.0.5:4711 v2":       {all: `"port" AND "10.0.0.5:4711" AND "v2"`, any: `"port" OR "10.0.0.5:4711" OR "10" OR "0" OR "5" OR "4711" OR "v2"`, ident: `"10.0.0.5:4711" OR "v2"`},
		// Text in Anführungszeichen ist eine Phrase, ein " darin wird verdoppelt.
		`error „Upload quota reached“ now`: {all: `"error" AND "Upload quota reached" AND "now"`,
			any: `"error" OR "Upload quota reached" OR "Upload" OR "quota" OR "reached" OR "now"`, ident: `"Upload quota reached"`},
		` ?! `: {},
	} {
		q := parseQuery(in, true)
		if got := q.allMatch(false); got != w.all {
			t.Errorf("allMatch(%q) = %s, erwartet %s", in, got, w.all)
		}
		if got := q.anyMatch(true, false); got != w.any {
			t.Errorf("anyMatch(%q) = %s, erwartet %s", in, got, w.any)
		}
		if got := q.identMatch(false); got != w.ident {
			t.Errorf("identMatch(%q) = %s, erwartet %s", in, got, w.ident)
		}
	}
	if got := parseQuery("the install", false).allMatch(false); got != `"the" AND "install"` {
		t.Errorf("ohne Füllwörter-Filter: %s", got)
	}
	var many strings.Builder
	for i := range 100 {
		fmt.Fprintf(&many, "w%c ", 'a'+rune(i%26))
		many.WriteString(strings.Repeat("x", i%7+1) + fmt.Sprint(i) + "y ")
	}
	if n := len(parseQuery(many.String(), true).terms); n != MaxQueryWords {
		t.Errorf("Wörter nicht begrenzt: %d", n)
	}
	if HasTerms(" ?! ") || !HasTerms("the") {
		t.Error("HasTerms")
	}
}

// Mit den Formen der Bezeichner: zusammengeschrieben und Teilwörter von
// camelCase, wie die Spalte idents sie hält.
func TestQueryForms(t *testing.T) {
	q := parseQuery("CACHE_FLUSH_LIMIT in fooBarService", true)
	if got, want := q.identMatch(true), `("CACHE_FLUSH_LIMIT" OR "cacheflushlimit") OR ("fooBarService" OR "foo bar service")`; got != want {
		t.Errorf("identMatch = %s", got)
	}
	if got, want := q.anyMatch(true, true), `("CACHE_FLUSH_LIMIT" OR "cacheflushlimit") OR "CACHE" OR "FLUSH" OR "LIMIT" OR `+
		`("fooBarService" OR "foo bar service") OR "foo" OR "Bar" OR "Service"`; got != want {
		t.Errorf("anyMatch = %s", got)
	}
	if got := identIndexText("# Use fooBarService\nSet CACHE_FLUSH_LIMIT, then fooBarService and plain words."); got !=
		"foo bar service\ncacheflushlimit" {
		t.Errorf("identIndexText = %q", got)
	}
}

func TestIdent(t *testing.T) {
	for tok, want := range map[string]bool{
		"CACHE_FLUSH_LIMIT": true, "acme-utils": true, "index.md": true, "a:b": true, "queueDepthExceeded": true,
		"OrderLineAutoRetryService": true, "v2": true, "45sec": true, "Kestrel": false, "ACME": false, "4711": false,
		"word": false,
	} {
		if got := isIdent(tok); got != want {
			t.Errorf("isIdent(%q) = %v", tok, got)
		}
	}
	for tok, want := range map[string]string{
		"OrderLineAutoRetryService": "Order Line Auto Retry Service",
		"CACHE_FLUSH_LIMIT":         "CACHE FLUSH LIMIT",
		"HTTPServerError":           "HTTP Server Error",
		"retryCount":                "retry Count",
		"plain":                     "plain",
	} {
		if got := strings.Join(identParts(tok), " "); got != want {
			t.Errorf("identParts(%q) = %s", tok, got)
		}
	}
}

// Rang nach bm25 mit Gewichten, höchstens MaxHitsPerDocument Abschnitte je
// Dokument, path grenzt ein, Felder des Dokuments an jedem Treffer.
func TestSearch(t *testing.T) {
	many := "---\ntitle: Many\n---\n"
	for _, h := range []string{"One", "Two", "Three", "Four", "Five"} {
		many += "# " + h + "\nreplica replica sync text\n"
	}
	r := readReplica(t, 10,
		row("d1", "w", "docs/manual/sync.md", 1, 1, "---\ntitle: Sync\ndescription: How the replica syncs.\n"+
			"questions:\n  - How does the node sync its replica?\n---\n# Intro\nThe node pulls pages.\n## Pages\nA page ends at a revision.\n"),
		row("d2", "w", "docs/generated/many.md", 2, 1, many),
		row("d3", "w", "docs/other.md", 3, 1, "# Other\nNothing relevant here, only a replica mention.\n"),
		row("d4", "v", "docs/x.md", 4, 1, "# X\nreplica sync\n"),
	)
	ctx := context.Background()
	p := DefaultSearchParams()
	p.MaxHitsPerDocument = 3
	hits, err := r.Search(ctx, "w", "docs/", []string{"how does the node sync its replica?"}, 10, p)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	perDoc := map[string]int{}
	for _, h := range hits {
		got = append(got, h.Name+"#"+h.Anchor)
		perDoc[h.Name]++
	}
	if len(hits) == 0 || hits[0].Name != "docs/manual/sync.md" {
		t.Fatalf("erster Treffer: %v", got)
	}
	if perDoc["docs/generated/many.md"] != p.MaxHitsPerDocument || perDoc["docs/other.md"] != 1 {
		t.Errorf("je Dokument: %v", got)
	}
	h := hits[0]
	if h.Title != "Sync" || h.Description != "How the replica syncs." || h.Excerpt == "" {
		t.Errorf("Felder: %+v", h)
	}
	for _, x := range hits {
		if x.Name == "docs/manual/sync.md" && x.Anchor == "pages" && !reflect.DeepEqual(x.Headings, []string{"Intro", "Pages"}) {
			t.Errorf("Pfad: %+v", x)
		}
	}
	// path und limit.
	hits, err = r.Search(ctx, "w", "docs/generated/", []string{"replica"}, 2, p)
	if err != nil || len(hits) != 2 || hits[0].Name != "docs/generated/many.md" {
		t.Errorf("path/limit: %+v %v", hits, err)
	}
	if hits, _ := r.Search(ctx, "w", "docs/", []string{"zebra"}, 10, DefaultSearchParams()); len(hits) != 0 {
		t.Errorf("zebra: %+v", hits)
	}
	if hits, _ := r.Search(ctx, "w", "docs/", []string{"", " ?! "}, 10, DefaultSearchParams()); len(hits) != 0 {
		t.Errorf("leer: %+v", hits)
	}
}

// Weitere Listen (Task 048): Leere ändern nichts; ein Abschnitt, den nur
// eine weitere Liste fand, kommt mit seinen Feldern aus dem Index; ein
// Schlüssel, den der Index unter dem Verzeichnis nicht kennt, fällt weg; eine
// schwere Liste hebt ihren Abschnitt in derselben RRF nach vorn.
func TestSearchExtraLists(t *testing.T) {
	r := readReplica(t, 10,
		row("d1", "w", "docs/manual/sync.md", 1, 1, "---\ntitle: Sync\ndescription: How the replica syncs.\n---\n"+
			"# Intro\nThe node pulls pages.\n## Pages\nA page ends at a revision.\n"),
		row("d2", "w", "docs/other.md", 2, 1, "# Other\nNothing relevant here, only a replica mention.\n"),
		row("d3", "v", "docs/x.md", 3, 1, "# X\nreplica sync\n"),
	)
	ctx := context.Background()
	p := DefaultSearchParams()
	p.MaxHitsPerDocument = 3
	keys := func(hits []Hit) []string {
		var out []string
		for _, h := range hits {
			out = append(out, h.Name+"#"+h.Anchor)
		}
		return out
	}
	plain, err := r.Search(ctx, "w", "docs/", []string{"replica pages"}, 10, p)
	if err != nil || len(plain) == 0 || plain[0].Name == "docs/other.md" {
		t.Fatalf("ohne Zusatzliste: %v %v", keys(plain), err)
	}
	empty, err := r.Search(ctx, "w", "docs/", []string{"replica pages"}, 10, p, fusion.List{Weight: 1},
		fusion.List{Weight: 0, Keys: []string{"docs/other.md#other"}})
	if err != nil || !reflect.DeepEqual(plain, empty) {
		t.Errorf("leere Zusatzlisten: %v gegen %v (%v)", keys(empty), keys(plain), err)
	}
	only := fusion.List{Weight: 1, Keys: []string{"docs/unknown.md#x", "docs/x.md#x", "docs/manual/sync.md#pages",
		"no-anchor"}}
	hits, err := r.Search(ctx, "w", "docs/", []string{"zebra"}, 10, p, only)
	if err != nil || len(hits) != 1 {
		t.Fatalf("nur aus der Zusatzliste: %v %v", keys(hits), err)
	}
	if h := hits[0]; h.Name != "docs/manual/sync.md" || h.Anchor != "pages" || h.Heading != "Pages" ||
		!reflect.DeepEqual(h.Headings, []string{"Intro", "Pages"}) || h.Title != "Sync" ||
		h.Description != "How the replica syncs." || h.Excerpt != "A page ends at a revision." {
		t.Errorf("Felder: %+v", h)
	}
	if hits, err := r.Search(ctx, "w", "docs/generated/", nil, 10, p, only); err != nil || len(hits) != 0 {
		t.Errorf("außerhalb des Verzeichnisses: %v %v", keys(hits), err)
	}
	heavy := fusion.List{Weight: 10, Keys: []string{"docs/other.md#other"}}
	hits, err = r.Search(ctx, "w", "docs/", []string{"replica pages"}, 10, p, heavy)
	if err != nil || len(hits) == 0 || hits[0].Name != "docs/other.md" || hits[0].Excerpt == "" {
		t.Errorf("Fusion: %v %v", keys(hits), err)
	}
}

// Zweiter Durchgang (Task 052): Aus ist NearBest 0, die Liste wie mit einem
// Abschnitt je Dokument; sonst kommen bis zu NearBestMax weitere Abschnitte
// eines Dokuments dazu, deren Wert nahe am besten liegt, an ihrem Platz in
// der Fusion. Ein Wert über 1 lässt keinen zu.
func TestSearchNearBest(t *testing.T) {
	r := readReplica(t, 10,
		row("d1", "w", "docs/a.md", 1, 1, "# Alpha\nreplica sync pages\n# Beta\nreplica sync\n"+
			"# Gamma\nreplica sync and more\n# Delta\nonly words here\n"),
		row("d2", "w", "docs/b.md", 2, 1, "# B\nreplica notes\n"),
		row("d3", "w", "docs/c.md", 3, 1, "# C\nsync notes\n"),
	)
	ctx := context.Background()
	q := []string{"replica sync"}
	keys := func(p SearchParams) []string {
		hits, err := r.Search(ctx, "w", "docs/", q, 10, p)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, h := range hits {
			out = append(out, h.key())
		}
		return out
	}
	p := DefaultSearchParams()
	base := keys(p)
	if len(base) != 3 {
		t.Fatalf("ein Abschnitt je Dokument: %v", base)
	}
	all := p
	all.MaxHitsPerDocument = 10
	full := keys(all)
	// Mit kleiner Schwelle genau ein weiterer Abschnitt von a, und zwar sein
	// zweitbester, in der Reihenfolge der vollen Liste.
	near := p
	near.NearBest, near.NearBestMax = 0.01, 1
	got := keys(near)
	var want []string
	nA := 0
	for _, k := range full {
		if strings.HasPrefix(k, "docs/a.md#") {
			if nA == 2 {
				continue
			}
			nA++
		}
		want = append(want, k)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("zweiter Durchgang %v, erwartet %v (voll %v)", got, want, full)
	}
	near.NearBestMax = 2
	if got := keys(near); len(got) != len(base)+2 {
		t.Errorf("NearBestMax 2: %v", got)
	}
	near.NearBest = 1.5
	if got := keys(near); !reflect.DeepEqual(got, base) {
		t.Errorf("Schwelle über 1: %v, erwartet %v", got, base)
	}
	// limit gilt weiter.
	near.NearBest = 0.01
	hits, err := r.Search(ctx, "w", "docs/", q, 2, near)
	if err != nil || len(hits) != 2 {
		t.Errorf("limit: %v %v", hits, err)
	}
}

// Weitere Abschnitte im Treffer (Task 053): Aus ist Also 0, kein Treffer
// nennt etwas. Sonst nennt ein Treffer bis zu AlsoMax weitere Abschnitte
// seines Dokuments nahe an seinem Wert, in der Reihenfolge der Fusion; die
// Liste selbst bleibt gleich. Ein Abschnitt, der selbst in der Liste steht,
// wird nicht genannt, und keiner zweimal.
func TestSearchAlso(t *testing.T) {
	r := readReplica(t, 10,
		row("d1", "w", "docs/a.md", 1, 1, "# Alpha\nreplica sync pages\n# Beta\nreplica sync\n"+
			"# Gamma\nreplica sync and more\n# Delta\nonly words here\n"),
		row("d2", "w", "docs/b.md", 2, 1, "# B\nreplica notes\n"),
		row("d3", "w", "docs/c.md", 3, 1, "# C\nsync notes\n"),
	)
	ctx := context.Background()
	q := []string{"replica sync"}
	search := func(p SearchParams, extra ...fusion.List) ([]string, map[string][]SectionRef) {
		t.Helper()
		hits, err := r.Search(ctx, "w", "docs/", q, 10, p, extra...)
		if err != nil {
			t.Fatal(err)
		}
		var keys []string
		also := map[string][]SectionRef{}
		for _, h := range hits {
			keys = append(keys, h.key())
			if len(h.Also) > 0 {
				also[h.key()] = h.Also
			}
		}
		return keys, also
	}
	p := DefaultSearchParams()
	// Der Standard nennt einen weiteren Abschnitt ab 0,3 des Werts.
	if p.Also != 0.3 || p.AlsoMax != 1 {
		t.Errorf("Standard: also %v, also_max %d", p.Also, p.AlsoMax)
	}
	p.Also = 0
	base, also := search(p)
	if len(base) != 3 || len(also) != 0 {
		t.Fatalf("aus: %v, also %v", base, also)
	}
	all := p
	all.MaxHitsPerDocument = 10
	full, _ := search(all)
	// rest sind die Abschnitte von a nach seinem besten, in der Reihenfolge
	// der vollen Liste.
	var best string
	var rest []SectionRef
	for _, k := range full {
		if !strings.HasPrefix(k, "docs/a.md#") {
			continue
		}
		if best == "" {
			best = k
			continue
		}
		anchor := strings.TrimPrefix(k, "docs/a.md#")
		rest = append(rest, SectionRef{Heading: strings.ToUpper(anchor[:1]) + anchor[1:], Anchor: anchor})
	}
	if len(rest) != 2 {
		t.Fatalf("volle Liste: %v", full)
	}
	on := p
	on.Also, on.AlsoMax = 0.01, 1
	keys, also := search(on)
	if !reflect.DeepEqual(keys, base) {
		t.Errorf("Rangfolge mit also %v, erwartet %v", keys, base)
	}
	if want := map[string][]SectionRef{best: rest[:1]}; !reflect.DeepEqual(also, want) {
		t.Errorf("also %v, erwartet %v", also, want)
	}
	on.AlsoMax = 5
	if _, also := search(on); !reflect.DeepEqual(also, map[string][]SectionRef{best: rest}) {
		t.Errorf("AlsoMax 5: %v, erwartet %v an %s", also, rest, best)
	}
	on.Also = 1.5
	if _, also := search(on); len(also) != 0 {
		t.Errorf("Schwelle über 1: %v", also)
	}
	// Mit dem zweiten Durchgang steht der zweitbeste Abschnitt von a selbst
	// in der Liste: Genannt wird nur noch der dritte, einmal.
	on.Also, on.NearBest, on.NearBestMax = 0.01, 0.01, 1
	keys, also = search(on)
	if len(keys) != len(base)+1 || !reflect.DeepEqual(also, map[string][]SectionRef{best: rest[1:]}) {
		t.Errorf("mit near_best: Liste %v, also %v, erwartet %v an %s", keys, also, rest[1:], best)
	}
	// Ein Abschnitt, den nur eine weitere Liste fand, bekommt seine
	// Überschrift aus dem Index.
	on.NearBest, on.AlsoMax = 0, 1
	_, also = search(on, fusion.List{Weight: 0.4, Keys: []string{"docs/c.md#c", "docs/a.md#delta", "docs/unknown.md#x"}})
	if got := also[best]; len(got) != 1 || got[0].Anchor == "" {
		t.Errorf("mit weiterer Liste: %v", also)
	}
	on.AlsoMax = 5
	_, also = search(on, fusion.List{Weight: 0.4, Keys: []string{"docs/c.md#c", "docs/a.md#delta", "docs/unknown.md#x"}})
	found := false
	for _, a := range also[best] {
		found = found || a == SectionRef{Heading: "Delta", Anchor: "delta"}
	}
	if !found || len(also[best]) != 3 {
		t.Errorf("Abschnitt nur aus der weiteren Liste: %v", also)
	}
}

// Die Felder des Dokuments heben mit LeadDoc den ersten Abschnitt, mit
// OtherDoc die übrigen; ein Bezeichner trifft über seine Form in idents.
func TestSearchLeadAndIdents(t *testing.T) {
	r := readReplica(t, 10,
		row("d1", "w", "docs/rotation.md", 1, 1, "---\ntitle: Token rotation\n---\n# Overview\nGeneral text.\n"+
			"## Steps\nRun the command.\n## Rotation schedule\nEvery rotation runs weekly.\n"),
		row("d2", "w", "docs/config.md", 2, 1, "# Config\nSet cacheFlushLimit before start.\n"),
		// Weitere Dokumente ohne den Begriff im Titel: Sonst trüge ihn jede
		// zweite Dokumentzeile, und bm25 gäbe ihm kein Gewicht.
		row("d3", "w", "docs/start.md", 3, 1, "# Start\nHow to start the service.\n"),
		row("d4", "w", "docs/stop.md", 4, 1, "# Stop\nHow to stop the service.\n"),
	)
	ctx := context.Background()
	p := DefaultSearchParams()
	p.LeadDoc, p.OtherDoc, p.MaxHitsPerDocument = 1, 0, 3
	hits, err := r.Search(ctx, "w", "docs/", []string{"rotation"}, 10, p)
	if err != nil || len(hits) < 2 {
		t.Fatalf("%+v %v", hits, err)
	}
	// Steps trägt rotation nur über den Titel des Dokuments: Mit OtherDoc 0
	// zählt er dort nicht, der Abschnitt mit eigenem Vorkommen geht vor.
	var order []string
	for _, h := range hits {
		order = append(order, h.Anchor)
	}
	if want := []string{"overview", "rotation-schedule", "steps"}; !reflect.DeepEqual(order, want) {
		t.Errorf("Reihenfolge %v, erwartet %v", order, want)
	}
	hits, err = r.Search(ctx, "w", "docs/", []string{"CACHE_FLUSH_LIMIT"}, 10, DefaultSearchParams())
	if err != nil || len(hits) != 1 || hits[0].Name != "docs/config.md" {
		t.Errorf("Bezeichner über idents: %+v %v", hits, err)
	}
}

// Felder des Dokuments unabhängig vom Abschnitt (Task 053): Trifft eine
// Anfrage nur den Titel, bekommt mit DocFieldsSection der kurze Abschnitt
// daraus mehr als der lange und steht vorn. Mit DocFieldsDocument ist der
// Anteil in beiden gleich — sie stehen gleichauf und damit in der
// Reihenfolge des Dokuments. Welche Abschnitte treffen, bleibt gleich; leer
// gilt als DocFieldsSection.
func TestSearchDocFields(t *testing.T) {
	long := strings.Repeat("Plain filler words that say nothing about the matter at hand. ", 40)
	r := readReplica(t, 10,
		row("d1", "w", "docs/rotation.md", 1, 1, "---\ntitle: Token rotation\ndescription: Keys and their schedule.\n---\n"+
			"# Overview\nGeneral text.\n## Details\n"+long+"\n## Purpose\nShort.\n"),
		row("d2", "w", "docs/other.md", 2, 1, "---\ntitle: Other\n---\n# Other\nA note on rotation of logs.\n"),
	)
	ctx := context.Background()
	order := func(mode string, weightAny float64, queries ...string) []string {
		t.Helper()
		p := DefaultSearchParams()
		p.DocFields, p.MaxHitsPerDocument, p.WeightAny = mode, 3, weightAny
		hits, err := r.Search(ctx, "w", "docs/", queries, 10, p)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, h := range hits {
			if h.Name == "docs/rotation.md" {
				out = append(out, h.Anchor)
			}
		}
		return out
	}
	bySection := []string{"overview", "purpose", "details"}
	for _, mode := range []string{"", DocFieldsSection} {
		if got := order(mode, 0.5, "token"); !reflect.DeepEqual(got, bySection) {
			t.Errorf("doc_fields %q: %v, erwartet %v", mode, got, bySection)
		}
	}
	same := []string{"overview", "details", "purpose"}
	if got := order(DocFieldsDocument, 0.5, "token"); !reflect.DeepEqual(got, same) {
		t.Errorf("doc_fields document: %v, erwartet %v", got, same)
	}
	// Nur alle Begriffe zugleich: einer steht nur im Titel, einer nur im
	// Text. Die Dokumentzeile trägt nicht beide, der Abschnitt trifft
	// trotzdem, und nur er.
	if got := order(DocFieldsDocument, 0, "token filler"); !reflect.DeepEqual(got, []string{"details"}) {
		t.Errorf("doc_fields document, Titel und Text: %v", got)
	}
	// Ein Treffer ohne Begriff in den Feldern seines Dokuments bleibt.
	p := DefaultSearchParams()
	p.DocFields = DocFieldsDocument
	if hits, err := r.Search(ctx, "w", "docs/", []string{"logs"}, 10, p); err != nil || len(hits) != 1 ||
		hits[0].Name != "docs/other.md" {
		t.Errorf("ohne Treffer in den Feldern: %+v %v", hits, err)
	}
	p.DocFields = "sometimes"
	if _, err := r.Search(ctx, "w", "docs/", []string{"token"}, 10, p); err == nil {
		t.Error("unbekannter Wert von doc_fields: kein Fehler")
	}
	// Der Standard ist DocFieldsDocument. Eine Replica aus der Fassung 2 hat
	// die Dokumentzeilen bis zum nächsten Schreiben nicht: Die Suche ordnet
	// dann wie DocFieldsSection, statt zu scheitern.
	if got := DefaultSearchParams().DocFields; got != DocFieldsDocument {
		t.Errorf("Standard: doc_fields %q", got)
	}
	if _, err := r.db.Exec(`DROP TABLE docs_fts; UPDATE db_info SET value = '2' WHERE key = ?`,
		KeySectionsVersion); err != nil {
		t.Fatal(err)
	}
	if got := order(DocFieldsDocument, 0.5, "token"); !reflect.DeepEqual(got, bySection) {
		t.Errorf("ohne Dokumentzeilen: %v, erwartet %v", got, bySection)
	}
}

// Ein Index, den ein Binary der Fassung 2 zurückgebaut hat (etwa ein älteres
// Release nach einem Dev-Build): Es baut sections und sections_fts neu, kennt
// docs_fts nicht, lässt die Tabelle stehen und schreibt Fassung 2. Die
// Dokumentzeilen sind danach veraltet — hier trägt eine noch den alten Titel,
// an der id eines Abschnitts, den es nicht mehr gibt. Die Suche fragt sie
// dann nicht und ordnet wie DocFieldsSection, bis der nächste Abgleich den
// Index neu baut.
func TestSearchDocFieldsOlderIndex(t *testing.T) {
	long := strings.Repeat("Plain filler words that say nothing about the matter at hand. ", 40)
	body := "# Overview\nGeneral text.\n## Details\n" + long + "\n## Purpose\nShort.\n"
	r := readReplica(t, 10,
		row("d1", "w", "docs/rotation.md", 1, 1, "---\ntitle: Token rotation\n---\n"+body),
		row("d2", "w", "docs/other.md", 2, 1, "---\ntitle: Other\n---\n# Other\nA note on logs.\n"),
		row("d3", "w", "docs/start.md", 3, 1, "# Start\nHow to start the service.\n"),
	)
	ctx := context.Background()
	order := func(mode string) []string {
		t.Helper()
		p := DefaultSearchParams()
		p.DocFields, p.MaxHitsPerDocument = mode, 3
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
	// Das ältere Binary: Die Tabelle der Dokumentzeilen bleibt, wie sie war;
	// der Index entsteht neu, und das Dokument bekommt einen neuen Titel.
	if _, err := r.db.Exec(`ALTER TABLE docs_fts RENAME TO docs_fts_kept; UPDATE db_info SET value = '2' WHERE key = ?`,
		KeySectionsVersion); err != nil {
		t.Fatal(err)
	}
	applyRows(t, r, row("d1", "w", "docs/rotation.md", 11, 1, "---\ntitle: Key renewal\n---\n"+body))
	if _, err := r.db.Exec(`DROP TABLE docs_fts; ALTER TABLE docs_fts_kept RENAME TO docs_fts;
		UPDATE db_info SET value = '2' WHERE key = ?`, KeySectionsVersion); err != nil {
		t.Fatal(err)
	}
	var stale, current int
	if err := r.db.QueryRow(`SELECT (SELECT COUNT(*) FROM docs_fts WHERE docs_fts MATCH 'title : token'),
		(SELECT COUNT(*) FROM docs_fts WHERE docs_fts MATCH 'title : renewal')`).Scan(&stale, &current); err != nil ||
		stale != 1 || current != 0 {
		t.Fatalf("Dokumentzeilen des älteren Index: alter Titel %d, neuer Titel %d, %v", stale, current, err)
	}
	// Der Begriff steht nur im neuen Titel: Aus der Zeile des Abschnitts
	// bekommt der kurze Abschnitt mehr als der lange.
	bySection := []string{"docs/rotation.md#overview", "docs/rotation.md#purpose", "docs/rotation.md#details"}
	if got := order(DocFieldsSection); !reflect.DeepEqual(got, bySection) {
		t.Fatalf("doc_fields section: %v, erwartet %v", got, bySection)
	}
	if got := order(DocFieldsDocument); !reflect.DeepEqual(got, bySection) {
		t.Errorf("doc_fields document auf dem älteren Index: %v, erwartet %v", got, bySection)
	}
	// Der nächste Abgleich baut den Index neu; danach zählt die Dokumentzeile,
	// in jedem Abschnitt gleich.
	applyRows(t, r)
	same := []string{"docs/rotation.md#overview", "docs/rotation.md#details", "docs/rotation.md#purpose"}
	if got := order(DocFieldsDocument); !reflect.DeepEqual(got, same) {
		t.Errorf("doc_fields document nach dem Neubau: %v, erwartet %v", got, same)
	}
}

// Text der besten Treffer: wie read mit section, ohne Anker der Text vor
// der ersten Überschrift; das Budget zählt Treffer und Bytes, ein zu langer
// Text endet an einer Zeilengrenze.
func TestAttachText(t *testing.T) {
	r := readReplica(t, 10,
		row("d1", "w", "docs/a.md", 1, 1, "Intro line.\n# Alpha\nline one\nline two\nline three\n"),
		row("d2", "w", "docs/b.md", 2, 1, "# Beta\nshort\n"),
	)
	ctx := context.Background()
	hits := []Hit{{Name: "docs/a.md", Anchor: "alpha"}, {Name: "docs/a.md"}, {Name: "docs/b.md", Anchor: "beta"},
		{Name: "docs/gone.md", Anchor: "x"}}
	b := TextBudget{Hits: 3, Bytes: 1000}
	if err := r.AttachText(ctx, "w", hits, &b); err != nil {
		t.Fatal(err)
	}
	if hits[0].Text != "# Alpha\nline one\nline two\nline three\n" || hits[1].Text != "Intro line.\n" ||
		hits[2].Text != "# Beta\nshort\n" || hits[3].Text != "" || hits[0].Truncated || b.Hits != 0 {
		t.Errorf("Text: %+v, Budget %+v", hits, b)
	}
	hits = []Hit{{Name: "docs/a.md", Anchor: "alpha"}, {Name: "docs/b.md", Anchor: "beta"}}
	b = TextBudget{Hits: 3, Bytes: 20}
	if err := r.AttachText(ctx, "w", hits, &b); err != nil {
		t.Fatal(err)
	}
	if hits[0].Text != "# Alpha\nline one\n" || !hits[0].Truncated || hits[1].Text != "" || b.Bytes != 0 {
		t.Errorf("gekürzt: %+v, Budget %+v", hits, b)
	}
}

// Reihenfolge des Joins (Task 053, Review): searchSQL legt sie mit CROSS JOIN
// fest — FTS5 liefert die Treffer der Teilanfrage in einem Durchgang,
// sections kommt je Treffer über die id dazu. Mit JOIN nimmt SQLite sections
// als äußere Schleife und fragt FTS5 je Abschnitt der Collection. Die Zeilen
// sind in beiden Fällen dieselben, in derselben Reihenfolge und mit demselben
// Rang, für beide Werte von doc_fields. Das gilt auch bei Gleichstand: Den
// gibt es nur zwischen lebenden Zeilen gleichen Namens (etwa mitten in einer
// Umbenennung), dort entscheidet die Reihenfolge, in der SQLite die Zeilen
// liefert, und beide Pläne liefern Zeilen eines Namens nach ihrer id.
func TestSearchJoinOrder(t *testing.T) {
	words := []string{"harbor", "lantern", "meadow", "orchard", "pebble", "quarry", "rivet", "saddle", "timber",
		"beacon", "cobble", "retryCount", "common"}
	word := func(i int) string { return words[i%len(words)] }
	docs := func(from, to int) []contract.Row {
		var out []contract.Row
		for d := from; d < to; d++ {
			var b strings.Builder
			fmt.Fprintf(&b, "---\ntitle: Notes on %s %s\ndescription: About %s.\n---\n", word(d), word(d*3+1), word(d*5+2))
			for s := range 1 + d%4 {
				fmt.Fprintf(&b, "%s Part %d %s\n", strings.Repeat("#", 1+s%2), s, word(d+s*7))
				for k := range 4 + (d*s+d)%17 {
					b.WriteString(word(d*k+s*s+k) + " ")
				}
				b.WriteString("\n")
			}
			coll := "w"
			if d%5 == 4 {
				coll = "v"
			}
			out = append(out, row(fmt.Sprintf("d%02d", d), coll, fmt.Sprintf("docs/g%d/doc%02d.md", d%3, d), int64(d+1), 1,
				b.String()))
		}
		return out
	}
	// Lebende Zeilen gleichen Namens, über drei Seiten geschrieben, damit ihre
	// ids zwischen denen der übrigen Dokumente liegen: same dreimal mit
	// demselben Text, twin dreimal mit gleich langen, aber verschiedenen
	// Überschriften — gleicher Rang, verschiedene Anker.
	same := "---\ntitle: Notes on harbor\n---\n# One meadow\nharbor lantern meadow common\n" +
		"## Two\norchard pebble harbor\n"
	twin := func(side string) string {
		return "---\ntitle: Twin harbor\ndescription: About lantern.\n---\n# " + side + " meadow\nharbor lantern meadow\n" +
			"## " + side + " two\norchard pebble harbor common\n"
	}
	r := readReplica(t, 100, append(docs(0, 8), row("x1", "w", "docs/same.md", 51, 1, same),
		row("y2", "w", "docs/g1/twin.md", 52, 1, twin("Right")))...)
	applyRows(t, r, append(docs(8, 16), row("y1", "w", "docs/g1/twin.md", 53, 1, twin("Left")),
		row("x2", "w", "docs/same.md", 54, 1, same))...)
	applyRows(t, r, append(docs(16, 24), row("x3", "w", "docs/same.md", 55, 1, same),
		row("y3", "w", "docs/g1/twin.md", 56, 1, twin("Middle")))...)
	ctx := context.Background()
	plan := func(query string, args ...any) string {
		t.Helper()
		rows, err := r.db.QueryContext(ctx, "EXPLAIN QUERY PLAN "+query, args...)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out strings.Builder
		for rows.Next() {
			var id, parent, notused int
			var detail string
			if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
				t.Fatal(err)
			}
			out.WriteString(detail + "\n")
		}
		return out.String()
	}
	// ranks liefert je Zeile id, Name, Anker, Stelle im Dokument und Rang, den
	// Rang auf das Bit.
	type ranked struct {
		id           int64
		name, anchor string
		ord          int
		rank         uint64
	}
	ranks := func(query string, args ...any) []ranked {
		t.Helper()
		i, j := strings.Index(query, "ORDER BY "), strings.Index(query, ", s.name, s.ord")
		if i < 0 || j < i {
			t.Fatalf("Anfrage ohne den erwarteten Rang:\n%s", query)
		}
		rows, err := r.db.QueryContext(ctx, strings.Replace(query, searchColumns,
			`s.id, s.name, s.anchor, s.ord, `+query[i+len("ORDER BY "):j], 1), args...)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []ranked
		for rows.Next() {
			var x ranked
			var rank float64
			if err := rows.Scan(&x.id, &x.name, &x.anchor, &x.ord, &rank); err != nil {
				t.Fatal(err)
			}
			x.rank = math.Float64bits(rank)
			out = append(out, x)
		}
		return out
	}
	matches := [][2]string{
		{`"harbor"`, `"harbor"`}, {`"meadow"`, `"meadow"`}, {`"harbor" AND "lantern"`, `"harbor" OR "lantern"`},
		{`"harbor" OR "lantern" OR "meadow"`, `"harbor" OR "lantern" OR "meadow"`}, {`"notes"`, `"notes"`},
		{`"twin" OR "two"`, `"twin" OR "two"`}, {`"common" AND "pebble"`, `"common" OR "pebble"`},
		{`("retryCount" OR "retry count")`, `("retryCount" OR "retry count")`}, {`"zebra"`, `"zebra"`},
	}
	for _, mode := range []string{DocFieldsSection, DocFieldsDocument} {
		p := DefaultSearchParams()
		p.DocFields = mode
		forced, withDoc, err := searchSQL(p)
		if err != nil {
			t.Fatal(err)
		}
		free := strings.Replace(forced, "sections_fts CROSS JOIN sections s", "sections_fts JOIN sections s", 1)
		if free == forced {
			t.Fatalf("doc_fields %s: Anfrage ohne CROSS JOIN:\n%s", mode, forced)
		}
		// FTS5 läuft einmal, sections kommt über den Primärschlüssel dazu.
		args := []any{`"harbor"`, "w", "docs/", "docs0", 50}
		if withDoc {
			args = append([]any{`"harbor"`}, args...)
		}
		steps := plan(forced, args...)
		fts, sec := strings.Index(steps, "SCAN sections_fts"), strings.Index(steps, "SEARCH s USING INTEGER PRIMARY KEY")
		if fts < 0 || sec < fts {
			t.Errorf("doc_fields %s: sections_fts ist nicht die äußere Schleife:\n%s", mode, steps)
		}
		// ties zählt Gleichstände in der ganzen Ordnung (Rang, Name, Stelle),
		// tiedAnchors die davon zwischen verschiedenen Abschnitten.
		ties, tiedAnchors := 0, 0
		for _, m := range matches {
			for _, in := range [][2]string{{"w", "docs/"}, {"w", "docs/g1/"}, {"v", "docs/"}} {
				// Kleine Grenzen schneiden mitten durch einen Gleichstand.
				limits := []int{1, 2, 3, 50}
				if in[0] == "v" {
					limits = []int{50}
				}
				for _, limit := range limits {
					args := []any{m[0], in[0], in[1], in[1][:len(in[1])-1] + "0", limit}
					if withDoc {
						args = append([]any{m[1]}, args...)
					}
					at := fmt.Sprintf("doc_fields %s, %s in %s %s, limit %d", mode, m[0], in[0], in[1], limit)
					want, got := ranks(free, args...), ranks(forced, args...)
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("%s: Zeilen\n%v\nmit JOIN\n%v", at, got, want)
					}
					// Die Anfrage selbst, ohne die Spalte mit dem Rang.
					hits, err := r.match(ctx, forced, m[0], args...)
					if err != nil || len(hits) != len(got) {
						t.Fatalf("%s: %d Zeilen, mit Rang %d (%v)", at, len(hits), len(got), err)
					}
					for i, x := range got {
						if x.id != hits[i].id {
							t.Errorf("%s: Zeile %d ist %d, mit Rang %d", at, i, hits[i].id, x.id)
						}
						if i == 0 {
							continue
						}
						if y := got[i-1]; x.rank == y.rank && x.name == y.name && x.ord == y.ord {
							ties++
							if x.anchor != y.anchor {
								tiedAnchors++
							}
						}
					}
				}
			}
		}
		// Der Vergleich trägt nur, wenn die Texte Gleichstände enthalten, auch
		// solche zwischen verschiedenen Abschnitten.
		if ties == 0 || tiedAnchors == 0 {
			t.Errorf("doc_fields %s: %d Gleichstände, %d davon zwischen verschiedenen Abschnitten", mode, ties, tiedAnchors)
		}
	}
}
