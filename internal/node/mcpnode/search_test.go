package mcpnode

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/kephalaion/kephalaion/internal/contract"
	"github.com/kephalaion/kephalaion/internal/node/replica"
)

const guide = "---\ntitle: Node guide\ndescription: How a node syncs.\nquestions:\n  - How does the node sync?\n---\n" +
	"# Setup\nInstall the binary.\n## Sync\nThe node pulls pages from the hub.\n## Sync\nSecond sync section.\n"

// search über die lesbaren Collections: Treffer je Abschnitt, getrennt je
// Collection, Rang ab 1; nur unter docs/, ohne index.md und Mahnungen;
// path, limit, ohne Treffer der Hinweis. Ein Treffer geht an read mit
// section.
func TestSearch(t *testing.T) {
	e := newDocEnv(t)
	keph, team := e.hubs["keph"], e.hubs["team"]
	keph.put("wissen", "docs/manual/guide.md", guide)
	keph.put("wissen", "docs/other.md", "# Other\nNothing about pages.\n")
	keph.put("wissen", "notes/sync.md", "# Sync\nnode sync outside docs\n")
	keph.put("privat", "docs/p.md", "# Private\nnode sync private\n")
	id := keph.put("wissen", "docs/index.md", "# Documents\nnode sync index\n")
	keph.change(id, func(r *contract.Row) { r.CreatedBy, r.UpdatedBy = contract.SystemAuthor, contract.SystemAuthor })
	id = keph.put("wissen", "docs/m/README.md", "# m\nnode sync notice\n")
	keph.change(id, func(r *contract.Row) { r.CreatedBy, r.UpdatedBy = contract.SystemAuthor, contract.SystemAuthor })
	team.put("notizen", "docs/t.md", "# Team\nthe node syncs\n")
	e.sync(t)

	var out SearchOutput
	if _, errText := e.call(t, e.anna(), "search", SearchInput{Query: "How does the node sync?"}, &out); errText != "" {
		t.Fatal(errText)
	}
	var got []string
	for _, r := range out.Results {
		for _, h := range r.Hits {
			got = append(got, r.Address+" "+h.Name+"#"+h.Section.Anchor)
			if h.Rank < 1 {
				t.Errorf("Rang %d", h.Rank)
			}
		}
	}
	for _, want := range []string{"keph:wissen docs/manual/guide.md#sync", "keph:privat docs/p.md#private",
		"team:notizen docs/t.md#team"} {
		if !strings.Contains(strings.Join(got, "\n"), want) {
			t.Errorf("fehlt %s in\n%s", want, strings.Join(got, "\n"))
		}
	}
	for _, not := range []string{"notes/sync.md", "docs/index.md", "docs/m/README.md"} {
		if strings.Contains(strings.Join(got, "\n"), not) {
			t.Errorf("%s ist ein Treffer", not)
		}
	}
	if out.Hint != "" || out.Results[0].Address != "keph:privat" {
		t.Errorf("Reihenfolge oder Hinweis: %+v", out)
	}
	var first SearchHit
	for _, r := range out.Results {
		if r.Address == "keph:wissen" {
			first = r.Hits[0]
			if r.Hits[0].Rank != 1 {
				t.Errorf("Rang: %+v", r.Hits)
			}
		}
	}
	if first.Name != "docs/manual/guide.md" || first.Title != "Node guide" || first.Description != "How a node syncs." ||
		!reflect.DeepEqual(first.Section.Headings, []string{"Setup", "Sync"}) || first.Excerpt == "" {
		t.Errorf("erster Treffer: %+v", first)
	}

	// otto liest nur keph:wissen; path und limit.
	out = SearchOutput{}
	e.call(t, e.otto(), "search", SearchInput{Query: "sync", Path: "docs/manual", Limit: 1}, &out)
	if len(out.Results) != 1 || out.Results[0].Address != "keph:wissen" || len(out.Results[0].Hits) != 1 {
		t.Errorf("otto, path, limit: %+v", out)
	}
	// Ohne Treffer: Hinweis auf docs/index.md.
	out = SearchOutput{}
	e.call(t, e.otto(), "search", SearchInput{Query: "zebra", Collection: "keph:wissen"}, &out)
	if len(out.Results) != 0 || !strings.Contains(out.Hint, "docs/index.md") {
		t.Errorf("ohne Treffer: %+v", out)
	}
	for _, c := range []struct {
		in   SearchInput
		want string
	}{
		{SearchInput{Query: " ?! "}, "query fehlt"},
		{SearchInput{Query: "x", Path: "notes"}, "nur unter docs/"},
		{SearchInput{Query: "x", Collection: "keph:privat"}, "nicht lesbar"},
		{SearchInput{Query: "x", Limit: -1}, "limit"},
	} {
		if _, errText := e.call(t, e.otto(), "search", c.in, nil); !strings.Contains(errText, c.want) {
			t.Errorf("%+v: %q", c.in, errText)
		}
	}

	// Der Treffer an read mit section: nur dieser Abschnitt.
	var rd ReadOutput
	if _, errText := e.call(t, e.otto(), "read", ReadInput{Collection: "keph:wissen", Name: first.Name,
		Section: first.Section.Anchor}, &rd); errText != "" {
		t.Fatal(errText)
	}
	if rd.Content == nil || !strings.HasPrefix(*rd.Content, "## Sync\n") || rd.Section == nil ||
		rd.Section.Anchor != first.Section.Anchor || rd.Section.Heading != "Sync" {
		t.Errorf("read section: %+v", rd)
	}
	for anchor, want := range map[string]string{"sync": "## Sync\nThe node pulls pages from the hub.\n",
		"sync-1": "## Sync\nSecond sync section.\n", "setup": "# Setup\nInstall the binary.\n"} {
		rd = ReadOutput{}
		if _, errText := e.call(t, e.otto(), "read", ReadInput{Collection: "keph:wissen", Name: first.Name,
			Section: anchor}, &rd); errText != "" || rd.Content == nil || *rd.Content != want {
			t.Errorf("Anker %s: %q %+v", anchor, errText, rd)
		}
	}
}

