//go:build searcheval

package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kephalaion/kephalaion/internal/fusion"
	"github.com/kephalaion/kephalaion/internal/sections"
)

func TestNormalizeAndDot(t *testing.T) {
	v := normalize([]float32{3, 4})
	if math.Abs(float64(v[0])-0.6) > 1e-6 || math.Abs(float64(v[1])-0.8) > 1e-6 {
		t.Errorf("normalize: %v", v)
	}
	if got := normalize([]float32{0, 0}); !reflect.DeepEqual(got, []float32{0, 0}) {
		t.Errorf("Nullvektor: %v", got)
	}
	if d := dot(v, v); math.Abs(float64(d)-1) > 1e-6 {
		t.Errorf("dot: %v", d)
	}
	e := &embedder{cfg: embedConfig{dims: 2}}
	if got := e.shape([]float32{3, 4, 12}); math.Abs(float64(got[0])-0.6) > 1e-6 || len(got) != 2 {
		t.Errorf("shape gekürzt: %v", got)
	}
}

// Rangliste nach Kosinus, bei Gleichstand nach Schlüssel, höchstens depth.
func TestVectorIndexSearch(t *testing.T) {
	x := &vectorIndex{
		keys: []string{"c#x", "a#x", "b#x", "d#x"},
		vecs: [][]float32{normalize([]float32{1, 1}), {1, 0}, {1, 0}, {0, 1}},
	}
	if got := x.search([]float32{1, 0}, 10); !reflect.DeepEqual(got, []string{"a#x", "b#x", "c#x", "d#x"}) {
		t.Errorf("Rangliste: %v", got)
	}
	if got := x.search([]float32{0, 1}, 2); !reflect.DeepEqual(got, []string{"d#x", "c#x"}) {
		t.Errorf("Tiefe: %v", got)
	}
	if d := x.dims(); d != 2 {
		t.Errorf("dims: %d", d)
	}
	// Ohne Markdown unter dem Pfad ist der Index leer: keine Treffer, 0 Dim.
	empty := &vectorIndex{}
	if got := empty.search([]float32{1, 0}, 5); len(got) != 0 || empty.dims() != 0 {
		t.Errorf("leerer Index: %v, %d Dim.", got, empty.dims())
	}
}

// Der Text eines Abschnitts: Titel › Überschriftenpfad, description, Text.
func TestEmbedText(t *testing.T) {
	d := sections.Parse("docs/a.md", "---\ntitle: Alpha\ndescription: About alpha.\n---\n# One\nIntro.\n## Two\nBody two.\n")
	if got, want := embedText(d, d.Sections[1]), "Alpha › One › Two\nAbout alpha.\n\nBody two."; got != want {
		t.Errorf("embedText = %q, erwartet %q", got, want)
	}
	d = sections.Parse("docs/b.md", "Before any heading.\n# H\nx\n")
	if got, want := embedText(d, d.Sections[0]), "H\n\nBefore any heading."; got != want {
		t.Errorf("ohne Überschrift: %q, erwartet %q", got, want)
	}
}

// fakeEmbeddings ist ein Embedding-Dienst mit erfundenen Vektoren: je Text
// [Länge, Zahl der a], und zählt die Texte, die er einbettet.
func fakeEmbeddings(t *testing.T, seen *int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model string   `json:"model"`
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Model != "m" {
			http.Error(w, "bad", http.StatusBadRequest)
			return
		}
		type item struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		}
		var data []item
		// Rückwärts: Die Antwort ordnet nach index, nicht nach Reihenfolge.
		for i := len(req.Input) - 1; i >= 0; i-- {
			in := req.Input[i]
			data = append(data, item{i, []float32{float32(len(in)), float32(strings.Count(in, "a"))}})
		}
		*seen += len(req.Input)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
}

