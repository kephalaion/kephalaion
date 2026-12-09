//go:build searcheval

package main

// Werkzeuge für den Versuch mit dem Agenten (Task 054, docs/indizierung.md,
// „Suche messen“): ein MCP-Server über stdio, den ein Agent (etwa claude -p
// mit --mcp-config) startet. Er bietet je nach Flags zwei Gruppen:
//
//   - search und read eines Kephalaion-Nodes als dünne Hülle, die nur eine
//     Collection zulässt und read auf docs/ beschränkt; so kann ein Agent
//     im Versuch keine andere Collection ansprechen (etwa die mit dem
//     Goldset). Die Header holt die Hülle selbst über den Befehl, den auch
//     headersHelper in der Konfiguration des Assistenten nennt; sie gibt
//     sie nie aus. Sie gibt die Anleitung des Nodes weiter, gekürzt auf den
//     Teil zu search und read (Task 055), und kann den weiteren Abschnitt
//     im Treffer (also) ganz abschalten: in der Beschreibung von search, im
//     Ausgabeschema, in der Antwort und in der Anleitung.
//   - code_search: Vektorsuche über Code-Stücke (codechunks.py, dazu Stücke
//     aus Zuordnungen der Art mapped), eingebettet über den Embedding-Dienst
//     wie in der Messung (vectors.go), per Kosinus, mehrere Formulierungen
//     über gewichtete RRF wie bei search.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kephalaion/kephalaion/internal/fusion"
)

// agentConfig sind die Angaben des Servers für den Agenten.
type agentConfig struct {
	// kephURL ist der MCP-Endpunkt des Nodes, kephHeaders der Befehl, der
	// die Header als JSON-Objekt ausgibt (wie headersHelper), kephCollection
	// die einzige zugelassene Collection (<hub>:<collection>).
	kephURL, kephHeaders, kephCollection string
	// kephNoAlso schaltet also ab: Der Agent sieht das Feld und den Text
	// dazu nirgends (Satz D1 in Task 055).
	kephNoAlso bool
	// chunks sind JSONL-Dateien mit Code-Stücken; ohne: kein code_search.
	chunks []string
	embed  embedConfig
	// warm bettet nur die Stücke ein (Cache) und endet.
	warm bool
}

// Die Kennzahlen von code_search.
const (
	codeSearchHits     = 10  // Treffer je Aufruf
	codeSearchDepth    = 50  // Tiefe je Formulierung vor der RRF
	codeSearchQueries  = 5   // höchstens so viele Formulierungen
	codeSearchFirst    = 3.0 // Gewicht der ersten Formulierung, wie FirstQuery bei search
	codeSearchRRFK     = 1.0 // k der RRF, wie bei search
	codeSearchExcerpt  = 600 // Bytes des Auszugs je Treffer
	kephToolSearch     = "search"
	kephToolRead       = "read"
	kephDocsPrefix     = "docs/"
	agentServerName    = "searcheval-agent"
	agentServerVersion = "1"
)

func runAgent(cfg agentConfig) error {
	ctx := context.Background()
	if cfg.warm {
		start := time.Now()
		cs, err := newCodeSearch(ctx, cfg.chunks, cfg.embed)
		if err != nil {
			return err
		}
		fmt.Printf("Stücke %d, eingebettet %d, aus dem Cache %d, %d Dim., %.1f s\n",
			len(cs.x.keys), cs.emb.fresh, cs.emb.cached, cs.x.dims(), time.Since(start).Seconds())
		return nil
	}
	var up *mcp.ClientSession
	var opts *mcp.ServerOptions
	if cfg.kephURL != "" {
		if cfg.kephCollection == "" {
			return errors.New("-agent-keph-collection fehlt")
		}
		var err error
		if up, err = connectKeph(ctx, cfg.kephURL, cfg.kephHeaders); err != nil {
			return err
		}
		defer up.Close()
		var full string
		if r := up.InitializeResult(); r != nil {
			full = r.Instructions
		}
		instr, err := kephInstructions(full, cfg.kephNoAlso)
		if err != nil {
			return err
		}
		opts = &mcp.ServerOptions{Instructions: instr}
	}
	srv := mcp.NewServer(&mcp.Implementation{Name: agentServerName, Version: agentServerVersion}, opts)
	if up != nil {
		if err := addKephProxy(ctx, srv, up, cfg.kephCollection, cfg.kephNoAlso); err != nil {
			return err
		}
	}
	if len(cfg.chunks) > 0 {
		cs, err := newCodeSearch(ctx, cfg.chunks, cfg.embed)
		if err != nil {
			return err
		}
		addCodeSearch(srv, cs)
	}
	return srv.Run(ctx, &mcp.StdioTransport{})
}

