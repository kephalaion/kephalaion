package replica

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/kephalaion/kephalaion/internal/fusion"
)

// Suche im Volltextindex über docs/ (Task 033, index.go): FTS5 mit bm25(),
// Gewichte nach docs/indizierung.md, Entscheidung 12 — Titel, Überschriften
// und questions hoch, description und hints mittel, der Text normal.

// MaxQueryWords begrenzt die Wörter einer Anfrage; der Rest fällt weg.
const MaxQueryWords = 32

// SearchParams sind die freien Parameter der Suche. Werkzeug und
// Messprogramm (tools/searcheval) gehen denselben Weg; die Standardwerte
// (DefaultSearchParams) sind die gemessenen. Die JSON-Namen sind die des
// Messprogramms (-params).
type SearchParams struct {
	// Weights sind die Gewichte der Spalten von sections_fts in bm25(), in
	// ihrer Reihenfolge: title, headings, questions, description, hints, body.
	Weights [6]float64 `json:"weights"`
	// MaxHitsPerDocument ist, wie viele Abschnitte eines Dokuments eine
	// Liste höchstens trägt.
	MaxHitsPerDocument int `json:"max_hits_per_document"`
	// StopWords: Füllwörter fallen aus der Anfrage, nie alle.
	StopWords bool `json:"stop_words"`
	// WeightAll, WeightAny und WeightIdent sind die Gewichte der
	// Teilanfragen in der Fusion: alle Begriffe (AND), irgendeiner (OR),
	// nur die Bezeichner als Phrase.
	WeightAll   float64 `json:"weight_all"`
	WeightAny   float64 `json:"weight_any"`
	WeightIdent float64 `json:"weight_ident"`
	// IdentParts: Die OR-Anfrage trägt auch die Teilwörter der Bezeichner.
	IdentParts bool `json:"ident_parts"`
	// IdentFirst: Treffer der Bezeichner-Anfrage stehen vor allen anderen.
	IdentFirst bool `json:"ident_first"`
	// RRFK ist k der Reciprocal Rank Fusion.
	RRFK float64 `json:"rrf_k"`
	// Depth ist, wie viele Abschnitte je Teilanfrage in die Fusion gehen.
	Depth int `json:"depth"`
}

// DefaultSearchParams liefert die Standardwerte der Suche: Titel,
// Überschriften und questions hoch, description und hints mittel, der Text
// normal (Entscheidung 12); höchstens drei Abschnitte je Dokument
// (Entscheidung 21).
func DefaultSearchParams() SearchParams {
	return SearchParams{
		Weights:            [6]float64{8, 8, 8, 3, 3, 1},
		MaxHitsPerDocument: 3,
		StopWords:          true,
		WeightAll:          1,
		WeightAny:          0.5,
		WeightIdent:        1,
		IdentParts:         true,
		RRFK:               1,
		Depth:              50,
	}
}

// searchSQL ist die Anfrage an den Index mit den Gewichten aus p.
func searchSQL(p SearchParams) string {
	w := p.Weights
	return fmt.Sprintf(`SELECT s.id, s.name, s.anchor, s.heading, s.headings, s.title, s.description
	FROM sections_fts JOIN sections s ON s.id = sections_fts.rowid
	WHERE sections_fts MATCH ? AND s.collection = ? AND s.name >= ? AND s.name < ?
	ORDER BY bm25(sections_fts, %g, %g, %g, %g, %g, %g), s.name, s.ord
	LIMIT ?`, w[0], w[1], w[2], w[3], w[4], w[5])
}

// qExcerpt ist der Auszug eines Abschnitts zu einer Anfrage. Er wird nur für
// die Treffer der Antwort gebildet: snippet() je Zeile vor dem Sortieren
// kostete bei einer breiten Anfrage den größten Teil der Zeit.
const qExcerpt = `SELECT snippet(sections_fts, 5, '', '', '…', 24) FROM sections_fts
	WHERE sections_fts MATCH ? AND rowid = ?`

