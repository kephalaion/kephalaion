//go:build searcheval

// Command searcheval ist das Messprogramm der Suche (docs/indizierung.md,
// „Suche messen“): Es misst die Volltextsuche des Nodes an einem Goldset
// gegen eine Kopie einer Replica, mit demselben Weg wie das Werkzeug search;
// mit -embed-url kommt eine Vektorliste aus einem Embedding-Dienst dazu, in
// derselben Fusion (vectors.go). Goldset, Replica und Vektoren liegen nie im
// Repo; make searcheval kopiert die Replica nach /tmp und ruft dieses
// Programm.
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
	"sort"
	"strings"

	"github.com/kephalaion/kephalaion/internal/fusion"
	"github.com/kephalaion/kephalaion/internal/ident"
	"github.com/kephalaion/kephalaion/internal/node/mcpnode"
	"github.com/kephalaion/kephalaion/internal/node/replica"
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
	ID         string `json:"id"`
	Lang       string `json:"lang"`
	Variant    string `json:"variant"`
	Split      string `json:"split"`
	Unanswered bool   `json:"unanswered,omitempty"`
	FirstRank  int    `json:"first_rank"` // 0: kein Gold-Abschnitt unter den Treffern
	// FirstRankN ist FirstRank in der Zählung mit Nachbarn (Task 053): Ein
	// Treffer zählt auch, wenn einer seiner weiteren Abschnitte (also) Gold
	// ist. Ohne also gleich FirstRank.
	FirstRankN int     `json:"first_rank_n"`
	Recall5    float64 `json:"recall5"`
	TextOK     bool    `json:"text_ok"` // ein Gold-Abschnitt unter den Treffern mit Text, ungekürzt
	TextBytes  int     `json:"text_bytes"`
	// AnswerBytes ist die Länge der Antwort von search als JSON, gebaut mit
	// dem Code des Werkzeugs (answerBytes).
	AnswerBytes int      `json:"answer_bytes"`
	Top         []string `json:"top"`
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
	// embed ist der Embedding-Dienst; ohne url keine Vektorliste.
	embed embedConfig
	// embedTiming misst die Zeiten der Vektorliste.
	embedTiming bool
}

// params sind die freien Parameter einer Messung (-params): die der Suche
// (replica.SearchParams) und die der Vektorliste, die nur das Messprogramm
// kennt.
type params struct {
	replica.SearchParams
	// WeightVector ist das Gewicht der Vektorliste in der Fusion, mit dem
	// Faktor ihrer Formulierung (first_query) wie beim Volltext.
	WeightVector float64 `json:"weight_vector"`
	// VectorDepth ist, wie viele Abschnitte die Vektorliste trägt.
	VectorDepth int `json:"vector_depth"`
	// VectorQueries: first nur die erste Formulierung, all je Formulierung
	// eine Liste.
	VectorQueries string `json:"vector_queries"`
	// VectorOnly: nur die Vektorliste, ohne Volltext (zum Vergleich).
	VectorOnly bool `json:"vector_only"`
}

func defaultParams() params {
	return params{SearchParams: replica.DefaultSearchParams(), WeightVector: 1, VectorDepth: 50, VectorQueries: "first"}
}

