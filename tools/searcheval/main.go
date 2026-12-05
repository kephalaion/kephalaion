//go:build searcheval

// Command searcheval ist das Messprogramm der Suche (docs/indizierung.md,
// „Suche messen“): Es misst die Volltextsuche des Nodes an einem Goldset
// gegen eine Kopie einer Replica, mit demselben Weg wie das Werkzeug search.
// Goldset und Replica liegen nie im Repo; make searcheval kopiert die
// Replica nach /tmp und ruft dieses Programm.
//
// Hinter dem Build-Tag searcheval, damit make check, go vet und der normale
// Bau es nicht sehen:
//
//	go run -tags searcheval ./tools/searcheval -db <kopie> -split dev
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"os"
	"runtime/pprof"
	"slices"
	"sort"
	"strings"

	"github.com/kephalaion/kephalaion/internal/frontmatter"
	"github.com/kephalaion/kephalaion/internal/node/replica"
	"github.com/kephalaion/kephalaion/internal/sections"
	"github.com/kephalaion/kephalaion/internal/sqlitedb"
)

// gold ist ein richtiger Abschnitt eines Falls.
type gold struct {
	Doc    string `json:"doc"`
	Anchor string `json:"anchor"`
	Grade  int    `json:"grade"`
}

// goldCase ist ein Fall des Goldsets, eine Zeile der JSONL-Datei.
type goldCase struct {
	ID         string   `json:"id"`
	Lang       string   `json:"lang"`
	Kind       string   `json:"kind"`
	Question   string   `json:"question"`
	AgentQuery *string  `json:"agent_query"`
	Gold       []gold   `json:"gold"`
	Flags      []string `json:"flags"`
}

func (c goldCase) has(flag string) bool {
	for _, f := range c.Flags {
		if f == flag {
			return true
		}
	}
	return false
}

// result ist das Ergebnis eines Falls in einer Variante; -out schreibt die
// Liste, -baseline liest sie.
type result struct {
	ID         string   `json:"id"`
	Lang       string   `json:"lang"`
	Variant    string   `json:"variant"`
	Split      string   `json:"split"`
	Unanswered bool     `json:"unanswered,omitempty"`
	FirstRank  int      `json:"first_rank"` // 0: kein Gold-Abschnitt unter den Treffern
	Recall5    float64  `json:"recall5"`
	TextOK     bool     `json:"text_ok"` // ein Gold-Abschnitt unter den Treffern mit Text, ungekürzt
	TextBytes  int      `json:"text_bytes"`
	Top        []string `json:"top"`
}

func (r result) key() string { return r.ID + "/" + r.Variant }

// Die Varianten je Fall.
const (
	variantQuestion = "question" // der Wortlaut
	variantAgentEN  = "agent_en" // nur die englische Agentenanfrage, deutsche Fälle mit agent_query
	variantMulti    = "multi"    // Agentenanfrage und Wortlaut zusammen als queries, die englische zuerst
)

// devShare ist der Anteil des Dev-Splits je Sprache.
const devShare = 0.6

// splits ordnet jedem Fall dev oder test zu, fest und reproduzierbar: je
// Sprache nach einem Hash der id sortiert, die ersten 60 % dev. Nur die id
// zählt, kein Inhalt.
func splits(cases []goldCase) map[string]string {
	byLang := map[string][]string{}
	for _, c := range cases {
		byLang[c.Lang] = append(byLang[c.Lang], c.ID)
	}
	out := map[string]string{}
	for _, ids := range byLang {
		h := func(id string) uint32 {
			f := fnv.New32a()
			f.Write([]byte(id))
			return f.Sum32()
		}
		sort.Slice(ids, func(i, j int) bool {
			if hi, hj := h(ids[i]), h(ids[j]); hi != hj {
				return hi < hj
			}
			return ids[i] < ids[j]
		})
		dev := int(math.Round(float64(len(ids)) * devShare))
		for i, id := range ids {
			if i < dev {
				out[id] = "dev"
			} else {
				out[id] = "test"
			}
		}
	}
	return out
}

