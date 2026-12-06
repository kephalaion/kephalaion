//go:build searcheval

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kephalaion/kephalaion/internal/fusion"
	"github.com/kephalaion/kephalaion/internal/node/replica"
	"github.com/kephalaion/kephalaion/internal/sections"
)

// Alle Daten hier sind erfunden.

var testChunks = []codeChunk{
	{ID: "shop/kasse.py::<module>", Path: "shop/kasse.py", Symbol: "<module>", Start: 1, End: 30, Kind: "module",
		Text: "shop/kasse.py\n\n\"\"\"Kasse.\"\"\"\nRABATT_GRENZE = 50"},
	{ID: "shop/kasse.py::Kasse", Path: "shop/kasse.py", Symbol: "Kasse", Start: 5, End: 20, Kind: "class",
		Text: "shop/kasse.py › Kasse\n\nclass Kasse:\n    \"\"\"Rechnet Bons ab.\"\"\"\n    waehrung = 'EUR'"},
	{ID: "shop/kasse.py::Kasse.bonSumme", Path: "shop/kasse.py", Symbol: "Kasse.bonSumme", Start: 8, End: 12,
		Kind: "method", Text: "shop/kasse.py › Kasse › bonSumme\n\ndef bonSumme(self, posten):\n    # Summe der Posten\n" +
			"    ~~~ kein Zaun ~~~\n    return sum(p.preis for p in posten)"},
	{ID: "shop/lager.py::buche_eingang", Path: "shop/lager.py", Symbol: "buche_eingang", Start: 3, End: 9,
		Kind: "function", Text: "shop/lager.py › buche_eingang\n\ndef buche_eingang(artikel, menge):\n" +
			"    \"\"\"Bucht den Wareneingang ins Lager.\"\"\"\n    artikel.bestand += menge"},
}

func TestCodeSplits(t *testing.T) {
	var cases []codeCase
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		cases = append(cases, codeCase{ID: id, Group: "inhalt", Origin: "selbst"})
	}
	cases = append(cases, codeCase{ID: "f", Group: "bezeichner", Origin: "verlauf"},
		codeCase{ID: "g", Group: "inhalt", Origin: "selbst", Split: "test"})
	s := codeSplits(cases)
	dev := 0
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		if s[id] == "dev" {
			dev++
		}
	}
	// 5 Fälle einer Schicht: round(3) dev; die einzelne Schicht ist dev.
	if dev != 3 || s["f"] != "dev" || s["g"] != "test" {
		t.Errorf("Split: %v", s)
	}
	if !reflect.DeepEqual(s, codeSplits(cases)) {
		t.Error("Split nicht fest")
	}
}

// Ein Stück wird genau ein Abschnitt mit dem Symbol als Überschrift; ein
// # im Code ist keine Überschrift, ~~~ im Code schließt den Zaun nicht.
func TestCodeMarkdown(t *testing.T) {
	md := codeMarkdown(testChunks[2])
	d := sections.Parse("docs/c/00002.md", md)
	if d.Title != "shop/kasse.py" {
		t.Errorf("Titel: %q", d.Title)
	}
	var heads []string
	for _, s := range d.Sections {
		if s.Heading != "" {
			heads = append(heads, s.Heading)
		}
	}
	if !reflect.DeepEqual(heads, []string{"Kasse.bonSumme"}) {
		t.Errorf("Überschriften: %v\n%s", heads, md)
	}
	if strings.Contains(md, "› bonSumme") {
		t.Errorf("Kopfzeile des Textes steht noch im Dokument:\n%s", md)
	}
}

func newCodeIndex(t *testing.T) *codeIndex {
	t.Helper()
	ci, err := buildCodeIndex(context.Background(), filepath.Join(t.TempDir(), "code.db"), testChunks)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ci.r.Close() })
	return ci
}

