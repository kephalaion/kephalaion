//go:build searcheval

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Die Hülle lässt nur die eine Collection zu und read nur unter docs/.
func TestKephGuard(t *testing.T) {
	const coll = "hub:alpha"
	cases := []struct {
		tool     string
		args     map[string]any
		rejected bool
	}{
		{"search", map[string]any{"query": "x"}, false},
		{"search", map[string]any{"query": "x", "collection": ""}, false},
		{"search", map[string]any{"query": "x", "collection": "alpha"}, false},
		{"search", map[string]any{"query": "x", "collection": "hub:alpha"}, false},
		{"search", map[string]any{"query": "x", "collection": "hub:beta"}, true},
		{"search", map[string]any{"query": "x", "collection": "beta"}, true},
		{"read", map[string]any{"name": "docs/a.md"}, false},
		{"read", map[string]any{"name": "docs"}, false},
		{"read", map[string]any{"name": "results/a.md"}, true},
		{"read", map[string]any{"name": ""}, true},
		{"read", map[string]any{"id": "01ABC"}, true},
		{"read", map[string]any{"name": "docs/a.md", "collection": "hub:beta"}, true},
	}
	for _, c := range cases {
		msg := kephGuard(c.tool, c.args, coll)
		if (msg != "") != c.rejected {
			t.Errorf("%s %v: abgelehnt %q, erwartet %v", c.tool, c.args, msg, c.rejected)
		}
		if msg == "" && c.args["collection"] != coll {
			t.Errorf("%s %v: collection nicht festgesetzt", c.tool, c.args)
		}
	}
}