// Einbetten in Stapeln, Präfix, Cache über einen Neustart hinweg.
func TestEmbedderCache(t *testing.T) {
	seen := 0
	srv := fakeEmbeddings(t, &seen)
	defer srv.Close()
	cache := filepath.Join(t.TempDir(), "vec.json")
	cfg := embedConfig{url: srv.URL, model: "m", queryPrefix: "q: ", batch: 2, cache: cache}
	e, err := newEmbedder(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	vecs, err := e.embed(ctx, []string{"aaa", "b", "ab"})
	if err != nil || seen != 3 || e.fresh != 3 {
		t.Fatalf("embed: %v %v, %d gesehen", vecs, err, seen)
	}
	if want := normalize([]float32{3, 3}); !reflect.DeepEqual(vecs[0], want) {
		t.Errorf("Reihenfolge nach index: %v", vecs[0])
	}
	q, err := e.queryVector(ctx, "xa")
	if err != nil || !reflect.DeepEqual(q, normalize([]float32{5, 1})) {
		t.Errorf("Präfix: %v %v", q, err)
	}
	if err := e.save(); err != nil {
		t.Fatal(err)
	}
	e2, err := newEmbedder(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e2.embed(ctx, []string{"b", "aaa", "new"}); err != nil || seen != 5 || e2.cached != 2 || e2.fresh != 1 {
		t.Errorf("Cache: %v, %d gesehen, %d aus dem Cache", err, seen, e2.cached)
	}
	// Ein anderes Modell trifft den Cache nicht.
	cfg.model = "other"
	e3, _ := newEmbedder(cfg)
	if e3.cacheKey("b") == e2.cacheKey("b") {
		t.Error("Cache-Schlüssel ohne Modell")
	}
}

// Die Vektorlisten zu den Formulierungen: nur die erste oder alle, mit dem
// Faktor der ersten wie beim Volltext; zusammengeführt in derselben RRF.
func TestVectorLists(t *testing.T) {
	seen := 0
	srv := fakeEmbeddings(t, &seen)
	defer srv.Close()
	e, err := newEmbedder(embedConfig{url: srv.URL, model: "m"})
	if err != nil {
		t.Fatal(err)
	}
	ev := evaluator{emb: e, vec: &vectorIndex{
		keys: []string{"long#x", "short#x"},
		vecs: [][]float32{normalize([]float32{10, 0}), normalize([]float32{1, 1})},
	}}
	ctx := context.Background()
	p := defaultParams()
	p.WeightVector, p.FirstQuery = 0.5, 3
	lists, err := ev.vectorLists(ctx, []string{"bbbbbbbb", "a"}, p)
	if err != nil || len(lists) != 1 || lists[0].Weight != 1.5 || lists[0].Keys[0] != "long#x" {
		t.Errorf("first: %+v %v", lists, err)
	}
	p.VectorQueries = "all"
	lists, err = ev.vectorLists(ctx, []string{"bbbbbbbb", " ", "a"}, p)
	if err != nil || len(lists) != 2 || lists[0].Weight != 1.5 || lists[1].Weight != 0.5 || lists[1].Keys[0] != "short#x" {
		t.Errorf("all: %+v %v", lists, err)
	}
	lists, _ = ev.vectorLists(ctx, []string{"a"}, p)
	if len(lists) != 1 || lists[0].Weight != 0.5 {
		t.Errorf("eine Formulierung ohne Faktor: %+v", lists)
	}
	p.WeightVector = 0
	if lists, _ := ev.vectorLists(ctx, []string{"a"}, p); lists != nil {
		t.Errorf("Gewicht 0: %+v", lists)
	}
	// In derselben RRF: Eine schwere Vektorliste hebt ihren Abschnitt über
	// den besten der Volltextliste, eine leichte nicht.
	fts := fusion.List{Weight: 1, Keys: []string{"a#x", "short#x"}}
	if got := fusion.RRF(1, fts, fusion.List{Weight: 2, Keys: []string{"short#x"}}); got[0] != "short#x" {
		t.Errorf("schwer: %v", got)
	}
	if got := fusion.RRF(1, fts, fusion.List{Weight: 0.1, Keys: []string{"short#x"}}); got[0] != "a#x" {
		t.Errorf("leicht: %v", got)
	}
}

// Parameter der Vektorliste über -params und die Koordinatensuche; der
// englische Weg zählt englisch im Wortlaut und multi.
func TestParamsAndEnWay(t *testing.T) {
	p := defaultParams()
	q, err := with(p, "weight_vector", json.RawMessage("0.25"))
	if err != nil || q.WeightVector != 0.25 || q.RRFK != p.RRFK {
		t.Errorf("with weight_vector: %+v %v", q, err)
	}
	if q, err := with(p, "weights.body", json.RawMessage("2")); err != nil || q.Weights.Body != 2 {
		t.Errorf("with weights.body: %v", err)
	}
	if _, err := with(p, "vector_queries", json.RawMessage(`"some"`)); err == nil {
		t.Error("vector_queries ungeprüft")
	}
	if err := strictUnmarshal([]byte(`{"rrf_k":2,"vector_only":true}`), &p); err != nil || p.RRFK != 2 || !p.VectorOnly {
		t.Errorf("-params: %+v %v", p, err)
	}
	if strictUnmarshal([]byte(`{"nope":1}`), &p) == nil {
		t.Error("unbekanntes Feld angenommen")
	}
	has := func(x result) bool {
		for _, k := range pairKeys(x) {
			if k == enWay {
				return true
			}
		}
		return false
	}
	if !has(result{Variant: variantQuestion, Lang: "en"}) || !has(result{Variant: variantMulti, Lang: "de"}) ||
		has(result{Variant: variantQuestion, Lang: "de"}) || has(result{Variant: variantAgentEN, Lang: "de"}) {
		t.Error("englischer Weg")
	}
}