// B findet Stücke über Wörter und über Teile eines camelCase-Bezeichners;
// eine Zusatzliste aus Schlüsseln von keyOf geht in dieselbe RRF.
func TestCodeIndexSearch(t *testing.T) {
	ci := newCodeIndex(t)
	ctx := context.Background()
	first := func(q string, extra ...fusion.List) string {
		hits, err := ci.r.Search(ctx, codeCollection, "docs/", []string{q}, 5, replica.DefaultSearchParams(), extra...)
		if err != nil {
			t.Fatal(err)
		}
		if len(hits) == 0 {
			return ""
		}
		return ci.chunkOf[hits[0].Name]
	}
	if got := first("Wareneingang Lager buchen"); got != "shop/lager.py::buche_eingang" {
		t.Errorf("Wörter: %q", got)
	}
	if got := first("bon summe"); got != "shop/kasse.py::Kasse.bonSumme" {
		t.Errorf("camelCase-Teile: %q", got)
	}
	if got := first("bonSumme"); got != "shop/kasse.py::Kasse.bonSumme" {
		t.Errorf("Bezeichner: %q", got)
	}
	heavy := fusion.List{Weight: 100, Keys: []string{ci.keyOf["shop/kasse.py::<module>"]}}
	if got := first("Wareneingang Lager buchen", heavy); got != "shop/kasse.py::<module>" {
		t.Errorf("Zusatzliste: %q", got)
	}
	if len(ci.keyOf) != len(testChunks) || len(ci.chunkOf) != len(testChunks) {
		t.Errorf("Zuordnung: %d/%d", len(ci.keyOf), len(ci.chunkOf))
	}
}

// writeDocs ersetzt ein Dokument in einer vorhandenen Replica, und der Index
// folgt.
func TestWriteDocsReindex(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "r.db")
	r, err := replica.Create(ctx, path, "h", "e")
	if err != nil {
		t.Fatal(err)
	}
	r.Close()
	if err := writeDocs(ctx, path, "doku", map[string]string{"docs/a.md": "# A\n\nAprikose\n"}); err != nil {
		t.Fatal(err)
	}
	if err := writeDocs(ctx, path, "doku", map[string]string{"docs/a.md": "# A\n\nBirne\n"}); err != nil {
		t.Fatal(err)
	}
	r, err = replica.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for q, want := range map[string]int{"Aprikose": 0, "Birne": 1} {
		hits, err := r.Search(ctx, "doku", "docs/", []string{q}, 5, replica.DefaultSearchParams())
		if err != nil {
			t.Fatal(err)
		}
		if len(hits) != want {
			t.Errorf("%s: %d Treffer", q, len(hits))
		}
	}
}

