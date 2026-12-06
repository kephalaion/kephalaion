//go:build searcheval

package main

// Die Vektorliste des Messprogramms (Task 048, docs/indizierung.md, „Suche
// messen“): Die Abschnitte der Collection und die Formulierungen der Fälle
// bettet ein Embedding-Dienst hinter der OpenAI-kompatiblen Schnittstelle
// /v1/embeddings ein; gesucht wird per Kosinus über alle Abschnitte (Brute
// Force, wie später auf dem Hub), die Liste geht über replica.Search in
// dieselbe RRF wie der Volltext. Vektoren liegen nur im Cache unter /tmp,
// nie im Repo.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/kephalaion/kephalaion/internal/contract"
	"github.com/kephalaion/kephalaion/internal/frontmatter"
	"github.com/kephalaion/kephalaion/internal/node/replica"
	"github.com/kephalaion/kephalaion/internal/sections"
)

// embedConfig ist der Embedding-Dienst und wie die Texte vorbereitet werden.
type embedConfig struct {
	url, model string
	// queryPrefix und docPrefix stehen vor Formulierung bzw. Abschnitt, wie
	// die Modellkarte es verlangt.
	queryPrefix, docPrefix string
	// dims kürzt die Vektoren (Matryoshka) und normiert neu; 0 lässt sie.
	dims int
	// batch ist, wie viele Texte eine Anfrage an den Dienst trägt.
	batch int
	cache string
}

// embedder spricht /v1/embeddings und hält einen Cache je Eingabetext.
type embedder struct {
	cfg    embedConfig
	client *http.Client
	cache  map[string][]float32
	dirty  bool
	// fresh und cached zählen, was eingebettet bzw. aus dem Cache kam.
	fresh, cached int
}

func newEmbedder(cfg embedConfig) (*embedder, error) {
	if cfg.batch <= 0 {
		cfg.batch = 16
	}
	e := &embedder{cfg: cfg, client: &http.Client{Timeout: 10 * time.Minute}, cache: map[string][]float32{}}
	if cfg.cache == "" {
		return e, nil
	}
	b, err := os.ReadFile(cfg.cache)
	if errors.Is(err, os.ErrNotExist) {
		return e, nil
	}
	if err != nil {
		return nil, err
	}
	var file map[string]string
	if err := json.Unmarshal(b, &file); err != nil {
		return nil, fmt.Errorf("-vectors-cache: %w", err)
	}
	for k, v := range file {
		raw, err := base64.StdEncoding.DecodeString(v)
		if err != nil || len(raw)%4 != 0 {
			return nil, fmt.Errorf("-vectors-cache: Eintrag %s unlesbar", k)
		}
		vec := make([]float32, len(raw)/4)
		for i := range vec {
			vec[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
		}
		e.cache[k] = vec
	}
	return e, nil
}

// save schreibt den Cache, wenn etwas dazukam; nur für den eigenen User.
func (e *embedder) save() error {
	if e.cfg.cache == "" || !e.dirty {
		return nil
	}
	file := make(map[string]string, len(e.cache))
	for k, vec := range e.cache {
		raw := make([]byte, 4*len(vec))
		for i, x := range vec {
			binary.LittleEndian.PutUint32(raw[4*i:], math.Float32bits(x))
		}
		file[k] = base64.StdEncoding.EncodeToString(raw)
	}
	b, err := json.Marshal(file)
	if err != nil {
		return err
	}
	return os.WriteFile(e.cfg.cache, b, 0o600)
}

// cacheKey ist der Schlüssel eines Eingabetextes: Modell, Fassung der
// Zerlegung und der Text samt Präfix.
func (e *embedder) cacheKey(input string) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d\x00%s", e.cfg.model, sections.Version, input)))
	return hex.EncodeToString(h[:])
}