// read mit einem Anker, den es nicht gibt: isError mit error.code
// section_not_found; Verzeichnis und content: false sind ungültig, none
// bleibt none.
func TestReadSectionNotFound(t *testing.T) {
	e := newDocEnv(t)
	e.hubs["keph"].put("wissen", "docs/a.md", "# A\ntext\n")
	e.sync(t)
	res, errText := e.call(t, e.otto(), "read", ReadInput{Collection: "keph:wissen", Name: "docs/a.md", Section: "fehlt"}, nil)
	var out ReadOutput
	b, _ := json.Marshal(res.StructuredContent)
	_ = json.Unmarshal(b, &out)
	if !res.IsError || out.Error == nil || out.Error.Code != CodeSectionNotFound || !strings.Contains(errText, "fehlt") ||
		out.Name != "docs/a.md" || out.Kind != KindDocument {
		t.Errorf("section_not_found: %+v, %q", out, errText)
	}
	if _, errText := e.call(t, e.otto(), "read", ReadInput{Collection: "keph:wissen", Name: "docs", Section: "a"},
		nil); !strings.Contains(errText, "Verzeichnis") {
		t.Errorf("Verzeichnis: %q", errText)
	}
	no := false
	if _, errText := e.call(t, e.otto(), "read", ReadInput{Collection: "keph:wissen", Name: "docs/a.md", Section: "a",
		Content: &no}, nil); !strings.Contains(errText, "content: false") {
		t.Errorf("content false: %q", errText)
	}
	var none ReadOutput
	if _, errText := e.call(t, e.otto(), "read", ReadInput{Collection: "keph:wissen", Name: "docs/b.md", Section: "a"},
		&none); errText != "" || none.Kind != KindNone {
		t.Errorf("none: %+v %q", none, errText)
	}
}