// headerTransport setzt auf jede Anfrage feste Header.
type headerTransport struct {
	base    http.RoundTripper
	headers map[string]string
}

func (t headerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	for k, v := range t.headers {
		r.Header.Set(k, v)
	}
	return t.base.RoundTrip(r)
}

// helperHeaders führt den Befehl aus (über sh, wie headersHelper) und liest
// die Header als JSON-Objekt; die Werte verlassen das Programm nie.
func helperHeaders(ctx context.Context, command string) (map[string]string, error) {
	if command == "" {
		return nil, nil
	}
	out, err := exec.CommandContext(ctx, "sh", "-c", command).Output()
	if err != nil {
		return nil, fmt.Errorf("Header-Befehl: %w", err)
	}
	var h map[string]string
	if err := json.Unmarshal(out, &h); err != nil {
		return nil, errors.New("Header-Befehl: Ausgabe ist kein JSON-Objekt aus Zeichenketten")
	}
	return h, nil
}

// connectKeph verbindet sich als MCP-Client mit dem Node.
func connectKeph(ctx context.Context, url, headersCmd string) (*mcp.ClientSession, error) {
	h, err := helperHeaders(ctx, headersCmd)
	if err != nil {
		return nil, err
	}
	client := mcp.NewClient(&mcp.Implementation{Name: agentServerName, Version: agentServerVersion}, nil)
	tr := &mcp.StreamableClientTransport{Endpoint: url, DisableStandaloneSSE: true,
		HTTPClient: &http.Client{Transport: headerTransport{base: http.DefaultTransport, headers: h}}}
	s, err := client.Connect(ctx, tr, nil)
	if err != nil {
		return nil, fmt.Errorf("Node %s: %w", url, err)
	}
	return s, nil
}

// toolCaller ist, was die Hülle vom Node braucht; *mcp.ClientSession
// erfüllt es.
type toolCaller interface {
	ListTools(context.Context, *mcp.ListToolsParams) (*mcp.ListToolsResult, error)
	CallTool(context.Context, *mcp.CallToolParams) (*mcp.CallToolResult, error)
}

// addKephProxy bietet search und read des Nodes an, mit Beschreibung und
// Schemata wie dort; jeder Aufruf geht durch kephGuard. Die Antwort von
// search geht in jedem Fall durch searchAnswer; mit noAlso verlieren
// Beschreibung, Ausgabeschema und Antwort von search alles zu also.
func addKephProxy(ctx context.Context, srv *mcp.Server, up toolCaller, collection string, noAlso bool) error {
	res, err := up.ListTools(ctx, nil)
	if err != nil {
		return fmt.Errorf("Werkzeuge des Nodes: %w", err)
	}
	found := 0
	for _, t := range res.Tools {
		if t.Name != kephToolSearch && t.Name != kephToolRead {
			continue
		}
		found++
		name := t.Name
		desc, out := t.Description, t.OutputSchema
		if noAlso && name == kephToolSearch {
			if desc, err = withoutAlso(desc); err != nil {
				return fmt.Errorf("Beschreibung von search: %w", err)
			}
			if out, err = schemaWithoutAlso(out); err != nil {
				return fmt.Errorf("Ausgabeschema von search: %w", err)
			}
		}
		if noAlso && (alsoWord.MatchString(desc) || alsoWord.MatchString(fmt.Sprint(t.InputSchema))) {
			return fmt.Errorf("%s nennt also auch nach dem Abschalten", name)
		}
		srv.AddTool(&mcp.Tool{Name: t.Name, Title: t.Title, Description: desc, InputSchema: t.InputSchema,
			OutputSchema: out, Annotations: t.Annotations},
			func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				args := map[string]any{}
				if len(req.Params.Arguments) > 0 {
					if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
						return toolError("Argumente sind kein JSON-Objekt"), nil
					}
				}
				if msg := kephGuard(name, args, collection); msg != "" {
					return toolError(msg), nil
				}
				res, err := up.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
				if err != nil || name != kephToolSearch {
					return res, err
				}
				if res, err = searchAnswer(res, noAlso); err != nil {
					fmt.Fprintln(os.Stderr, "search:", err)
					return toolError("Antwort von search nicht lesbar"), nil
				}
				return res, nil
			})
	}
	if found != 2 {
		return fmt.Errorf("Node bietet %d von 2 Werkzeugen (search, read)", found)
	}
	return nil
}

