package mcpnode

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/kephalaion/kephalaion/internal/contract"
	"github.com/kephalaion/kephalaion/internal/ident"
	"github.com/kephalaion/kephalaion/internal/node/replica"
	"github.com/kephalaion/kephalaion/internal/reqlog"
)

// Das Werkzeug search (Task 033, docs/indizierung.md, „Suche über MCP“):
// Volltextsuche über docs/ der lesbaren Collections, aus dem Index der
// Replica (replica.Search). Lesbarkeit wie list; getrennte Listen je
// Collection, Rang ab 1, kein Punktwert.

// Grenzen von limit bei search (Entscheidung 21).
const (
	SearchDefaultLimit = 10
	SearchMaxLimit     = 50
)

// SearchMaxQueries ist, wie viele Formulierungen search höchstens nimmt,
// query und queries zusammen.
const SearchMaxQueries = 5

// SearchInput sind die Argumente von search.
type SearchInput struct {
	Query      string   `json:"query,omitempty" jsonschema:"eine Formulierung: einfache Wörter, auch eine Frage; keine Suchsyntax"`
	Queries    []string `json:"queries,omitempty" jsonschema:"mehrere Formulierungen derselben Frage, die erste zählt am meisten; höchstens 5 mit query zusammen"`
	Collection string   `json:"collection,omitempty" jsonschema:"<hub>:<collection> oder <hub>:, Hub-Teil entbehrlich bei nur einem Hub; leer alle lesbaren Collections aller angemeldeten Hubs"`
	Path       string   `json:"path,omitempty" jsonschema:"nur unter diesem Verzeichnis: docs oder darunter, etwa docs/manual"`
	Limit      int      `json:"limit,omitempty" jsonschema:"höchstens so viele Treffer je Collection, Standard 10, höchstens 50"`
	MaxTokens  int      `json:"max_tokens,omitempty" jsonschema:"Budget für den Text der besten Treffer in Tokens (grob 4 Bytes), Standard 2000, höchstens 8000"`
}

// SearchOutput ist die Antwort von search: je Collection mit Treffern eine
// Liste, nach Adresse; ohne Treffer leer und ein Hinweis.
type SearchOutput struct {
	Results []SearchResult `json:"results"`
	// Hint steht nur, wenn nichts gefunden wurde.
	Hint string `json:"hint,omitempty"`
	// UnreadableHubs nennt Hubs, deren Replica sich nicht lesen ließ.
	UnreadableHubs []string `json:"unreadable_hubs,omitempty"`
}

// SearchResult sind die Treffer einer Collection, nach Rang.
type SearchResult struct {
	Address string      `json:"address"`
	Hits    []SearchHit `json:"hits"`
}

// SearchHit ist ein Treffer: ein Abschnitt eines Dokuments. name und
// section.anchor gehen unverändert an read (name, section).
type SearchHit struct {
	Rank        int        `json:"rank"`
	Name        string     `json:"name"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	Section     HitSection `json:"section"`
	Excerpt     string     `json:"excerpt"`
	// Text ist der Abschnitt wie bei read mit section, nur bei den besten
	// Treffern und solange max_tokens reicht; Truncated: an einer
	// Zeilengrenze gekürzt.
	Text      string `json:"text,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
	// Also sind weitere Abschnitte desselben Dokuments, die die Anfrage auch
	// treffen und nicht selbst in der Liste stehen (docs/begriffe.md, „also“);
	// anchor geht mit name an read.
	Also []HitAlso `json:"also,omitempty"`
}

// HitAlso ist ein weiterer Abschnitt im Dokument eines Treffers.
type HitAlso struct {
	Heading string `json:"heading"`
	Anchor  string `json:"anchor"`
}

// HitSection ist der Abschnitt eines Treffers: die Überschrift, der Pfad der
// Überschriften bis zu ihr und der Anker. Vor der ersten Überschrift sind
// heading und anchor leer — dann read ohne section.
type HitSection struct {
	Heading  string   `json:"heading"`
	Headings []string `json:"headings"`
	Anchor   string   `json:"anchor"`
}