// embed liefert die Vektoren der Texte, gekürzt und normiert; was der Cache
// kennt, wird nicht neu eingebettet.
func (e *embedder) embed(ctx context.Context, inputs []string) ([][]float32, error) {
	out := make([][]float32, len(inputs))
	var todo []int
	for i, in := range inputs {
		if v, ok := e.cache[e.cacheKey(in)]; ok {
			out[i] = v
			e.cached++
			continue
		}
		todo = append(todo, i)
	}
	for start := 0; start < len(todo); start += e.cfg.batch {
		part := todo[start:min(start+e.cfg.batch, len(todo))]
		batch := make([]string, len(part))
		for j, i := range part {
			batch[j] = inputs[i]
		}
		vecs, err := e.request(ctx, batch)
		if err != nil {
			return nil, err
		}
		for j, i := range part {
			out[i] = vecs[j]
			e.cache[e.cacheKey(inputs[i])] = vecs[j]
			e.fresh++
			e.dirty = true
		}
	}
	for i := range out {
		out[i] = e.shape(out[i])
	}
	return out, nil
}

// request schickt eine Anfrage an den Dienst, ohne Cache.
func (e *embedder) request(ctx context.Context, inputs []string) ([][]float32, error) {
	body, _ := json.Marshal(map[string]any{"model": e.cfg.model, "input": inputs})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.cfg.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Embedding-Dienst: %w", err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Embedding-Dienst: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Embedding-Dienst: %s: %.200s", resp.Status, b)
	}
	var r struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("Embedding-Dienst: %w", err)
	}
	if len(r.Data) != len(inputs) {
		return nil, fmt.Errorf("Embedding-Dienst: %d Vektoren für %d Texte", len(r.Data), len(inputs))
	}
	out := make([][]float32, len(inputs))
	for _, d := range r.Data {
		if d.Index < 0 || d.Index >= len(out) || len(d.Embedding) == 0 {
			return nil, errors.New("Embedding-Dienst: Antwort ohne passenden Index")
		}
		out[d.Index] = d.Embedding
	}
	return out, nil
}

// shape kürzt einen Vektor auf dims und normiert ihn.
func (e *embedder) shape(v []float32) []float32 {
	if e.cfg.dims > 0 && e.cfg.dims < len(v) {
		v = v[:e.cfg.dims]
	}
	return normalize(v)
}

// normalize liefert v mit Länge 1 als neue Scheibe; der Nullvektor bleibt.
func normalize(v []float32) []float32 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	out := make([]float32, len(v))
	if sum == 0 {
		return out
	}
	n := float32(1 / math.Sqrt(sum))
	for i, x := range v {
		out[i] = x * n
	}
	return out
}

// dot ist das Skalarprodukt, bei normierten Vektoren der Kosinus.
func dot(a, b []float32) float32 {
	var s float32
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

// vectorIndex sind die Abschnitte einer Collection mit ihren Vektoren.
type vectorIndex struct {
	keys []string
	vecs [][]float32
}

// dims ist die Dimension der Vektoren, 0 bei einem leeren Index (kein
// Markdown unter dem Pfad).
func (x *vectorIndex) dims() int {
	if len(x.vecs) == 0 {
		return 0
	}
	return len(x.vecs[0])
}

// search liefert die depth besten Schlüssel nach Kosinus, bei Gleichstand
// nach Schlüssel.
func (x *vectorIndex) search(q []float32, depth int) []string {
	type scored struct {
		key   string
		score float32
	}
	all := make([]scored, len(x.keys))
	for i, v := range x.vecs {
		all[i] = scored{x.keys[i], dot(q, v)}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].score != all[j].score {
			return all[i].score > all[j].score
		}
		return all[i].key < all[j].key
	})
	out := make([]string, 0, min(depth, len(all)))
	for _, s := range all[:min(depth, len(all))] {
		out = append(out, s.key)
	}
	return out
}

// section ist ein Abschnitt mit dem Text, den sein Vektor trägt.
type section struct {
	key, text string
}