type config struct {
	collection, prefix string
	limit              int
	split              string
	// textHits und maxTokens wie bei search: wie viele Treffer Text tragen
	// und wie groß er höchstens ist.
	textHits, maxTokens int
}

func main() {
	goldPath := flag.String("gold", "", "Goldset als Datei (JSONL); sonst aus der Replica-Kopie (-gold-collection, -gold-name)")
	goldCollection := flag.String("gold-collection", "kephalaion-dev", "Collection des Goldsets in der Replica-Kopie")
	goldName := flag.String("gold-name", "results/2026-12-01-goldset-omni/goldset.jsonl", "Name des Goldsets in der Collection")
	dbPath := flag.String("db", "", "Kopie der Replica (nie die laufende Datei)")
	collection := flag.String("collection", "omni", "Collection, in der gesucht wird")
	path := flag.String("path", "docs/", "Verzeichnis, unter dem gesucht wird, mit / am Ende")
	split := flag.String("split", "dev", "dev, test oder all")
	paramsPath := flag.String("params", "", "JSON mit freien Parametern (replica.SearchParams); fehlende Felder: Standardwerte")
	baselinePath := flag.String("baseline", "", "Ergebnis je Fall (-out) eines früheren Laufs zum Vergleich")
	out := flag.String("out", "", "Ergebnis je Fall als JSON schreiben")
	sweepPath := flag.String("sweep", "", "Koordinatensuche: JSON-Liste [{\"param\": name, \"values\": [...]}], nur mit -split dev")
	rounds := flag.Int("sweep-rounds", 2, "Runden der Koordinatensuche")
	limit := flag.Int("limit", 10, "Treffer je Anfrage")
	textHits := flag.Int("text-hits", replica.DefaultTextHits, "Treffer mit Text, wie bei search")
	maxTokens := flag.Int("max-tokens", replica.DefaultMaxTokens, "Budget für den Text in Tokens, wie max_tokens bei search")
	cpuProfile := flag.String("cpuprofile", "", "CPU-Profil in diese Datei schreiben")
	keywordsPath := flag.String("keywords", "", "JSON {\"<name>\": [\"…\"]}: Schlagwörter in den Kopf der Dokumente der Kopie schreiben, Index neu bauen")
	flag.Parse()
	if *cpuProfile != "" {
		f, err := os.Create(*cpuProfile)
		if err == nil {
			_ = pprof.StartCPUProfile(f)
			defer pprof.StopCPUProfile()
		}
	}
	if *keywordsPath != "" && *dbPath != "" {
		if err := applyKeywords(context.Background(), *dbPath, *collection, *keywordsPath); err != nil {
			fmt.Fprintln(os.Stderr, "searcheval:", err)
			os.Exit(1)
		}
	}
	if err := run(*goldPath, *goldCollection, *goldName, *dbPath, *paramsPath, *baselinePath, *out, *sweepPath, *rounds,
		config{collection: *collection, prefix: *path, limit: *limit, split: *split, textHits: *textHits,
			maxTokens: *maxTokens}); err != nil {
		fmt.Fprintln(os.Stderr, "searcheval:", err)
		pprof.StopCPUProfile()
		os.Exit(1)
	}
}