const searchDescription = "Volltextsuche über docs/ der lesbaren Collections (Replica, FTS5). Mehrere Formulierungen " +
	"derselben Frage in queries (höchstens 5, die erste zählt am meisten): zuerst eine kurze englische in einfachen " +
	"Wörtern, Bezeichner und Fehlertexte wörtlich als eigene, gern eine aus anderem Blickwinkel; query nimmt eine " +
	"einzelne. Keine Suchsyntax; Füllwörter fallen weg, Bezeichner und Text in Anführungszeichen gelten als Phrase. " +
	"Treffer sind Abschnitte: je Collection eine Liste hits mit rank (ab 1), name, title, description, section " +
	"(heading, headings, anchor) und excerpt; ein Abschnitt je Dokument. Die besten drei tragen text, den Abschnitt " +
	"wie bei read, zusammen höchstens max_tokens (Standard 2000, höchstens 8000), truncated: an einer Zeilengrenze " +
	"gekürzt. Ein Treffer kann unter also einen weiteren Abschnitt seines Dokuments nennen (heading, anchor), der die " +
	"Anfrage auch trifft, aber keinen Platz in der Liste hat: Beantwortet der Treffer die Frage nicht, steht sie oft " +
	"dort. read mit name und section.anchor (oder dem anchor aus also) nur für Gekürztes, weitere Treffer oder " +
	"Nachbarabschnitte. path grenzt " +
	"auf ein Verzeichnis unter docs/ ein, limit (Standard 10, höchstens 50) gilt je Collection. Ohne Treffer: hint " +
	"auf docs/index.md, die Übersicht. index.md, docs/README.md und Mahnungen sind nie Treffer. Eigene " +
	"Schreibvorgänge findet search sofort, Änderungen anderer erst nach dem Abgleich."

func (n *Node) search(ctx context.Context, req *mcp.CallToolRequest, in SearchInput) (*mcp.CallToolResult, SearchOutput, error) {
	reqlog.Note(ctx, "op", "search")
	out, err := n.doSearch(ctx, req, in)
	if err != nil {
		return nil, SearchOutput{}, toolFailure(ctx, err)
	}
	return nil, out, nil
}

func (n *Node) doSearch(ctx context.Context, req *mcp.CallToolRequest, in SearchInput) (SearchOutput, error) {
	queries, err := searchQueries(in.Query, in.Queries)
	if err != nil {
		return SearchOutput{}, err
	}
	limit, err := searchLimit(in.Limit)
	if err != nil {
		return SearchOutput{}, err
	}
	budget, err := searchBudget(in.MaxTokens)
	if err != nil {
		return SearchOutput{}, err
	}
	prefix, err := searchPrefix(in.Path)
	if err != nil {
		return SearchOutput{}, err
	}
	r, err := n.begin(ctx, req)
	if err != nil {
		return SearchOutput{}, err
	}
	var results []SearchResult
	collect := func(a *hubAccess, only string) error {
		for _, c := range a.collections() {
			if only != "" && c != only {
				continue
			}
			hits, err := a.rep.Search(ctx, c, prefix, queries, limit, replica.DefaultSearchParams())
			if err != nil {
				return err
			}
			if len(hits) == 0 {
				continue
			}
			if err := a.rep.AttachText(ctx, c, hits, &budget); err != nil {
				return err
			}
			results = append(results, SearchResultOf(ident.Address(a.hub, c), hits))
		}
		return nil
	}
	var unreadable []string
	if in.Collection == "" {
		unread, err := r.eachValid(ctx, func(a *hubAccess) error { return collect(a, "") })
		if err != nil {
			return SearchOutput{}, err
		}
		if len(unread) > 0 {
			unreadable = unread
		}
	} else {
		t, err := r.resolve(in.Collection)
		if err != nil {
			return SearchOutput{}, err
		}
		a, err := r.open(ctx, t)
		if err != nil {
			return SearchOutput{}, err
		}
		err = a.wrap(ctx, collect(a, t.Collection))
		a.Close()
		if err != nil {
			return SearchOutput{}, err
		}
	}
	out := SearchOutputOf(results...)
	out.UnreadableHubs = unreadable
	reqlog.Note(ctx, "hits", fmt.Sprint(len(out.Results)))
	return out, nil
}

// SearchOutputOf ist die Antwort von search aus den Listen der Collections
// mit Treffern; ohne Liste der Hinweis auf die Übersicht.
func SearchOutputOf(results ...SearchResult) SearchOutput {
	out := SearchOutput{Results: []SearchResult{}}
	out.Results = append(out.Results, results...)
	if len(out.Results) == 0 {
		out.Hint = "Nichts gefunden. Übersicht: read auf docs/index.md der Collection (je Verzeichnis eine index.md); " +
			"oder andere englische Wörter."
	}
	return out
}