// changes mit frontmatter: je geändertem .md-Dokument sein Frontmatter,
// nicht bei Löschmarken und anderen Dateien; der cursor bleibt gültig.
func TestChangesFrontmatter(t *testing.T) {
	e := newDocEnv(t)
	keph := e.hubs["keph"]
	var start ChangesOutput
	e.call(t, e.otto(), "changes", ChangesInput{Collection: "keph:wissen"}, &start)
	keph.put("wissen", "docs/a.md", "---\ntitle: A\ndescription: About a.\n---\n")
	keph.put("wissen", "docs/kaputt.md", "---\ntitle: [\n---\n")
	keph.put("wissen", "docs/x.txt", "---\ntitle: X\n---\n")
	gone := keph.put("wissen", "docs/weg.md", "---\ntitle: W\n---\n")
	keph.rm(gone)
	e.sync(t)
	var out ChangesOutput
	if _, errText := e.call(t, e.otto(), "changes", ChangesInput{Collection: "keph:wissen", Cursor: start.Cursor,
		Frontmatter: true}, &out); errText != "" {
		t.Fatal(errText)
	}
	byName := map[string]Change{}
	for _, c := range out.Changes {
		byName[c.Name] = c
	}
	if fm, _ := byName["docs/a.md"].Frontmatter.(map[string]any); fm["title"] != "A" || fm["description"] != "About a." {
		t.Errorf("a.md: %+v", byName["docs/a.md"])
	}
	if byName["docs/kaputt.md"].FrontmatterError == "" || byName["docs/x.txt"].Frontmatter != nil ||
		byName["docs/weg.md"].Frontmatter != nil || !byName["docs/weg.md"].Deleted {
		t.Errorf("Sonderfälle: %+v", out.Changes)
	}
	// Ohne frontmatter wie bisher; derselbe cursor gilt.
	var plain ChangesOutput
	if _, errText := e.call(t, e.otto(), "changes", ChangesInput{Collection: "keph:wissen", Cursor: start.Cursor},
		&plain); errText != "" || len(plain.Changes) != len(out.Changes) || plain.Changes[0].Frontmatter != nil {
		t.Errorf("ohne frontmatter: %+v %q", plain, errText)
	}
}

// Ein eigener Schreibvorgang steht sofort im Index: search findet ihn ohne
// Abgleich, wie read und list (Anleitung für Clients, Beschreibung von
// search).
func TestSearchFindsOwnWrite(t *testing.T) {
	e := newDocEnv(t)
	out := e.callWrite(t, e.anna(), "create", CreateInput{Collection: "keph:wissen", Name: "docs/probe.md",
		Content: "# Probe\nzanzibar quokka\n"})
	if out.Error != nil {
		t.Fatalf("create: %+v", out.Error)
	}
	var got SearchOutput
	if _, errText := e.call(t, e.anna(), "search", SearchInput{Query: "zanzibar quokka"}, &got); errText != "" {
		t.Fatal(errText)
	}
	var names []string
	for _, r := range got.Results {
		for _, h := range r.Hits {
			names = append(names, r.Address+" "+h.Name)
		}
	}
	if !reflect.DeepEqual(names, []string{"keph:wissen docs/probe.md"}) {
		t.Errorf("Treffer ohne Abgleich: %v", names)
	}
}

// Mehrere Formulierungen: queries allein, query und queries zusammen, leere
// Einträge fallen weg, zu viele sind ein Fehler.
func TestSearchQueries(t *testing.T) {
	e := newDocEnv(t)
	keph := e.hubs["keph"]
	keph.put("wissen", "docs/a.md", "# Rotation\nThe token rotates weekly.\n")
	keph.put("wissen", "docs/b.md", "# Schlüssel\nDer Schlüssel wird gedreht.\n")
	e.sync(t)
	names := func(in SearchInput) ([]string, string) {
		t.Helper()
		var out SearchOutput
		_, errText := e.call(t, e.otto(), "search", in, &out)
		var got []string
		for _, r := range out.Results {
			for _, h := range r.Hits {
				got = append(got, h.Name)
			}
		}
		return got, errText
	}
	if got, errText := names(SearchInput{Queries: []string{"token rotation"}}); errText != "" ||
		!reflect.DeepEqual(got, []string{"docs/a.md"}) {
		t.Errorf("queries allein: %v %q", got, errText)
	}
	got, errText := names(SearchInput{Query: "token rotation", Queries: []string{"Schlüssel gedreht"}})
	if errText != "" || !reflect.DeepEqual(got, []string{"docs/a.md", "docs/b.md"}) {
		t.Errorf("query und queries: %v %q", got, errText)
	}
	if got, errText := names(SearchInput{Queries: []string{"", " ?! ", "Schlüssel"}}); errText != "" ||
		!reflect.DeepEqual(got, []string{"docs/b.md"}) {
		t.Errorf("leere Einträge: %v %q", got, errText)
	}
	for _, c := range []struct {
		in   SearchInput
		want string
	}{
		{SearchInput{Queries: []string{"", " "}}, "query fehlt"},
		{SearchInput{}, "query fehlt"},
		{SearchInput{Query: "a", Queries: []string{"b", "c", "d", "e", "f"}}, "höchstens 5"},
		{SearchInput{Queries: []string{"a", "b", "c", "d", "e", "f"}}, "höchstens 5"},
	} {
		if _, errText := e.call(t, e.otto(), "search", c.in, nil); !strings.Contains(errText, c.want) {
			t.Errorf("%+v: %q", c.in, errText)
		}
	}
}