func (p params) check() error {
	if p.VectorQueries != "first" && p.VectorQueries != "all" {
		return fmt.Errorf("vector_queries %q: erwartet first oder all", p.VectorQueries)
	}
	return nil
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
	var ec embedConfig
	flag.StringVar(&ec.url, "embed-url", "", "Embedding-Dienst, OpenAI-kompatibel (…/v1/embeddings); ohne: keine Vektorliste")
	flag.StringVar(&ec.model, "embed-model", "", "Modell für den Embedding-Dienst, auch Schlüssel im Cache")
	flag.StringVar(&ec.queryPrefix, "query-prefix", "", "Präfix vor jeder Formulierung, wie die Modellkarte es verlangt")
	flag.StringVar(&ec.docPrefix, "doc-prefix", "", "Präfix vor jedem Abschnitt, wie die Modellkarte es verlangt")
	flag.IntVar(&ec.dims, "embed-dims", 0, "Vektoren auf so viele Dimensionen kürzen (Matryoshka); 0: ganz")
	flag.IntVar(&ec.batch, "embed-batch", 16, "Texte je Anfrage an den Embedding-Dienst")
	flag.StringVar(&ec.cache, "vectors-cache", "", "Datei für die Vektoren je Modell und Fassung der Zerlegung (nur unter /tmp)")
	embedTiming := flag.Bool("embed-timing", false, "Zeiten messen: Formulierung einzeln einbetten, Kosinussuche")
	var cc codeConfig
	flag.StringVar(&cc.chunks, "code-chunks", "", "Messung über Code: Code-Stücke (JSONL aus codechunks.py chunk)")
	flag.StringVar(&cc.gold, "code-gold", "", "Goldset über Code (JSONL)")
	flag.StringVar(&cc.codeDB, "code-db", "", "Replica für den Volltext über die Stücke (Weg B), wird neu angelegt (nur unter /tmp)")
	flag.StringVar(&cc.repo, "code-repo", "", "Git-Repo des Codes, für die Abbildung der Verweise der Code-Doku")
	flag.StringVar(&cc.rev, "code-rev", "", "gemessener Stand des Codes (Commit der Stücke)")
	flag.StringVar(&cc.chunker, "chunker", "tools/searcheval/codechunks.py", "Pfad zu codechunks.py")
	flag.StringVar(&cc.params, "code-params", "", "JSON mit den freien Parametern der Messung über Code")
	flag.StringVar(&cc.docVariant, "code-doc-variant", "",
		"Dokumente, die in einer Kopie der Replica (<verzeichnis>.db) die Code-Doku ersetzen (nur unter /tmp)")
	flag.StringVar(&cc.pool, "code-pool", "", "Kandidaten je Fall aus den Top-Listen aller Wege als JSONL schreiben")
	var ac agentConfig
	agentMCP := flag.Bool("agent-mcp", false, "Server für den Versuch mit dem Agenten (MCP über stdio): search/read als Hülle, code_search")
	flag.BoolVar(&ac.warm, "agent-warm", false, "nur die Stücke für code_search einbetten (Cache) und enden")
	agentChunks := flag.String("agent-chunks", "", "code_search: Code-Stücke als JSONL, mehrere Dateien mit Komma")
	flag.StringVar(&ac.kephURL, "agent-keph-url", "", "Hülle: MCP-Endpunkt des Nodes; ohne: kein search/read")
	flag.StringVar(&ac.kephHeaders, "agent-keph-headers", "", "Hülle: Befehl, der die Header als JSON ausgibt (wie headersHelper)")
	flag.StringVar(&ac.kephCollection, "agent-keph-collection", "", "Hülle: die einzige zugelassene Collection (<hub>:<collection>)")
	flag.BoolVar(&ac.kephNoAlso, "agent-keph-no-also", false,
		"Hülle: also abschalten (Beschreibung und Ausgabeschema von search, Antwort, Anleitung)")
	flag.Parse()
	if *agentMCP || ac.warm {
		if *agentChunks != "" {
			ac.chunks = strings.Split(*agentChunks, ",")
		}
		ac.embed = ec
		if err := runAgent(ac); err != nil {
			fmt.Fprintln(os.Stderr, "searcheval:", err)
			os.Exit(1)
		}
		return
	}
	if cc.chunks != "" {
		cc.db, cc.collection, cc.prefix, cc.split, cc.limit, cc.out = *dbPath, *collection, *path, *split, *limit, *out
		cc.embed, cc.embedTiming = ec, *embedTiming
		if err := runCode(cc); err != nil {
			fmt.Fprintln(os.Stderr, "searcheval:", err)
			os.Exit(1)
		}
		return
	}
	if *cpuProfile != "" {
		f, err := os.Create(*cpuProfile)
		if err == nil {
			_ = pprof.StartCPUProfile(f)
			defer pprof.StopCPUProfile()
		}
	}
	if err := run(*goldPath, *goldCollection, *goldName, *dbPath, *paramsPath, *baselinePath, *out, *sweepPath, *rounds,
		config{collection: *collection, prefix: *path, limit: *limit, split: *split, textHits: *textHits,
			maxTokens: *maxTokens, embed: ec, embedTiming: *embedTiming}); err != nil {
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
	p := defaultParams()
	if paramsPath != "" {
		b, err := os.ReadFile(paramsPath)
		if err != nil {
			return err
		}
		if err := strictUnmarshal(b, &p); err != nil {
			return fmt.Errorf("-params: %w", err)
		}
	}
	if err := p.check(); err != nil {
		return fmt.Errorf("-params: %w", err)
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
	if cfg.embed.url != "" {
		if cfg.embed.model == "" {
			return errors.New("-embed-model fehlt")
		}
		if e.emb, err = newEmbedder(cfg.embed); err != nil {
			return err
		}
		secs, err := corpus(ctx, r, cfg.collection, cfg.prefix)
		if err != nil {
			return err
		}
		if e.vec, err = buildIndex(ctx, e.emb, secs); err != nil {
			return err
		}
		fmt.Printf("Vektoren: Modell %s, %d Abschnitte, %d Dim.; %d neu eingebettet, %d aus dem Cache\n", cfg.embed.model,
			len(e.vec.keys), e.vec.dims(), e.emb.fresh, e.emb.cached)
		if cfg.embedTiming {
			if err := timing(ctx, os.Stdout, e.emb, e.vec, formulations(cases)); err != nil {
				return err
			}
		}
		defer func() {
			if err := e.emb.save(); err != nil {
				fmt.Fprintln(os.Stderr, "searcheval: Cache:", err)
			}
		}()
	}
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
	if e.vec == nil {
		fmt.Println("Ohne Vektorliste (kein -embed-url).")
	}
	fmt.Printf("Split: %s, Collection %s, Pfad %s, Top %d, Text bei %d Treffern, höchstens %d Tokens\n\n", cfg.split,
		cfg.collection, cfg.prefix, cfg.limit, cfg.textHits, cfg.maxTokens)
	textSummary(os.Stdout, res)
	answerSummary(os.Stdout, res, base)
	report(os.Stdout, res, base)
	if p.Also > 0 {
		fmt.Println("\nZählung mit Nachbarn (also): Hit@1/3/5 und MRR zählen einen Treffer auch, wenn einer seiner weiteren " +
			"Abschnitte Gold ist; Recall@5 und Text wie oben.")
		fmt.Println()
		report(os.Stdout, withNeighbors(res), withNeighbors(base))
	}
	if out != "" {
		b, _ := json.MarshalIndent(res, "", " ")
		if err := os.WriteFile(out, b, 0o600); err != nil {
			return err
		}
	}
	return nil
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
	// emb und vec: Embedding-Dienst und Vektoren der Abschnitte, nil ohne
	// -embed-url.
	emb *embedder
	vec *vectorIndex
}

// formulations sind alle Formulierungen des Goldsets, je einmal: Wortlaut und
// Agentenanfrage.
func formulations(cases []goldCase) []string {
	seen := map[string]bool{}
	var out []string
	for _, c := range cases {
		for _, q := range []*string{&c.Question, c.AgentQuery} {
			if q != nil && strings.TrimSpace(*q) != "" && !seen[*q] {
				seen[*q] = true
				out = append(out, *q)
			}
		}
	}
	return out
}

// vectorLists sind die Vektorlisten zu den Formulierungen: nur die erste
// oder je Formulierung eine, jede mit WeightVector und dem Faktor ihrer
// Formulierung wie beim Volltext (die erste mit FirstQuery, wenn es mehrere
// gibt).
func (e evaluator) vectorLists(ctx context.Context, queries []string, p params) ([]fusion.List, error) {
	if e.vec == nil || p.WeightVector <= 0 {
		return nil, nil
	}
	var qs []string
	for _, q := range queries {
		if strings.TrimSpace(q) != "" {
			qs = append(qs, q)
		}
	}
	n := len(qs)
	if p.VectorQueries == "first" && n > 1 {
		qs = qs[:1]
	}
	var out []fusion.List
	for i, q := range qs {
		f := 1.0
		if i == 0 && n > 1 {
			f = p.FirstQuery
		}
		v, err := e.emb.queryVector(ctx, q)
		if err != nil {
			return nil, err
		}
		out = append(out, fusion.List{Weight: p.WeightVector * f, Keys: e.vec.search(v, p.VectorDepth)})
	}
	return out, nil
}

// search geht denselben Weg wie das Werkzeug search, samt Text der besten
// Treffer; die Vektorlisten gehen über den Einstieg von replica.Search in
// dieselbe Fusion.
func (e evaluator) search(ctx context.Context, queries []string, p params) ([]replica.Hit, error) {
	extra, err := e.vectorLists(ctx, queries, p)
	if err != nil {
		return nil, err
	}
	sp := p.SearchParams
	if p.VectorOnly {
		sp.WeightAll, sp.WeightAny, sp.WeightIdent = 0, 0, 0
	}
	hits, err := e.r.Search(ctx, e.cfg.collection, e.cfg.prefix, queries, e.cfg.limit, sp, extra...)
	if err != nil {
		return nil, err
	}
	b := replica.TextBudget{Hits: e.cfg.textHits, Bytes: e.cfg.maxTokens * replica.BytesPerToken}
	return hits, e.r.AttachText(ctx, e.cfg.collection, hits, &b)
}

// evaluate misst alle Fälle des gewählten Splits in allen Varianten.
func (e evaluator) evaluate(ctx context.Context, p params) ([]result, error) {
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
			if rs.AnswerBytes, err = answerBytes(e.cfg.collection, hits); err != nil {
				return err
			}
			for i, h := range hits {
				k := h.Name + "#" + h.Anchor
				rs.Top = append(rs.Top, k)
				rs.TextBytes += len(h.Text)
				if rs.FirstRankN == 0 && (g[k] || alsoGold(h, g)) {
					rs.FirstRankN = i + 1
				}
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

// alsoGold sagt, ob einer der weiteren Abschnitte eines Treffers Gold ist.
func alsoGold(h replica.Hit, g map[string]bool) bool {
	for _, a := range h.Also {
		if g[h.Name+"#"+a.Anchor] {
			return true
		}
	}
	return false
}

// answerHub steht in der Adresse der gemessenen Antwort für den Hub: Die
// Kopie einer Replica kennt seinen Namen nicht. In jeder Antwort gleich lang.
const answerHub = "hub"

// answerBytes ist die Länge der Antwort, die das Werkzeug search für diese
// Treffer einer Collection gäbe, als JSON: gebaut mit dem Code des Werkzeugs
// (mcpnode.SearchResultOf, mcpnode.SearchOutputOf), nicht nachgebaut. Ohne
// Treffer die Antwort mit dem Hinweis.
func answerBytes(collection string, hits []replica.Hit) (int, error) {
	out := mcpnode.SearchOutputOf()
	if len(hits) > 0 {
		out = mcpnode.SearchOutputOf(mcpnode.SearchResultOf(ident.Address(answerHub, collection), hits))
	}
	b, err := json.Marshal(out)
	return len(b), err
}

// withNeighbors sind die Ergebnisse in der Zählung mit Nachbarn: der erste
// Rang ist FirstRankN. Ein Ergebnis aus einem Lauf vor Task 053 kennt das Feld
// nicht und bleibt, wie es ist.
func withNeighbors(res []result) []result {
	if res == nil {
		return nil
	}
	out := make([]result, len(res))
	for i, x := range res {
		if x.FirstRankN > 0 {
			x.FirstRank = x.FirstRankN
		}
		out[i] = x
	}
	return out
}

// answerVariants sind die Varianten, über die die Länge der Antwort
// summiert wird.
var answerVariants = map[string]bool{variantQuestion: true, variantMulti: true}

// answerSummary nennt die Länge der Antworten: die Summe der Bytes über
// question und multi, und mit base (ein Lauf mit denselben Fällen, etwa ohne
// also) das Verhältnis zu dessen Summe.
func answerSummary(w io.Writer, res, base []result) {
	sum := func(rs []result, only map[string]bool) (bytes, n int) {
		for _, x := range rs {
			if answerVariants[x.Variant] && (only == nil || only[x.key()]) {
				bytes += x.AnswerBytes
				n++
			}
		}
		return bytes, n
	}
	cur, n := sum(res, nil)
	if n == 0 {
		return
	}
	fmt.Fprintf(w, "Antwort: %d Bytes JSON über %d Antworten (question und multi), im Mittel %d", cur, n, cur/n)
	keys := map[string]bool{}
	for _, x := range res {
		keys[x.key()] = true
	}
	if old, m := sum(base, keys); m == n && old > 0 {
		fmt.Fprintf(w, "; Ausgangswert %d Bytes, Verhältnis %.4f", old, float64(cur)/float64(old))
	}
	fmt.Fprint(w, "\n\n")
}

// pair ist ein Paar aus Gruppe und Variante, wie es der Bericht nennt.
type pair struct{ key, label, variant string }

// enWay ist die Gruppe „englischer Weg“ (Task 048): englisch im Wortlaut und
// deutsch mit Agentenanfrage und Wortlaut, die englische zuerst — der Weg,
// den Agenten gehen.
const enWay = "enweg"

var pairs = []pair{
	{"question/alle", "alle im Wortlaut", "question"},
	{enWay, "englischer Weg (englisch + multi)", "question+multi"},
	{"question/de", "deutsch", "question"},
	{"question/en", "englisch", "question"},
	{"question/ident", "Bezeichner", "question"},
	{"agent_en/de", "deutsch mit englischer Agentenanfrage", "agent_en"},
	{"multi/de", "deutsch, Agentenanfrage und Wortlaut (multi)", "multi"},
}

// constrained sind die Paare der Nebenbedingung (ohne alle: die Summe);
// multi nur, wenn der Ausgangswert es enthält.
var constrained = []string{enWay, "question/de", "question/en", "question/ident", "agent_en/de", "multi/de"}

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
	if (x.Variant == variantQuestion && x.Lang == "en") || x.Variant == variantMulti {
		keys = append(keys, enWay)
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
			line := fmt.Sprintf("| %s | %s | %d | %s | %s | %s | %s | %s | %s |", p.label, p.variant, a.n, f2(a.div(a.h1)),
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
// alle Paare (ohne alle im Wortlaut, das die Summe ist); der englische Weg
// zählt als eigenes Paar mit.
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
func with(p params, name string, value json.RawMessage) (params, error) {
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
	var q params
	if err := strictUnmarshal(b, &q); err != nil {
		return p, err
	}
	if err := q.check(); err != nil {
		return p, err
	}
	return q, nil
}

// sweep sucht die Parameter Koordinate für Koordinate auf dem Dev-Split:
// je Parameter der Wert mit dem besten Ziel, ohne dass ein Paar unter den
// Ausgangswert fällt; bei Gleichstand bleibt der bisherige Wert.
func (e evaluator) sweep(ctx context.Context, p params, steps []sweepStep, rounds int,
	base []result) (params, error) {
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
