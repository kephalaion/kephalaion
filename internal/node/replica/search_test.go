package replica

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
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

// Die Felder des Dokuments heben mit LeadDoc den ersten Abschnitt, mit
// OtherDoc die übrigen; ein Bezeichner trifft über seine Form in idents.
func TestSearchLeadAndIdents(t *testing.T) {
	r := readReplica(t, 10,
		row("d1", "w", "docs/rotation.md", 1, 1, "---\ntitle: Token rotation\n---\n# Overview\nGeneral text.\n"+
			"## Steps\nRun the command.\n## Rotation schedule\nEvery rotation runs weekly.\n"),
		row("d2", "w", "docs/config.md", 2, 1, "# Config\nSet cacheFlushLimit before start.\n"),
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

// Ein deutsches Schlagwort findet den englischen Abschnitt über keywords;
// für Dokumente ohne das Feld ändert sein Gewicht nichts.
func TestSearchKeywords(t *testing.T) {
	r := readReplica(t, 10,
		row("d1", "w", "docs/hive.md", 1, 1, "---\ntitle: Hive inspection\nkeywords:\n  - Bienenstock\n  - Wabenkontrolle\n"+
			"  - Imkerei\n---\n# Hive inspection\nOpen the lid and look inside.\n## Frames\nCheck each frame for brood.\n"),
		row("d2", "w", "docs/honey.md", 2, 1, "# Honey harvest\nExtract the honey from the frames.\n## Storage\n"+
			"Keep jars cool and dry.\n"),
		row("d3", "w", "docs/tools.md", 3, 1, "# Tools\nA smoker calms the bees before you open the lid.\n"),
	)
	ctx := context.Background()
	p := DefaultSearchParams()
	hits, err := r.Search(ctx, "w", "docs/", []string{"Wie mache ich die Wabenkontrolle im Bienenstock?"}, 10, p)
	if err != nil || len(hits) == 0 || hits[0].Name != "docs/hive.md" || hits[0].Anchor != "hive-inspection" {
		t.Fatalf("deutsches Schlagwort: %+v %v", hits, err)
	}
	// Ohne Gewicht der Spalte findet die Anfrage das Dokument zwar (MATCH
	// gilt allen Spalten), aber nicht mehr vor den anderen.
	keys := func(p SearchParams, q string) []string {
		t.Helper()
		hits, err := r.Search(ctx, "w", "docs/", []string{q}, 10, p)
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, h := range hits {
			out = append(out, h.Name+"#"+h.Anchor)
		}
		return out
	}
	off := DefaultSearchParams()
	off.Weights.Keywords = 0
	for _, q := range []string{"open the lid", "honey frames", "keep jars cool"} {
		if a, b := keys(p, q), keys(off, q); !reflect.DeepEqual(a, b) {
			t.Errorf("%q: mit keywords %v, ohne %v", q, a, b)
		}
	}
	if got := keys(p, "Imkerei"); !reflect.DeepEqual(got, []string{"docs/hive.md#hive-inspection"}) {
		t.Errorf("Imkerei: %v", got)
	}
}