// SearchResultOf: Rang ab 1, headings nie null, also nur, wenn der Treffer
// weitere Abschnitte nennt — die Antwort mit den Standardwerten kennt das
// Feld nicht.
func TestSearchResultOf(t *testing.T) {
	hits := []replica.Hit{
		{Name: "docs/a.md", Anchor: "alpha", Heading: "Alpha", Headings: []string{"Alpha"}, Title: "A", Excerpt: "x",
			Also: []replica.SectionRef{{Heading: "Beta", Anchor: "beta"}}},
		{Name: "docs/b.md", Title: "B", Excerpt: "y"},
	}
	res := SearchResultOf("keph:wissen", hits)
	want := SearchResult{Address: "keph:wissen", Hits: []SearchHit{
		{Rank: 1, Name: "docs/a.md", Title: "A", Section: HitSection{Heading: "Alpha", Headings: []string{"Alpha"},
			Anchor: "alpha"}, Excerpt: "x", Also: []HitAlso{{Heading: "Beta", Anchor: "beta"}}},
		{Rank: 2, Name: "docs/b.md", Title: "B", Section: HitSection{Headings: []string{}}, Excerpt: "y"},
	}}
	if !reflect.DeepEqual(res, want) {
		t.Errorf("%+v, erwartet %+v", res, want)
	}
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), `"also"`); n != 1 || !strings.Contains(string(b), `"also":[{"heading":"Beta","anchor":"beta"}]`) {
		t.Errorf("JSON: %s", b)
	}
}

// Die besten drei Treffer tragen text wie read mit section, zusammen
// höchstens max_tokens; ein gekürzter trägt truncated.
func TestSearchText(t *testing.T) {
	e := newDocEnv(t)
	keph := e.hubs["keph"]
	for _, n := range []string{"a", "b", "c", "d"} {
		keph.put("wissen", "docs/"+n+".md", "# Quokka "+n+"\nquokka line one\nquokka line two\n")
	}
	e.sync(t)
	var out SearchOutput
	if _, errText := e.call(t, e.otto(), "search", SearchInput{Query: "quokka"}, &out); errText != "" {
		t.Fatal(errText)
	}
	hits := out.Results[0].Hits
	if len(hits) != 4 {
		t.Fatalf("Treffer: %+v", hits)
	}
	for i, h := range hits {
		want := ""
		if i < 3 {
			want = "# " + h.Section.Heading + "\nquokka line one\nquokka line two\n"
		}
		if h.Text != want || h.Truncated {
			t.Errorf("Treffer %d: %q %v", i, h.Text, h.Truncated)
		}
	}
	out = SearchOutput{}
	if _, errText := e.call(t, e.otto(), "search", SearchInput{Query: "quokka", MaxTokens: 7}, &out); errText != "" {
		t.Fatal(errText)
	}
	if h := out.Results[0].Hits[0]; !h.Truncated || h.Text != "# "+h.Section.Heading+"\nquokka line one\n" ||
		out.Results[0].Hits[1].Text != "" {
		t.Errorf("gekürzt: %+v", out.Results[0].Hits)
	}
	if _, errText := e.call(t, e.otto(), "search", SearchInput{Query: "quokka", MaxTokens: -1}, nil); !strings.Contains(errText, "max_tokens") {
		t.Errorf("max_tokens -1: %q", errText)
	}
}