// Hit ist ein Treffer: ein Abschnitt mit den Feldern seines Dokuments.
type Hit struct {
	Name        string
	Anchor      string
	Heading     string
	Headings    []string
	Title       string
	Description string
	Excerpt     string
	// id und match: die Zeile im Index und die Anfrage, die sie fand — für
	// den Auszug.
	id    int64
	match string
}

func (h Hit) key() string { return h.Name + "#" + h.Anchor }

// Search sucht in den Abschnitten einer Collection unter prefix (ein
// Verzeichnis mit '/' am Ende, mindestens docs/) nach den Formulierungen
// queries: je Formulierung die Teilanfragen aus parseQuery, jede eine Liste
// nach bm25(), zusammengeführt per gewichteter RRF (fusion.RRF). Höchstens
// limit Treffer, von einem Dokument höchstens p.MaxHitsPerDocument.
// Formulierungen ohne Wort zählen nicht.
func (r *Replica) Search(ctx context.Context, collection, prefix string, queries []string, limit int,
	p SearchParams) ([]Hit, error) {
	out := []Hit{}
	if limit <= 0 {
		return out, nil
	}
	hi := prefix[:len(prefix)-1] + "0"
	found := map[string]Hit{}
	identKeys := map[string]bool{}
	var lists []fusion.List
	run := func(match string, weight float64) ([]string, error) {
		if match == "" || weight <= 0 {
			return nil, nil
		}
		hits, err := r.match(ctx, searchSQL(p), match, collection, prefix, hi, max(p.Depth, limit))
		if err != nil {
			return nil, err
		}
		keys := make([]string, len(hits))
		for i, h := range hits {
			keys[i] = h.key()
			if _, ok := found[keys[i]]; !ok {
				found[keys[i]] = h
			}
		}
		lists = append(lists, fusion.List{Weight: weight, Keys: keys})
		return keys, nil
	}
	for _, q := range queries {
		pq := parseQuery(q, p.StopWords)
		if len(pq.terms) == 0 {
			continue
		}
		if _, err := run(pq.allMatch(), p.WeightAll); err != nil {
			return nil, err
		}
		keys, err := run(pq.identMatch(), p.WeightIdent)
		if err != nil {
			return nil, err
		}
		for _, k := range keys {
			identKeys[k] = true
		}
		if _, err := run(pq.anyMatch(p.IdentParts), p.WeightAny); err != nil {
			return nil, err
		}
	}
	keys := fusion.RRF(p.RRFK, lists...)
	if p.IdentFirst && len(identKeys) > 0 {
		sort.SliceStable(keys, func(i, j int) bool { return identKeys[keys[i]] && !identKeys[keys[j]] })
	}
	perDoc := map[string]int{}
	for _, k := range keys {
		if len(out) >= limit {
			break
		}
		h := found[k]
		if perDoc[h.Name] >= p.MaxHitsPerDocument {
			continue
		}
		perDoc[h.Name]++
		var excerpt string
		if err := r.db.QueryRowContext(ctx, qExcerpt, h.match, h.id).Scan(&excerpt); err != nil {
			return nil, fmt.Errorf("Suche: Auszug: %w", err)
		}
		h.Excerpt = strings.Join(strings.Fields(excerpt), " ")
		out = append(out, h)
	}
	return out, nil
}

// match fragt den Index mit einer Anfrage an FTS5 ab: höchstens depth
// Abschnitte nach Rang, je Abschnitt einmal.
func (r *Replica) match(ctx context.Context, query, match, collection, prefix, hi string, depth int) ([]Hit, error) {
	rows, err := r.db.QueryContext(ctx, query, match, collection, prefix, hi, depth)
	if err != nil {
		return nil, fmt.Errorf("Suche: %w", err)
	}
	defer rows.Close()
	var out []Hit
	for rows.Next() {
		h := Hit{match: match}
		var headings string
		if err := rows.Scan(&h.id, &h.Name, &h.Anchor, &h.Heading, &headings, &h.Title, &h.Description); err != nil {
			return nil, fmt.Errorf("Suche: %w", err)
		}
		if err := json.Unmarshal([]byte(headings), &h.Headings); err != nil {
			return nil, fmt.Errorf("Suche: Überschriften von %s: %w", h.Name, err)
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