// SearchResultOf macht aus den Treffern einer Collection (replica.Search,
// mit Text aus AttachText) ihre Liste in der Antwort von search, Rang ab 1.
// Auch das Messprogramm baut die Antwort damit und mit SearchOutputOf, um
// ihre Länge zu messen (tools/searcheval).
func SearchResultOf(address string, hits []replica.Hit) SearchResult {
	res := SearchResult{Address: address, Hits: make([]SearchHit, len(hits))}
	for i, h := range hits {
		headings := h.Headings
		if headings == nil {
			headings = []string{}
		}
		res.Hits[i] = SearchHit{Rank: i + 1, Name: h.Name, Title: h.Title, Description: h.Description,
			Section: HitSection{Heading: h.Heading, Headings: headings, Anchor: h.Anchor}, Excerpt: h.Excerpt,
			Text: h.Text, Truncated: h.Truncated}
		for _, a := range h.Also {
			res.Hits[i].Also = append(res.Hits[i].Also, HitAlso{Heading: a.Heading, Anchor: a.Anchor})
		}
	}
	return res
}

// searchQueries legt query und queries zu einer Liste von Formulierungen
// zusammen, query zuerst. Einträge ohne Wort fallen weg; bleibt keiner, fehlt
// die Anfrage. Mehr als SearchMaxQueries Einträge sind ein Fehler.
func searchQueries(query string, queries []string) ([]string, error) {
	all := queries
	if query != "" {
		all = append([]string{query}, queries...)
	}
	if len(all) > SearchMaxQueries {
		return nil, &toolError{msg: fmt.Sprintf("%d Formulierungen: höchstens %d in query und queries zusammen",
			len(all), SearchMaxQueries)}
	}
	var out []string
	for _, q := range all {
		if replica.HasTerms(q) {
			out = append(out, q)
		}
	}
	if len(out) == 0 {
		return nil, &toolError{msg: "query fehlt: erwartet in query oder queries einfache Wörter, am besten auf Englisch"}
	}
	return out, nil
}

// searchBudget prüft max_tokens und liefert das Budget für den Text der
// besten Treffer: Standard replica.DefaultMaxTokens, mehr als
// replica.MaxMaxTokens wird gekürzt. Es gilt für die ganze Antwort, über die
// Collections in ihrer Reihenfolge.
func searchBudget(maxTokens int) (replica.TextBudget, error) {
	switch {
	case maxTokens < 0:
		return replica.TextBudget{}, &toolError{msg: fmt.Sprintf("max_tokens %d: erwartet eine Zahl ab 1", maxTokens)}
	case maxTokens == 0:
		maxTokens = replica.DefaultMaxTokens
	case maxTokens > replica.MaxMaxTokens:
		maxTokens = replica.MaxMaxTokens
	}
	return replica.TextBudget{Hits: replica.DefaultTextHits, Bytes: maxTokens * replica.BytesPerToken}, nil
}

// searchLimit prüft limit: Standard SearchDefaultLimit, mehr als
// SearchMaxLimit wird gekürzt.
func searchLimit(limit int) (int, error) {
	switch {
	case limit < 0:
		return 0, &toolError{msg: fmt.Sprintf("limit %d: erwartet eine Zahl ab 1", limit)}
	case limit == 0:
		return SearchDefaultLimit, nil
	case limit > SearchMaxLimit:
		return SearchMaxLimit, nil
	}
	return limit, nil
}

// searchPrefix liefert das Verzeichnis, unter dem gesucht wird, mit '/' am
// Ende: docs/ ohne path, sonst path — docs oder darunter.
func searchPrefix(path string) (string, error) {
	p, err := ident.DocDirPrefix(path)
	if err != nil {
		return "", &toolError{msg: "path: " + err.Error()}
	}
	switch {
	case p == "":
		return contract.DocsDir + "/", nil
	case !strings.HasPrefix(p, contract.DocsDir+"/"):
		return "", &toolError{msg: fmt.Sprintf("path %q: gesucht wird nur unter %s/; erwartet %s oder ein Verzeichnis "+
			"darunter", path, contract.DocsDir, contract.DocsDir)}
	}
	return p, nil
}