func run(goldPath, goldCollection, goldName, dbPath, paramsPath, baselinePath, out, sweepPath string, rounds int,
	cfg config) error {
	switch cfg.split {
	case "dev", "test", "all":
	default:
		return fmt.Errorf("-split %q: erwartet dev, test oder all", cfg.split)
	}
	if sweepPath != "" && cfg.split != "dev" {
		return errors.New("-sweep nur mit -split dev: Parameter werden nur auf dem Dev-Split gesucht")
	}
	if dbPath == "" {
		return errors.New("-db fehlt")
	}
	ctx := context.Background()
	r, err := replica.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer r.Close()
	if err := prepare(ctx, r); err != nil {
		return err
	}
	cases, err := loadGold(ctx, r, goldPath, goldCollection, goldName)
	if err != nil {
		return err
	}
	p := replica.DefaultSearchParams()
	if paramsPath != "" {
		b, err := os.ReadFile(paramsPath)
		if err != nil {
			return err
		}
		if err := strictUnmarshal(b, &p); err != nil {
			return fmt.Errorf("-params: %w", err)
		}
	}
	var base []result
	if baselinePath != "" {
		b, err := os.ReadFile(baselinePath)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(b, &base); err != nil {
			return fmt.Errorf("-baseline: %w", err)
		}
	}
	e := evaluator{r: r, cfg: cfg, cases: cases, split: splits(cases)}
	if sweepPath != "" {
		b, err := os.ReadFile(sweepPath)
		if err != nil {
			return err
		}
		var steps []sweepStep
		if err := json.Unmarshal(b, &steps); err != nil {
			return fmt.Errorf("-sweep: %w", err)
		}
		if p, err = e.sweep(ctx, p, steps, rounds, base); err != nil {
			return err
		}
	}
	res, err := e.evaluate(ctx, p)
	if err != nil {
		return err
	}
	pb, _ := json.Marshal(p)
	fmt.Printf("Parameter: %s\n", pb)
	fmt.Printf("Split: %s, Collection %s, Pfad %s, Top %d, Text bei %d Treffern, höchstens %d Tokens\n\n", cfg.split,
		cfg.collection, cfg.prefix, cfg.limit, cfg.textHits, cfg.maxTokens)
	textSummary(os.Stdout, res)
	report(os.Stdout, res, base)
	if out != "" {
		b, _ := json.MarshalIndent(res, "", " ")
		if err := os.WriteFile(out, b, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// applyKeywords schreibt Schlagwörter (-keywords, je Name eine Liste) als
// Feld keywords in den Kopf der Dokumente einer Collection in der Kopie der
// Replica und verwirft die Fassung des Index, so dass prepare ihn mit der
// Zerlegung des Nodes neu baut. Ein Dokument, das die Schlagwörter schon
// trägt, bleibt; eines mit anderen keywords ist ein Fehler. Danach muss
// sections.Parse genau diese Liste lesen.
func applyKeywords(ctx context.Context, dbPath, collection, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var kw map[string][]string
	if err := json.Unmarshal(b, &kw); err != nil {
		return fmt.Errorf("-keywords: %w", err)
	}
	db, err := sqlitedb.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	names := make([]string, 0, len(kw))
	for n := range kw {
		names = append(names, n)
	}
	sort.Strings(names)
	changed := 0
	for _, name := range names {
		var content *string
		err := db.QueryRowContext(ctx, `SELECT content FROM documents WHERE collection = ? AND name = ? AND deleted = 0`,
			collection, name).Scan(&content)
		if err != nil || content == nil {
			return fmt.Errorf("-keywords: %s in %s: nicht gefunden (%v)", name, collection, err)
		}
		have := sections.Parse(name, *content).Keywords
		if slices.Equal(have, kw[name]) {
			continue
		}
		if have != nil {
			return fmt.Errorf("-keywords: %s trägt schon andere keywords", name)
		}
		next, err := withKeywords(*content, kw[name])
		if err != nil {
			return fmt.Errorf("-keywords: %s: %w", name, err)
		}
		if got := sections.Parse(name, next).Keywords; !slices.Equal(got, kw[name]) {
			return fmt.Errorf("-keywords: %s: gelesen %q statt %q", name, got, kw[name])
		}
		if _, err := db.ExecContext(ctx, `UPDATE documents SET content = ? WHERE collection = ? AND name = ? AND deleted = 0`,
			next, collection, name); err != nil {
			return err
		}
		changed++
	}
	if changed > 0 {
		if _, err := db.ExecContext(ctx, `UPDATE db_info SET value = '' WHERE key = ?`, replica.KeySectionsVersion); err != nil {
			return err
		}
	}
	fmt.Printf("Schlagwörter: %d Dokumente in %s, %d neu geschrieben\n", len(names), collection, changed)
	return nil
}

// withKeywords setzt die Zeile keywords als JSON-Liste (in YAML eine Liste
// in Klammern) an den Anfang des Frontmatters; ohne Frontmatter entsteht
// eines.
func withKeywords(content string, kw []string) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(kw); err != nil {
		return "", err
	}
	line := "keywords: " + buf.String()
	if _, ok, err := frontmatter.Parse([]byte(content)); ok {
		if err != nil {
			return "", fmt.Errorf("Frontmatter: %w", err)
		}
		i := strings.IndexByte(content, '\n')
		return content[:i+1] + line + content[i+1:], nil
	}
	return "---\n" + line + "---\n" + content, nil
}

// prepare bringt den Index der Kopie auf die Fassung dieses Programms, wie
// es der nächste Abgleich des Nodes täte.
func prepare(ctx context.Context, r *replica.Replica) error {
	return r.EnsureIndex(ctx)
}

func strictUnmarshal(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

// loadGold liest das Goldset aus einer Datei oder aus der Replica-Kopie.
func loadGold(ctx context.Context, r *replica.Replica, path, collection, name string) ([]goldCase, error) {
	var src io.Reader
	if path != "" {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		src = f
	} else {
		d, err := r.Document(ctx, collection, name)
		if err != nil {
			return nil, fmt.Errorf("Goldset aus der Replica-Kopie: %w", err)
		}
		if d.Content == nil {
			return nil, fmt.Errorf("Goldset %s in %s ohne Inhalt", name, collection)
		}
		src = strings.NewReader(*d.Content)
	}
	sc := bufio.NewScanner(src)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	var cases []goldCase
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var c goldCase
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			return nil, fmt.Errorf("Goldset: %w", err)
		}
		cases = append(cases, c)
	}
	return cases, sc.Err()
}

type evaluator struct {
	r     *replica.Replica
	cfg   config
	cases []goldCase
	split map[string]string
}

// search geht denselben Weg wie das Werkzeug search, samt Text der besten
// Treffer.
func (e evaluator) search(ctx context.Context, queries []string, p replica.SearchParams) ([]replica.Hit, error) {
	hits, err := e.r.Search(ctx, e.cfg.collection, e.cfg.prefix, queries, e.cfg.limit, p)
	if err != nil {
		return nil, err
	}
	b := replica.TextBudget{Hits: e.cfg.textHits, Bytes: e.cfg.maxTokens * replica.BytesPerToken}
	return hits, e.r.AttachText(ctx, e.cfg.collection, hits, &b)
}

// evaluate misst alle Fälle des gewählten Splits in allen Varianten.
func (e evaluator) evaluate(ctx context.Context, p replica.SearchParams) ([]result, error) {
	var res []result
	for _, c := range e.cases {
		if len(c.Gold) == 0 {
			continue
		}
		sp := e.split[c.ID]
		if e.cfg.split != "all" && sp != e.cfg.split {
			continue
		}
		g := map[string]bool{}
		for _, x := range c.Gold {
			g[x.Doc+"#"+x.Anchor] = true
		}
		one := func(variant string, queries ...string) error {
			hits, err := e.search(ctx, queries, p)
			if err != nil {
				return err
			}
			rs := result{ID: c.ID, Lang: c.Lang, Variant: variant, Split: sp, Unanswered: c.has("unanswered"), Top: []string{}}
			found5 := 0
			for i, h := range hits {
				k := h.Name + "#" + h.Anchor
				rs.Top = append(rs.Top, k)
				rs.TextBytes += len(h.Text)
				if !g[k] {
					continue
				}
				if h.Text != "" && !h.Truncated {
					rs.TextOK = true
				}
				if rs.FirstRank == 0 {
					rs.FirstRank = i + 1
				}
				if i < 5 {
					found5++
				}
			}
			rs.Recall5 = float64(found5) / float64(min(len(g), 5))
			res = append(res, rs)
			return nil
		}
		if err := one(variantQuestion, c.Question); err != nil {
			return nil, err
		}
		if c.Lang == "de" && c.AgentQuery != nil && *c.AgentQuery != "" {
			if err := one(variantAgentEN, *c.AgentQuery); err != nil {
				return nil, err
			}
			// Die englische Formulierung zuerst: Die erste zählt am meisten
			// (first_query), und die Beschreibung von search verlangt die
			// wichtigste zuerst.
			if err := one(variantMulti, *c.AgentQuery, c.Question); err != nil {
				return nil, err
			}
		}
	}
	return res, nil
}

// pair ist ein Paar aus Gruppe und Variante, wie es der Bericht nennt.
type pair struct{ key, label string }

var pairs = []pair{
	{"question/alle", "alle im Wortlaut"},
	{"question/de", "deutsch"},
	{"question/en", "englisch"},
	{"question/ident", "Bezeichner"},
	{"agent_en/de", "deutsch mit englischer Agentenanfrage"},
	{"multi/de", "deutsch, Agentenanfrage und Wortlaut (multi)"},
}

// constrained sind die Paare der Nebenbedingung (ohne alle: die Summe);
// multi nur, wenn der Ausgangswert es enthält.
var constrained = []string{"question/de", "question/en", "question/ident", "agent_en/de", "multi/de"}

type agg struct {
	n                     int
	h1, h3, h5, mrr, rec5 float64
	text                  float64
}

func (a agg) div(x float64) float64 {
	if a.n == 0 {
		return 0
	}
	return x / float64(a.n)
}

func pairKeys(x result) []string {
	keys := []string{x.Variant + "/" + x.Lang}
	if x.Variant == variantQuestion {
		keys = append(keys, "question/alle")
	}
	return keys
}

// aggregate fasst Ergebnisse je Paar zusammen; only wählt Fälle aus.
func aggregate(res []result, only func(result) bool) map[string]*agg {
	out := map[string]*agg{}
	for _, x := range res {
		if only != nil && !only(x) {
			continue
		}
		for _, k := range pairKeys(x) {
			a := out[k]
			if a == nil {
				a = &agg{}
				out[k] = a
			}
			a.n++
			if x.FirstRank == 1 {
				a.h1++
			}
			if x.FirstRank > 0 && x.FirstRank <= 3 {
				a.h3++
			}
			if x.FirstRank > 0 && x.FirstRank <= 5 {
				a.h5++
			}
			if x.FirstRank > 0 {
				a.mrr += 1 / float64(x.FirstRank)
			}
			a.rec5 += x.Recall5
			if x.TextOK {
				a.text++
			}
		}
	}
	return out
}

func f2(x float64) string { return strings.Replace(fmt.Sprintf("%.2f", x), ".", ",", 1) }

func signed(x float64) string {
	s := f2(x)
	if x >= 0.005 {
		s = "+" + s
	}
	return s
}

// report schreibt die Tabellen je Paar, mit und ohne unanswered, und mit
// base den Vergleich samt Gewinn und Verlust je Fall.
func report(w io.Writer, res, base []result) {
	inBase := map[string]result{}
	for _, b := range base {
		inBase[b.key()] = b
	}
	table := func(title string, only func(result) bool) {
		cur := aggregate(res, only)
		var old map[string]*agg
		if base != nil {
			// Ausgangswert auf denselben Fällen.
			keys := map[string]bool{}
			for _, x := range res {
				keys[x.key()] = true
			}
			var sub []result
			for _, b := range base {
				if keys[b.key()] {
					sub = append(sub, b)
				}
			}
			old = aggregate(sub, only)
		}
		fmt.Fprintf(w, "%s\n\n", title)
		if old != nil {
			fmt.Fprintln(w, "| Gruppe | Variante | n | Hit@1 | Hit@3 | Hit@5 | MRR | Recall@5 | Text | Δ Hit@5 | Δ MRR |")
			fmt.Fprintln(w, "|---|---|---|---|---|---|---|---|---|---|---|")
		} else {
			fmt.Fprintln(w, "| Gruppe | Variante | n | Hit@1 | Hit@3 | Hit@5 | MRR | Recall@5 | Text |")
			fmt.Fprintln(w, "|---|---|---|---|---|---|---|---|---|")
		}
		for _, p := range pairs {
			a := cur[p.key]
			if a == nil {
				continue
			}
			variant := strings.SplitN(p.key, "/", 2)[0]
			line := fmt.Sprintf("| %s | %s | %d | %s | %s | %s | %s | %s | %s |", p.label, variant, a.n, f2(a.div(a.h1)),
				f2(a.div(a.h3)), f2(a.div(a.h5)), f2(a.div(a.mrr)), f2(a.div(a.rec5)), f2(a.div(a.text)))
			if old != nil {
				if o := old[p.key]; o != nil {
					line += fmt.Sprintf(" %s | %s |", signed(a.div(a.h5)-o.div(o.h5)), signed(a.div(a.mrr)-o.div(o.mrr)))
				} else {
					line += " – | – |"
				}
			}
			fmt.Fprintln(w, line)
		}
		fmt.Fprintln(w)
	}
	table("Alle Fälle mit Gold", nil)
	table("Ohne unanswered", func(x result) bool { return !x.Unanswered })
	if base == nil {
		return
	}
	var changes []string
	net := map[string]int{}
	for _, x := range res {
		b, ok := inBase[x.key()]
		if !ok || b.FirstRank == x.FirstRank {
			continue
		}
		in5 := func(r int) bool { return r > 0 && r <= 5 }
		mark := ""
		switch {
		case in5(x.FirstRank) && !in5(b.FirstRank):
			mark = " (Gewinn Hit@5)"
			for _, k := range pairKeys(x) {
				net[k]++
			}
		case !in5(x.FirstRank) && in5(b.FirstRank):
			mark = " (Verlust Hit@5)"
			for _, k := range pairKeys(x) {
				net[k]--
			}
		}
		changes = append(changes, fmt.Sprintf("%s %s/%s: %s → %s%s", x.ID, x.Variant, x.Lang, rank(b.FirstRank),
			rank(x.FirstRank), mark))
	}
	sort.Strings(changes)
	fmt.Fprintln(w, "Gewinn und Verlust je Fall (erster Gold-Rang vorher → nachher):")
	fmt.Fprintln(w)
	if len(changes) == 0 {
		fmt.Fprintln(w, "- keine Änderung")
	}
	for _, c := range changes {
		fmt.Fprintln(w, "- "+c)
	}
	fmt.Fprintln(w)
	fmt.Fprint(w, "Netto Hit@5 je Paar:")
	for _, p := range pairs {
		if n, ok := net[p.key]; ok {
			fmt.Fprintf(w, " %s %+d;", p.key, n)
		}
	}
	fmt.Fprintln(w)
}

// textSummary nennt die Kennzahl zum Text: Anteil der Fälle mit einem
// Gold-Abschnitt unter den Treffern mit Text, ungekürzt, und die mittlere
// Größe des Textes je Antwort.
func textSummary(w io.Writer, res []result) {
	ok, bytes := 0, 0
	for _, x := range res {
		if x.TextOK {
			ok++
		}
		bytes += x.TextBytes
	}
	if len(res) == 0 {
		return
	}
	fmt.Fprintf(w, "Text: Gold ungekürzt mit Text in %d von %d Antworten (%s), im Mittel %d Bytes Text je Antwort\n\n", ok,
		len(res), f2(float64(ok)/float64(len(res))), bytes/len(res))
}

func rank(r int) string {
	if r == 0 {
		return "–"
	}
	return fmt.Sprint(r)
}

// sweepStep ist ein Parameter der Koordinatensuche mit seinen Werten.
type sweepStep struct {
	Param  string            `json:"param"`
	Values []json.RawMessage `json:"values"`
}

// objective ist das Ziel der Wahl: der Mittelwert aus Hit@5 und MRR über
// alle Paare (ohne alle im Wortlaut, das die Summe ist).
func objective(res []result) float64 {
	a := aggregate(res, nil)
	sum, n := 0.0, 0
	for _, p := range pairs {
		if p.key == "question/alle" || a[p.key] == nil {
			continue
		}
		x := a[p.key]
		sum += (x.div(x.h5) + x.div(x.mrr)) / 2
		n++
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

// violations nennt die Paare, die unter den Ausgangswert fallen (Hit@5 oder
// MRR, auf denselben Fällen), und multi, wenn es schlechter ist als agent_en.
func violations(res, base []result) []string {
	var out []string
	cur := aggregate(res, nil)
	if base != nil {
		keys := map[string]bool{}
		for _, x := range res {
			keys[x.key()] = true
		}
		var sub []result
		for _, b := range base {
			if keys[b.key()] {
				sub = append(sub, b)
			}
		}
		old := aggregate(sub, nil)
		for _, k := range constrained {
			c, o := cur[k], old[k]
			if c == nil || o == nil {
				continue
			}
			if c.div(c.h5) < o.div(o.h5)-1e-9 || c.div(c.mrr) < o.div(o.mrr)-1e-9 {
				out = append(out, k)
			}
		}
	}
	if m, a := cur["multi/de"], cur["agent_en/de"]; m != nil && a != nil {
		if m.div(m.h5) < a.div(a.h5)-1e-9 || m.div(m.mrr) < a.div(a.mrr)-1e-9 {
			out = append(out, "multi/de<agent_en/de")
		}
	}
	return out
}

// with setzt einen Parameter über seinen JSON-Namen; ein Punkt geht eine
// Ebene tiefer (weights.body).
func with(p replica.SearchParams, name string, value json.RawMessage) (replica.SearchParams, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return p, err
	}
	m := map[string]json.RawMessage{}
	if err := json.Unmarshal(b, &m); err != nil {
		return p, err
	}
	outer, inner, nested := strings.Cut(name, ".")
	if _, ok := m[outer]; !ok {
		return p, fmt.Errorf("Parameter %q gibt es nicht", name)
	}
	if nested {
		sub := map[string]json.RawMessage{}
		if err := json.Unmarshal(m[outer], &sub); err != nil {
			return p, fmt.Errorf("Parameter %q: %w", name, err)
		}
		if _, ok := sub[inner]; !ok {
			return p, fmt.Errorf("Parameter %q gibt es nicht", name)
		}
		sub[inner] = value
		value, _ = json.Marshal(sub)
	}
	m[outer] = value
	b, _ = json.Marshal(m)
	var q replica.SearchParams
	if err := strictUnmarshal(b, &q); err != nil {
		return p, err
	}
	return q, nil
}

// sweep sucht die Parameter Koordinate für Koordinate auf dem Dev-Split:
// je Parameter der Wert mit dem besten Ziel, ohne dass ein Paar unter den
// Ausgangswert fällt; bei Gleichstand bleibt der bisherige Wert.
func (e evaluator) sweep(ctx context.Context, p replica.SearchParams, steps []sweepStep, rounds int,
	base []result) (replica.SearchParams, error) {
	res, err := e.evaluate(ctx, p)
	if err != nil {
		return p, err
	}
	best := objective(res)
	fmt.Printf("Koordinatensuche (dev), Start: Ziel %.4f, Verletzungen %v\n", best, violations(res, base))
	for round := 1; round <= rounds; round++ {
		changed := false
		for _, st := range steps {
			for _, v := range st.Values {
				q, err := with(p, st.Param, v)
				if err != nil {
					return p, err
				}
				res, err := e.evaluate(ctx, q)
				if err != nil {
					return p, err
				}
				obj, viol := objective(res), violations(res, base)
				fmt.Printf("  Runde %d %s=%s: Ziel %.4f, Verletzungen %v\n", round, st.Param, v, obj, viol)
				if len(viol) == 0 && obj > best+1e-9 {
					best, p, changed = obj, q, true
				}
			}
		}
		if !changed {
			break
		}
	}
	fmt.Printf("Koordinatensuche: Ziel %.4f\n\n", best)
	return p, nil
}