// applyDocVariant ersetzt die Doku in einer Kopie; die Quelle bleibt.
func TestApplyDocVariant(t *testing.T) {
	ctx := context.Background()
	tmp, err := os.MkdirTemp("/tmp", "searcheval-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(tmp) })
	src := filepath.Join(tmp, "r.db")
	r, err := replica.Create(ctx, src, "h", "e")
	if err != nil {
		t.Fatal(err)
	}
	r.Close()
	if err := writeDocs(ctx, src, "doku", map[string]string{"docs/code/a.md": "# A\n\nAprikose\n",
		"docs/code/b.md": "# B\n\nQuitte\n"}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(tmp, "v1")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for n, c := range map[string]string{"a.md": "# A\n\nBirne\n", "g.md": "# G\n\nGlossar Birne\n", "x.txt": "Birne"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	dst, err := applyDocVariant(ctx, src, "doku", "docs/code/", dir)
	if err != nil {
		t.Fatal(err)
	}
	if dst != dir+".db" {
		t.Errorf("Kopie: %s", dst)
	}
	count := func(path, q string) int {
		r, err := replica.Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		hits, err := r.Search(ctx, "doku", "docs/", []string{q}, 5, replica.DefaultSearchParams())
		if err != nil {
			t.Fatal(err)
		}
		return len(hits)
	}
	if count(src, "Birne") != 0 || count(src, "Aprikose") != 1 {
		t.Error("Quelle verändert")
	}
	if count(dst, "Birne") != 2 || count(dst, "Aprikose") != 0 || count(dst, "Quitte") != 1 {
		t.Error("Variante nicht eingespielt")
	}
	if _, err := applyDocVariant(ctx, src, "doku", "docs/code/", "/var/lib/v1"); err == nil ||
		!strings.Contains(err.Error(), "nur unter /tmp") {
		t.Errorf("Verzeichnis außerhalb von /tmp: %v", err)
	}
}

func TestNamesAndRefs(t *testing.T) {
	text := "See `shop/kasse.py:8` and `shop/lager.py:4-6`; not `oldshop/kasse.py` alone."
	var got []string
	for _, m := range refPattern.FindAllStringSubmatch(text, -1) {
		got = append(got, m[1]+":"+m[2])
	}
	if !reflect.DeepEqual(got, []string{"shop/kasse.py:8", "shop/lager.py:4"}) {
		t.Errorf("Verweise: %v", got)
	}
	if !namesPath("in `shop/kasse.py`.", "shop/kasse.py") || namesPath("in oldshop/kasse.py", "shop/kasse.py") ||
		namesPath("shop/kasse.pyc", "shop/kasse.py") {
		t.Error("namesPath")
	}
	g := codeGold{Path: "shop/kasse.py", Symbol: "Kasse.bonSumme"}
	if !namesSymbol("`shop/kasse.py` — `Kasse.bonSumme` sums", g) || !namesSymbol("shop/kasse.py::Kasse.bonSumme", g) {
		t.Error("namesSymbol: ausdrücklich")
	}
	if namesSymbol("`Kasse.bonSumme` ohne Datei", g) || namesSymbol("shop/kasse.py with Kasse.bonSummeAlt", g) ||
		namesSymbol("shop/kasse.py", codeGold{Path: "shop/kasse.py", Symbol: moduleSymbol}) {
		t.Error("namesSymbol: zu weit")
	}
}

func testJudge() judge {
	byID := map[string]codeChunk{}
	for _, c := range testChunks {
		byID[c.ID] = c
	}
	doc := &codeDoc{sections: map[string]*docSection{
		"docs/x.md#how": {key: "docs/x.md#how", heading: "How", text: "## How\n\nThe till in `shop/kasse.py` adds up.",
			chunks: map[string]bool{}},
		"docs/x.md#key-places-in-the-code": {key: "docs/x.md#key-places-in-the-code", heading: keyPlacesHeading,
			text: "## Key places in the code\n\n- `shop/kasse.py:9` — sum", chunks: map[string]bool{
				"shop/kasse.py::Kasse.bonSumme": true}},
	}}
	return judge{chunks: byID, doc: doc}
}

func TestJudgeScore(t *testing.T) {
	j := testJudge()
	c := codeCase{ID: "k1", Group: "inhalt", Gold: []codeGold{{Path: "shop/kasse.py", Symbol: "Kasse.bonSumme"}}}
	r := j.score(c, wayA, []item{docItem("docs/x.md#how"), docItem("docs/x.md#key-places-in-the-code")})
	if r.FirstFile != 1 || r.FirstSymbol != 2 || !r.KeyPlaces || r.RecallSym != 1 {
		t.Errorf("A: %+v", r)
	}
	r = j.score(c, wayB, []item{codeItem("shop/lager.py::buche_eingang"), codeItem("shop/kasse.py::Kasse"),
		codeItem("shop/kasse.py::Kasse.bonSumme")})
	if r.FirstFile != 2 || r.FirstSymbol != 3 || r.KeyPlaces {
		t.Errorf("B: %+v", r)
	}
	if f, s := j.coverage(c); !f || !s {
		t.Errorf("Abdeckung: %v %v", f, s)
	}
	other := codeCase{ID: "k2", Gold: []codeGold{{Path: "shop/lager.py", Symbol: "buche_eingang"}}}
	if f, s := j.coverage(other); f || s {
		t.Errorf("Abdeckung ohne Nennung: %v %v", f, s)
	}
	// Ein Stück aus einer Zuordnung trifft über seine Ziele, nie selbst.
	j.chunks["ui:1"] = codeChunk{ID: "ui:1", Path: "templates/kasse.html", Symbol: "ui:1", Kind: mappedKind,
		Targets: []codeGold{{Path: "shop/kasse.py", Symbol: "Kasse.bonSumme"}}}
	j.chunks["ui:2"] = codeChunk{ID: "ui:2", Path: "shop/kasse.py", Symbol: "Kasse.bonSumme", Kind: mappedKind}
	if f, s, _ := j.hit(codeItem("ui:1"), c.Gold[0]); !f || !s {
		t.Errorf("Zuordnung mit Ziel: %v %v", f, s)
	}
	if f, s, _ := j.hit(codeItem("ui:2"), c.Gold[0]); f || s {
		t.Errorf("Zuordnung ohne Ziel: %v %v", f, s)
	}
	if f, s, _ := j.hit(codeItem("ui:1"), codeGold{Path: "shop/kasse.py", Symbol: "Kasse"}); !f || s {
		t.Errorf("Zuordnung, andere Stelle derselben Datei: %v %v", f, s)
	}
	// Die zweite gleichnamige Definition (id mit #2) trifft dasselbe Symbol.
	j.chunks["shop/kasse.py::Kasse.bonSumme#2"] = codeChunk{ID: "shop/kasse.py::Kasse.bonSumme#2",
		Path: "shop/kasse.py", Symbol: "Kasse.bonSumme", Kind: "method"}
	if f, s, _ := j.hit(codeItem("shop/kasse.py::Kasse.bonSumme#2"), c.Gold[0]); !f || !s {
		t.Errorf("gleichnamige Definition: %v %v", f, s)
	}
	a := aggregateCode([]codeResult{r, {Way: wayB, Group: "inhalt", FirstSymbol: 1, FirstFile: 1}})
	if x := a["B/symbol/alle"]; x.n != 2 || x.h1 != 1 || x.h5 != 2 || x.mrr != 1+1.0/3 {
		t.Errorf("Zusammenfassung: %+v", x)
	}
}

// loadChunks lehnt eine doppelte id ab, statt ein Stück still zu verlieren.
func TestLoadChunksDuplicateID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chunks.jsonl")
	line := `{"id":"a.py::f","path":"a.py","symbol":"f"}` + "\n"
	if err := os.WriteFile(path, []byte(line+`{"id":"a.py::f#2","path":"a.py","symbol":"f"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := loadChunks(path); err != nil || len(got) != 2 {
		t.Fatalf("eindeutige ids: %v %v", got, err)
	}
	if err := os.WriteFile(path, []byte(line+line), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadChunks(path); err == nil || !strings.Contains(err.Error(), "doppelt") {
		t.Errorf("doppelte id: %v", err)
	}
}

// resolveRefs bildet einen Verweis auf dem Stand ab, der zu generated galt,
// und überträgt das Symbol über seinen Pfad auf den gemessenen Stand.
func TestResolveRefs(t *testing.T) {
	repo := t.TempDir()
	git := func(env []string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		cmd.Env = append(os.Environ(), env...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(s string) {
		if err := os.WriteFile(filepath.Join(repo, "kasse.py"), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	at := func(date string) []string {
		return []string{"GIT_AUTHOR_DATE=" + date, "GIT_COMMITTER_DATE=" + date}
	}
	git(nil, "init", "-q")
	git(nil, "config", "user.email", "t@example.invalid")
	git(nil, "config", "user.name", "t")
	write("def summe():\n    return 1\n")
	git(nil, "add", ".")
	git(at("2026-01-01T10:00:00+00:00"), "commit", "-qm", "eins")
	write("X = 1\n\n\n\ndef neu():\n    return 2\n\n\ndef summe():\n    return 1\n")
	git(at("2026-02-01T10:00:00+00:00"), "commit", "-qam", "zwei")
	chunker, err := filepath.Abs("codechunks.py")
	if err != nil {
		t.Fatal(err)
	}
	chunks := []codeChunk{{ID: "kasse.py::<module>", Path: "kasse.py", Symbol: "<module>"},
		{ID: "kasse.py::neu", Path: "kasse.py", Symbol: "neu"}, {ID: "kasse.py::summe", Path: "kasse.py", Symbol: "summe"}}
	cd := &codeDoc{
		sections: map[string]*docSection{
			"docs/alt.md#k": {key: "docs/alt.md#k", doc: "docs/alt.md", refs: []docRef{{"kasse.py", 2}, {"fehlt.py", 1}},
				chunks: map[string]bool{}},
			"docs/neu.md#k": {key: "docs/neu.md#k", doc: "docs/neu.md", refs: []docRef{{"kasse.py", 6}, {"kasse.py", 2}},
				chunks: map[string]bool{}},
		},
		generated: map[string]string{"docs/alt.md": "2026-01-15T00:00:00+00:00", "docs/neu.md": "2026-03-01T00:00:00Z"},
	}
	if err := cd.resolveRefs(context.Background(), repo, "HEAD", chunker, chunks); err != nil {
		t.Fatal(err)
	}
	// alt.md: Zeile 2 auf dem ersten Stand liegt in summe; neu.md: Zeile 6
	// in neu, Zeile 2 im Modulkopf.
	if got := cd.sections["docs/alt.md#k"].chunks; !reflect.DeepEqual(got, map[string]bool{"kasse.py::summe": true}) {
		t.Errorf("alt: %v", got)
	}
	if got := cd.sections["docs/neu.md#k"].chunks; !reflect.DeepEqual(got,
		map[string]bool{"kasse.py::neu": true, "kasse.py::<module>": true}) {
		t.Errorf("neu: %v", got)
	}
	s := cd.stats
	if s.Refs != 4 || s.Unresolved != 1 || s.ModuleLevel != 1 || s.Mapped != 3 || len(s.ByRev) != 2 {
		t.Errorf("Zählung: %+v", s)
	}
}