// fakeNode ist ein Node mit search, read und einem weiteren Werkzeug; er
// gibt die Argumente zurück, die bei ihm ankommen.
func fakeNode(t *testing.T) *mcp.ClientSession {
	t.Helper()
	srv := mcp.NewServer(&mcp.Implementation{Name: "node", Version: "0"}, nil)
	schema := json.RawMessage(`{"type":"object","properties":{"collection":{"type":"string"},"name":{"type":"string"},"query":{"type":"string"},"id":{"type":"string"}}}`)
	for _, name := range []string{"search", "read", "write"} {
		srv.AddTool(&mcp.Tool{Name: name, Description: "desc " + name, InputSchema: schema},
			func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(req.Params.Arguments)}}}, nil
			})
	}
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := srv.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	s, err := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// connect verbindet einen Client mit srv.
func connect(t *testing.T, srv *mcp.Server) *mcp.ClientSession {
	t.Helper()
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := srv.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	s, err := mcp.NewClient(&mcp.Implementation{Name: "agent", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func text(t *testing.T, r *mcp.CallToolResult) string {
	t.Helper()
	if len(r.Content) != 1 {
		t.Fatalf("Inhalt: %v", r.Content)
	}
	return r.Content[0].(*mcp.TextContent).Text
}

// Die Hülle bietet nur search und read, mit der Beschreibung des Nodes,
// setzt collection fest und reicht Abgelehntes nicht weiter.
func TestKephProxy(t *testing.T) {
	ctx := context.Background()
	srv := mcp.NewServer(&mcp.Implementation{Name: "h", Version: "0"}, nil)
	if err := addKephProxy(ctx, srv, fakeNode(t), "hub:alpha"); err != nil {
		t.Fatal(err)
	}
	agent := connect(t, srv)
	tools, err := agent.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tl := range tools.Tools {
		names = append(names, tl.Name+":"+tl.Description)
	}
	if !reflect.DeepEqual(names, []string{"read:desc read", "search:desc search"}) {
		t.Errorf("Werkzeuge: %v", names)
	}
	r, err := agent.CallTool(ctx, &mcp.CallToolParams{Name: "search", Arguments: map[string]any{"query": "x"}})
	if err != nil || r.IsError {
		t.Fatalf("search: %v %v", r, err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(text(t, r)), &got); err != nil || got["collection"] != "hub:alpha" {
		t.Errorf("beim Node angekommen: %s", text(t, r))
	}
	r, err = agent.CallTool(ctx, &mcp.CallToolParams{Name: "read", Arguments: map[string]any{"name": "x.jsonl", "collection": "hub:beta"}})
	if err != nil || !r.IsError || !strings.HasPrefix(text(t, r), "abgelehnt") {
		t.Errorf("fremde Collection: %v %v", r, err)
	}
}

// code_search: Rangfolge nach Kosinus, mehrere Formulierungen über RRF,
// Stücke einer Zuordnung mit ihren Zielen, Auszug gekürzt.
func TestCodeSearch(t *testing.T) {
	seen := 0
	emb := fakeEmbeddings(t, &seen)
	defer emb.Close()
	dir := t.TempDir()
	long := strings.Repeat("ä", 400)
	write := func(name string, lines ...string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	code := write("code.jsonl",
		`{"id":"a.py::f","path":"a.py","symbol":"f","start":1,"end":3,"kind":"function","text":"aaaa"}`,
		`{"id":"a.py::K.m","path":"a.py","symbol":"K.m","start":5,"end":9,"kind":"method","text":"bbbb`+long+`"}`)
	ui := write("ui.jsonl",
		`{"id":"ui:0000","path":"t/x.html","symbol":"ui:0000","kind":"mapped","text":"aabb","targets":[{"path":"a.py","symbol":"K.m"}]}`)
	ctx := context.Background()
	cs, err := newCodeSearch(ctx, []string{code, ui}, embedConfig{url: emb.URL, model: "m", cache: filepath.Join(dir, "v.json")})
	if err != nil {
		t.Fatal(err)
	}
	hits, err := cs.search(ctx, []string{"aa"}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 3 || hits[0].Symbol != "f" || hits[0].Lines != "1-3" || hits[1].Kind != uiTermsKind ||
		hits[1].Symbol != "" || !reflect.DeepEqual(hits[1].Targets, []codeGold{{"a.py", "K.m"}}) {
		t.Errorf("Treffer: %+v", hits)
	}
	if !strings.HasSuffix(hits[2].Excerpt, " …") || len(hits[2].Excerpt) > codeSearchExcerpt+4 {
		t.Errorf("Auszug: %d Bytes", len(hits[2].Excerpt))
	}
	// Die erste Formulierung zählt dreifach: "bbbb" vorn hält K.m vor f.
	hits, err = cs.search(ctx, []string{"bbbb", "aa"}, 1)
	if err != nil || len(hits) != 1 || hits[0].Symbol != "K.m" {
		t.Errorf("RRF: %+v %v", hits, err)
	}
	// Über MCP: query fehlt, zu viele Formulierungen.
	srv := mcp.NewServer(&mcp.Implementation{Name: "h", Version: "0"}, nil)
	addCodeSearch(srv, cs)
	agent := connect(t, srv)
	r, err := agent.CallTool(ctx, &mcp.CallToolParams{Name: "code_search", Arguments: map[string]any{"queries": []string{"aa"}}})
	if err != nil || r.IsError || !strings.Contains(text(t, r), `"symbol":"f"`) {
		t.Errorf("queries allein: %v %v", r, err)
	}
	r, err = agent.CallTool(ctx, &mcp.CallToolParams{Name: "code_search", Arguments: map[string]any{}})
	if err != nil || !r.IsError {
		t.Errorf("ohne query: %v %v", r, err)
	}
	r, err = agent.CallTool(ctx, &mcp.CallToolParams{Name: "code_search",
		Arguments: map[string]any{"query": "a", "queries": []string{"b", "c", "d", "e", "f"}}})
	if err != nil || !r.IsError {
		t.Errorf("sechs Formulierungen: %v %v", r, err)
	}
	// Eine id in zwei Dateien ist ein Fehler.
	if _, err := newCodeSearch(ctx, []string{code, code}, embedConfig{url: emb.URL, model: "m"}); err == nil {
		t.Error("doppelte id nicht erkannt")
	}
}

// Der Header-Befehl liefert ein JSON-Objekt; alles andere ist ein Fehler.
func TestHelperHeaders(t *testing.T) {
	ctx := context.Background()
	h, err := helperHeaders(ctx, `printf '{"X-Test":"1"}'`)
	if err != nil || h["X-Test"] != "1" {
		t.Errorf("Header: %v %v", h, err)
	}
	if _, err := helperHeaders(ctx, "printf kaputt"); err == nil {
		t.Error("keine JSON-Ausgabe nicht erkannt")
	}
	if h, err := helperHeaders(ctx, ""); err != nil || h != nil {
		t.Errorf("ohne Befehl: %v %v", h, err)
	}
}