// kephGuard prüft die Argumente eines Aufrufs und setzt collection fest:
// Zugelassen ist nur die eine Collection (auch ohne Hub-Teil oder leer),
// read nur mit name unter docs/ und ohne id (eine id nennt ein Dokument in
// jeder Collection). Ein nicht leerer Text heißt abgelehnt.
func kephGuard(tool string, args map[string]any, collection string) string {
	if v, ok := args["collection"]; ok && v != nil {
		s, _ := v.(string)
		_, short, _ := strings.Cut(collection, ":")
		if s != "" && s != collection && s != short {
			return fmt.Sprintf("abgelehnt: in diesem Aufbau ist nur die Collection %s zugänglich", collection)
		}
	}
	args["collection"] = collection
	if tool != kephToolRead {
		return ""
	}
	if v, ok := args["id"]; ok && v != nil && v != "" {
		return "abgelehnt: read mit id ist in diesem Aufbau nicht zugänglich, bitte name verwenden"
	}
	delete(args, "id")
	name, _ := args["name"].(string)
	if name != strings.TrimSuffix(kephDocsPrefix, "/") && !strings.HasPrefix(name, kephDocsPrefix) {
		return "abgelehnt: in diesem Aufbau liest read nur Dokumente unter docs/"
	}
	return ""
}

// alsoWord findet das Wort also, den Namen des Feldes (Task 053), auch in
// einem Satz über das Feld.
var alsoWord = regexp.MustCompile(`(?i)\balso\b`)

var (
	// alsoClause ist ein Satzteil nach einem Komma, der mit „(also)“ endet.
	alsoClause = regexp.MustCompile(`,[^,.;:()]*\(also\)`)
	// alsoParen ist eine Klammer, die also nennt.
	alsoParen = regexp.MustCompile(`\s*\([^()]*\balso\b[^()]*\)`)
)

// withoutAlso nimmt aus einem Text alles zu also: einen Satzteil, der mit
// „(also)“ endet, eine Klammer, die also nennt, und danach jeden Satz, der
// es noch nennt. Bleibt das Wort stehen, ist das ein Fehler: Der Text des
// Nodes hat sich geändert, und die Hülle schaltet also nicht mehr sauber ab.
func withoutAlso(text string) (string, error) {
	s := alsoClause.ReplaceAllString(text, "")
	s = alsoParen.ReplaceAllString(s, "")
	var b strings.Builder
	for _, sentence := range strings.SplitAfter(s, ". ") {
		if !alsoWord.MatchString(sentence) {
			b.WriteString(sentence)
		}
	}
	s = strings.TrimRight(b.String(), " ")
	if alsoWord.MatchString(s) {
		return "", errors.New("also lässt sich nicht aus dem Text nehmen")
	}
	return s, nil
}

// kephInstructions kürzt die Anleitung des Nodes auf den Teil zu search und
// read: den ersten Absatz (was Kephalaion ist) und den Absatz „Suchen:“.
// Die übrigen Absätze nennen Werkzeuge, die der Agent nicht hat. Mit noAlso
// ohne den Teil zu also.
func kephInstructions(full string, noAlso bool) (string, error) {
	paras := strings.Split(strings.TrimSpace(full), "\n\n")
	var search string
	for _, p := range paras {
		if strings.HasPrefix(p, "Suchen:") {
			search = p
			break
		}
	}
	if search == "" {
		return "", errors.New("Anleitung des Nodes ohne den Absatz „Suchen:“")
	}
	out := paras[0] + "\n\n" + search
	if noAlso {
		return withoutAlso(out)
	}
	return out, nil
}