// embedText ist der Text eines Abschnitts für den Vektor (Recherche,
// „Anreicherung“): Titel › Überschriftenpfad, description, Abschnittstext.
func embedText(d sections.Doc, s sections.Section) string {
	var b strings.Builder
	b.WriteString(strings.Join(append([]string{d.Title}, s.Headings...), " › "))
	b.WriteString("\n")
	if d.Description != "" {
		b.WriteString(d.Description)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(strings.TrimSpace(s.Body))
	return b.String()
}

// corpus sind die Abschnitte unter prefix, wie der Index sie hat: lebende
// Markdown-Dokumente unter docs/ ohne die erzeugten und die Mahnungen,
// zerlegt wie der Index (sections.Parse).
func corpus(ctx context.Context, r *replica.Replica, collection, prefix string) ([]section, error) {
	docs, err := r.Documents(ctx, collection, strings.TrimSuffix(prefix, "/"))
	if err != nil {
		return nil, err
	}
	var out []section
	for _, d := range docs {
		if d.Content == nil || !contract.InDocs(d.Name) || !frontmatter.IsMarkdown(d.Name) ||
			contract.IsSystemDoc(d.Name, d.UpdatedBy) {
			continue
		}
		pd := sections.Parse(d.Name, *d.Content)
		for _, s := range pd.Sections {
			out = append(out, section{key: d.Name + "#" + s.Anchor, text: embedText(pd, s)})
		}
	}
	return out, nil
}

// buildIndex bettet die Abschnitte ein.
func buildIndex(ctx context.Context, e *embedder, secs []section) (*vectorIndex, error) {
	inputs := make([]string, len(secs))
	keys := make([]string, len(secs))
	for i, s := range secs {
		inputs[i] = e.cfg.docPrefix + s.text
		keys[i] = s.key
	}
	vecs, err := e.embed(ctx, inputs)
	if err != nil {
		return nil, err
	}
	return &vectorIndex{keys: keys, vecs: vecs}, nil
}

// queryVector ist der Vektor einer Formulierung, mit Präfix.
func (e *embedder) queryVector(ctx context.Context, q string) ([]float32, error) {
	v, err := e.embed(ctx, []string{e.cfg.queryPrefix + q})
	if err != nil {
		return nil, err
	}
	return v[0], nil
}

// timing misst je Formulierung die Zeit, sie einzeln und warm einzubetten,
// und die Kosinussuche über alle Abschnitte; p50 und p95.
func timing(ctx context.Context, w io.Writer, e *embedder, x *vectorIndex, queries []string) error {
	if len(queries) == 0 {
		return nil
	}
	for i := 0; i < 3; i++ {
		if _, err := e.request(ctx, []string{e.cfg.queryPrefix + queries[0]}); err != nil {
			return err
		}
	}
	var embedT, searchT []time.Duration
	for _, q := range queries {
		start := time.Now()
		v, err := e.request(ctx, []string{e.cfg.queryPrefix + q})
		if err != nil {
			return err
		}
		embedT = append(embedT, time.Since(start))
		qv := e.shape(v[0])
		start = time.Now()
		const reps = 20
		for range reps {
			x.search(qv, 50)
		}
		searchT = append(searchT, time.Since(start)/reps)
	}
	p := func(d []time.Duration, q float64) time.Duration {
		s := append([]time.Duration(nil), d...)
		sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
		return s[int(math.Ceil(q*float64(len(s))))-1]
	}
	fmt.Fprintf(w, "Zeiten (%d Formulierungen einzeln, warm): Einbetten p50 %s p95 %s; Kosinussuche über %d Abschnitte × %d Dim. p50 %s p95 %s\n\n",
		len(queries), p(embedT, 0.5).Round(100*time.Microsecond), p(embedT, 0.95).Round(100*time.Microsecond),
		len(x.keys), x.dims(), p(searchT, 0.5).Round(time.Microsecond), p(searchT, 0.95).Round(time.Microsecond))
	return nil
}