// dropKey nimmt key aus jedem Objekt in v, auch verschachtelt.
func dropKey(v any, key string) {
	switch x := v.(type) {
	case map[string]any:
		delete(x, key)
		for _, e := range x {
			dropKey(e, key)
		}
	case []any:
		for _, e := range x {
			dropKey(e, key)
		}
	}
}

// schemaWithoutAlso ist das Ausgabeschema von search ohne die Eigenschaft
// also, auch nicht unter required, und ohne Text zu also in den
// Beschreibungen.
func schemaWithoutAlso(schema any) (any, error) {
	if schema == nil {
		return nil, nil
	}
	b, err := json.Marshal(schema)
	if err != nil {
		return nil, err
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	var walk func(v any) error
	walk = func(v any) error {
		switch x := v.(type) {
		case map[string]any:
			if p, ok := x["properties"].(map[string]any); ok {
				delete(p, "also")
			}
			if r, ok := x["required"].([]any); ok {
				keep := []any{}
				for _, e := range r {
					if e != "also" {
						keep = append(keep, e)
					}
				}
				x["required"] = keep
			}
			if d, ok := x["description"].(string); ok && alsoWord.MatchString(d) {
				d, err := withoutAlso(d)
				if err != nil {
					return err
				}
				x["description"] = d
			}
			for _, e := range x {
				if err := walk(e); err != nil {
					return err
				}
			}
		case []any:
			for _, e := range x {
				if err := walk(e); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(v); err != nil {
		return nil, err
	}
	if b, _ = json.Marshal(v); alsoWord.Match(b) {
		return nil, errors.New("also bleibt im Schema")
	}
	return v, nil
}

// searchAnswer gibt die Antwort von search in beiden Sätzen gleich weiter:
// der Text (JSON) gelesen und mit json.Marshal neu geschrieben, die
// strukturierte Antwort aus demselben Wert. Mit noAlso fehlt das Feld also
// in beiden. Eine Fehlerantwort geht unverändert weiter.
func searchAnswer(res *mcp.CallToolResult, noAlso bool) (*mcp.CallToolResult, error) {
	if res == nil || res.IsError {
		return res, nil
	}
	if len(res.Content) != 1 {
		return nil, fmt.Errorf("%d Inhalte statt einem", len(res.Content))
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		return nil, errors.New("Inhalt ist kein Text")
	}
	var v any
	if err := json.Unmarshal([]byte(tc.Text), &v); err != nil {
		return nil, err
	}
	if noAlso {
		dropKey(v, "also")
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var sc any
	if err := json.Unmarshal(b, &sc); err != nil {
		return nil, err
	}
	return &mcp.CallToolResult{Meta: res.Meta, Content: []mcp.Content{&mcp.TextContent{Text: string(b)}},
		StructuredContent: sc}, nil
}

func toolError(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: msg}}}
}

// codeSearch ist die Vektorsuche über Code-Stücke.
type codeSearch struct {
	mu   sync.Mutex // der Embedder hält einen Cache ohne Sperre
	emb  *embedder
	x    *vectorIndex
	byID map[string]codeChunk
}

func newCodeSearch(ctx context.Context, files []string, ec embedConfig) (*codeSearch, error) {
	if ec.url == "" || ec.model == "" {
		return nil, errors.New("code_search braucht -embed-url und -embed-model")
	}
	cs := &codeSearch{byID: map[string]codeChunk{}}
	var secs []section
	for _, f := range files {
		chunks, err := loadChunks(f)
		if err != nil {
			return nil, err
		}
		for _, c := range chunks {
			if _, dup := cs.byID[c.ID]; dup {
				return nil, fmt.Errorf("Stück-id %q doppelt (%s)", c.ID, f)
			}
			cs.byID[c.ID] = c
			secs = append(secs, section{key: c.ID, text: c.Text})
		}
	}
	emb, err := newEmbedder(ec)
	if err != nil {
		return nil, err
	}
	cs.emb = emb
	if cs.x, err = buildIndex(ctx, emb, secs); err != nil {
		_ = emb.save()
		return nil, err
	}
	return cs, emb.save()
}

// codeHit ist ein Treffer von code_search.
type codeHit struct {
	Rank   int    `json:"rank"`
	Path   string `json:"path"`
	Symbol string `json:"symbol,omitempty"`
	Lines  string `json:"lines,omitempty"`
	Kind   string `json:"kind"`
	// Targets: bei Begriffen der Oberfläche die Code-Stellen, die sie zeigen.
	Targets []codeGold `json:"targets,omitempty"`
	Excerpt string     `json:"excerpt"`
}

// uiTermsKind ist die Art, unter der code_search Stücke der Art mapped zeigt.
const uiTermsKind = "ui_terms"

// search liefert die besten Stücke zu den Formulierungen; mehrere gehen
// über gewichtete RRF zusammen, die erste zählt am meisten.
func (cs *codeSearch) search(ctx context.Context, queries []string, limit int) ([]codeHit, error) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	var lists []fusion.List
	for i, q := range queries {
		v, err := cs.emb.queryVector(ctx, q)
		if err != nil {
			return nil, err
		}
		w := 1.0
		if i == 0 {
			w = codeSearchFirst
		}
		lists = append(lists, fusion.List{Weight: w, Keys: cs.x.search(v, codeSearchDepth)})
	}
	keys := fusion.RRF(codeSearchRRFK, lists...)
	out := make([]codeHit, 0, min(limit, len(keys)))
	for i, k := range keys[:min(limit, len(keys))] {
		c := cs.byID[k]
		h := codeHit{Rank: i + 1, Path: c.Path, Symbol: c.Symbol, Kind: c.Kind, Excerpt: excerpt(c.Text, codeSearchExcerpt)}
		if c.Kind == mappedKind {
			h.Symbol, h.Kind, h.Targets = "", uiTermsKind, c.Targets
		} else if c.End > 0 {
			h.Lines = fmt.Sprintf("%d-%d", c.Start, c.End)
		}
		out = append(out, h)
	}
	return out, nil
}

// excerpt kürzt s auf höchstens n Bytes an einer Zeichengrenze.
func excerpt(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + " …"
}

// codeSearchInput sammelt query und queries: ohne Leere, höchstens
// codeSearchQueries, query vorn.
func codeSearchInput(query string, queries []string) ([]string, error) {
	var out []string
	for _, q := range append([]string{query}, queries...) {
		if q = strings.TrimSpace(q); q != "" {
			out = append(out, q)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("query oder queries fehlt")
	}
	if len(out) > codeSearchQueries {
		return nil, fmt.Errorf("höchstens %d Formulierungen", codeSearchQueries)
	}
	return out, nil
}

const codeSearchDescription = "Semantic search (vector embeddings) over the Python code of the repository: " +
	"functions, methods, classes and module heads, plus chunks that map terms of the user interface " +
	"(English and German) to the code that shows them. Returns the 10 best matching chunks with file " +
	"(relative to the repository root), symbol path, lines, kind and an excerpt; ui_terms chunks name " +
	"their targets in the code. Several phrasings of the same question in queries (at most 5 together " +
	"with query, the first counts most) are fused."

var codeSearchSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "query": {"type": "string", "description": "a phrasing of what you are looking for, plain words or identifiers"},
    "queries": {"type": "array", "items": {"type": "string"}, "description": "more phrasings of the same question, at most 5 with query"}
  },
  "additionalProperties": false
}`)

func addCodeSearch(srv *mcp.Server, cs *codeSearch) {
	srv.AddTool(&mcp.Tool{Name: "code_search", Description: codeSearchDescription, InputSchema: codeSearchSchema,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}},
		func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var in struct {
				Query   string   `json:"query"`
				Queries []string `json:"queries"`
			}
			if len(req.Params.Arguments) > 0 {
				if err := json.Unmarshal(req.Params.Arguments, &in); err != nil {
					return toolError("Argumente: " + err.Error()), nil
				}
			}
			qs, err := codeSearchInput(in.Query, in.Queries)
			if err != nil {
				return toolError(err.Error()), nil
			}
			hits, err := cs.search(ctx, qs, codeSearchHits)
			if err != nil {
				fmt.Fprintln(os.Stderr, "code_search:", err)
				return toolError("Suche fehlgeschlagen: " + err.Error()), nil
			}
			b, _ := json.Marshal(map[string]any{"hits": hits})
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}, nil
		})
}
