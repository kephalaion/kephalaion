package replica

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/kephalaion/kephalaion/internal/fusion"
)

// Suche im Volltextindex über docs/ (Task 033, Task 046, index.go): FTS5 mit
// bm25(), Teilanfragen je Formulierung (query.go), zusammengeführt per
// gewichteter RRF (internal/fusion); Gewichte und Parameter nach Messung
// (docs/indizierung.md, „Suche messen“).

// MaxQueryWords begrenzt die Wörter einer Anfrage; der Rest fällt weg.
const MaxQueryWords = 32

// SearchParams sind die freien Parameter der Suche. Werkzeug und
// Messprogramm (tools/searcheval) gehen denselben Weg; die Standardwerte
// (DefaultSearchParams) sind die gemessenen. Die JSON-Namen sind die des
// Messprogramms (-params).
type SearchParams struct {
	// Weights sind die Gewichte der Spalten von sections_fts in bm25().
	Weights ColumnWeights `json:"weights"`
	// LeadDoc und OtherDoc sind die Faktoren, mit denen die Felder des
	// Dokuments (title, questions, description, hints) in den Rang eines
	// Abschnitts eingehen: beim ersten Abschnitt LeadDoc, sonst OtherDoc.
	// So heben sie nicht jeden Abschnitt eines Dokuments gleich.
	LeadDoc  float64 `json:"lead_doc"`
	OtherDoc float64 `json:"other_doc"`
	// MaxHitsPerDocument ist, wie viele Abschnitte eines Dokuments eine
	// Liste höchstens trägt.
	MaxHitsPerDocument int `json:"max_hits_per_document"`
	// NearBest und NearBestMax sind der zweite Durchgang der Auswahl (Task
	// 052): Über MaxHitsPerDocument hinaus nimmt die Liste noch bis zu
	// NearBestMax weitere Abschnitte eines Dokuments, deren Wert in der
	// Fusion mindestens NearBest mal so hoch ist wie der seines besten
	// Abschnitts; sie stehen an ihrem Platz in der Fusion. NearBest 0 schaltet
	// den zweiten Durchgang ab.
	NearBest    float64 `json:"near_best"`
	NearBestMax int     `json:"near_best_max"`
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
	// IdentForms: Ein Bezeichner trifft auch seine Formen in der Spalte
	// idents (zusammengeschrieben, Teilwörter von camelCase).
	IdentForms bool `json:"ident_forms"`
	// IdentFirst: Treffer der Bezeichner-Anfrage stehen vor allen anderen.
	IdentFirst bool `json:"ident_first"`
	// RRFK ist k der Reciprocal Rank Fusion.
	RRFK float64 `json:"rrf_k"`
	// Depth ist, wie viele Abschnitte je Teilanfrage in die Fusion gehen.
	Depth int `json:"depth"`
	// FirstQuery ist der Faktor der ersten Formulierung, wenn es mehrere
	// gibt; die übrigen zählen mit 1.
	FirstQuery float64 `json:"first_query"`
}

// ColumnWeights sind die Gewichte der Spalten von sections_fts.
type ColumnWeights struct {
	Title       float64 `json:"title"`
	Headings    float64 `json:"headings"`
	Questions   float64 `json:"questions"`
	Description float64 `json:"description"`
	Hints       float64 `json:"hints"`
	Body        float64 `json:"body"`
	Heading     float64 `json:"heading"`
	Idents      float64 `json:"idents"`
	// Code ist das Gewicht der Listen „Code:“ (Task 052); gleich Body
	// rechnet bm25 wie vor der eigenen Spalte, als stünden sie im Text.
	Code float64 `json:"code"`
}

// DefaultSearchParams liefert die Standardwerte der Suche, gewählt am
// Goldset auf dem Dev-Split (docs/indizierung.md, „Suche messen“): die eigene
// Überschrift, Titel und questions hoch, die Überschriften darüber und
// description niedrig, der Text halb; die Felder des Dokuments zählen in
// jedem Abschnitt halb; ein Abschnitt je Dokument; alle Begriffe zugleich
// vor irgendeinem.
func DefaultSearchParams() SearchParams {
	return SearchParams{
		Weights: ColumnWeights{Title: 8, Headings: 1, Questions: 8, Description: 1, Hints: 3, Body: 0.5, Heading: 8,
			Idents: 0, Code: 0.5},
		LeadDoc:            0.5,
		OtherDoc:           0.5,
		MaxHitsPerDocument: 1,
		NearBest:           0,
		NearBestMax:        1,
		StopWords:          true,
		WeightAll:          1,
		WeightAny:          0.5,
		WeightIdent:        1,
		IdentParts:         true,
		IdentForms:         true,
		RRFK:               1,
		Depth:              50,
		FirstQuery:         3,
	}
}

// searchSQL ist die Anfrage an den Index mit den Gewichten aus p: der Rang
// des Abschnitts aus seinen eigenen Spalten, dazu der Rang aus den Feldern
// des Dokuments mit LeadDoc beim ersten Abschnitt, sonst OtherDoc. bm25()
// ist negativ, kleiner ist besser.
func searchSQL(p SearchParams) string {
	w := p.Weights
	return fmt.Sprintf(`SELECT s.id, s.name, s.anchor, s.heading, s.headings, s.title, s.description
	FROM sections_fts JOIN sections s ON s.id = sections_fts.rowid
	WHERE sections_fts MATCH ? AND s.collection = ? AND s.name >= ? AND s.name < ?
	ORDER BY bm25(sections_fts, 0, %g, 0, 0, 0, %g, %g, %g, %g)
		+ (CASE WHEN s.ord = 0 THEN %g ELSE %g END) * bm25(sections_fts, %g, 0, %g, %g, %g, 0, 0, 0, 0), s.name, s.ord
	LIMIT ?`, w.Headings, w.Body, w.Heading, w.Idents, w.Code, p.LeadDoc, p.OtherDoc, w.Title, w.Questions,
		w.Description, w.Hints)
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
	// Text ist der Abschnitt, wie read mit section ihn liefert, nur bei den
	// ersten Treffern (AttachText); Truncated sagt, dass er an einer
	// Zeilengrenze gekürzt ist.
	Text      string
	Truncated bool
	// id und match: die Zeile im Index und die Anfrage, die sie fand — für
	// den Auszug.
	id    int64
	match string
}

func (h Hit) key() string { return h.Name + "#" + h.Anchor }

// Search sucht in den Abschnitten einer Collection unter prefix (ein
// Verzeichnis mit '/' am Ende, mindestens docs/) nach den Formulierungen
// queries: je Formulierung die Teilanfragen aus parseQuery, jede eine Liste
// nach bm25(), alle Listen aller Formulierungen zusammengeführt per
// gewichteter RRF (fusion.RRF), die erste Formulierung mit p.FirstQuery.
// Höchstens limit Treffer, von einem Dokument höchstens p.MaxHitsPerDocument
// und dazu im zweiten Durchgang bis zu p.NearBestMax Abschnitte nahe an
// seinem besten (p.NearBest, Wert in der Fusion). Formulierungen ohne Wort
// zählen nicht.
//
// extra sind weitere Listen in derselben Fusion, etwa die der semantischen
// Suche (Task 048): Schlüssel name#anchor nach Rang, mit eigenem Gewicht.
// Sie gehen vor dem Vorrang der Bezeichner und vor MaxHitsPerDocument in die
// RRF; ein Abschnitt, den nur eine von ihnen fand, bekommt seine Felder aus
// dem Index, ein Schlüssel, den der Index unter prefix nicht kennt, fällt
// weg. Das Werkzeug search übergibt keine; ohne extra ist das Ergebnis
// dasselbe wie vorher.
func (r *Replica) Search(ctx context.Context, collection, prefix string, queries []string, limit int,
	p SearchParams, extra ...fusion.List) ([]Hit, error) {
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
	var parsed []parsedQuery
	for _, q := range queries {
		if pq := parseQuery(q, p.StopWords); len(pq.terms) > 0 {
			parsed = append(parsed, pq)
		}
	}
	for i, pq := range parsed {
		f := 1.0
		if i == 0 && len(parsed) > 1 {
			f = p.FirstQuery
		}
		if _, err := run(pq.allMatch(p.IdentForms), f*p.WeightAll); err != nil {
			return nil, err
		}
		keys, err := run(pq.identMatch(p.IdentForms), f*p.WeightIdent)
		if err != nil {
			return nil, err
		}
		for _, k := range keys {
			identKeys[k] = true
		}
		if _, err := run(pq.anyMatch(p.IdentParts, p.IdentForms), f*p.WeightAny); err != nil {
			return nil, err
		}
	}
	keys, score := fusion.RRFScores(p.RRFK, append(lists, extra...)...)
	if p.IdentFirst && len(identKeys) > 0 {
		sort.SliceStable(keys, func(i, j int) bool { return identKeys[keys[i]] && !identKeys[keys[j]] })
	}
	// Erster Durchgang: je Dokument die besten MaxHitsPerDocument Abschnitte,
	// in der Reihenfolge der Fusion; bestOf ist der Wert des besten. Zweiter
	// Durchgang, im selben Lauf: Ein weiterer Abschnitt nahe am besten seines
	// Dokuments bekommt seinen Platz, bis limit voll ist.
	perDoc, nearDoc := map[string]int{}, map[string]int{}
	bestOf := map[string]float64{}
	for _, k := range keys {
		if len(out) >= limit {
			break
		}
		h, ok := found[k]
		if !ok {
			var err error
			if h, ok, err = r.sectionHit(ctx, collection, prefix, hi, k); err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
		}
		if perDoc[h.Name] >= p.MaxHitsPerDocument {
			if p.NearBest <= 0 || nearDoc[h.Name] >= p.NearBestMax || score[k] < p.NearBest*bestOf[h.Name] {
				continue
			}
			nearDoc[h.Name]++
		} else if perDoc[h.Name] == 0 {
			bestOf[h.Name] = score[k]
		}
		perDoc[h.Name]++
		excerpt, err := r.excerpt(ctx, h)
		if err != nil {
			return nil, err
		}
		h.Excerpt = excerpt
		out = append(out, h)
	}
	return out, nil
}

// qSectionHit liest die Felder eines Abschnitts über seinen Schlüssel, unter
// einem Verzeichnis; bei zwei lebenden Zeilen desselben Namens die jüngste.
const qSectionHit = `SELECT s.id, s.name, s.anchor, s.heading, s.headings, s.title, s.description
	FROM sections s WHERE s.collection = ? AND s.name = ? AND s.anchor = ? AND s.name >= ? AND s.name < ?
	ORDER BY s.id DESC LIMIT 1`

// qBody ist der Text eines Abschnitts im Index, für den Auszug ohne Anfrage.
const qBody = `SELECT body FROM sections_fts WHERE rowid = ?`

// excerptWords ist die Länge eines Auszugs ohne Anfrage in Wörtern, so lang
// wie der von snippet().
const excerptWords = 24

// sectionHit liest den Treffer zu einem Schlüssel name#anchor aus dem Index,
// für einen Abschnitt, den nur eine weitere Liste fand; ok ist false, wenn
// der Index ihn unter prefix nicht kennt.
func (r *Replica) sectionHit(ctx context.Context, collection, prefix, hi, key string) (Hit, bool, error) {
	i := strings.LastIndexByte(key, '#')
	if i < 0 {
		return Hit{}, false, nil
	}
	h := Hit{}
	var headings string
	err := r.db.QueryRowContext(ctx, qSectionHit, collection, key[:i], key[i+1:], prefix, hi).Scan(&h.id, &h.Name,
		&h.Anchor, &h.Heading, &headings, &h.Title, &h.Description)
	if errors.Is(err, sql.ErrNoRows) {
		return Hit{}, false, nil
	}
	if err != nil {
		return Hit{}, false, fmt.Errorf("Suche: %w", err)
	}
	if err := json.Unmarshal([]byte(headings), &h.Headings); err != nil {
		return Hit{}, false, fmt.Errorf("Suche: Überschriften von %s: %w", h.Name, err)
	}
	return h, true, nil
}

// excerpt ist der Auszug eines Treffers: zur Anfrage, die ihn fand, sonst
// der Anfang seines Textes.
func (r *Replica) excerpt(ctx context.Context, h Hit) (string, error) {
	if h.match != "" {
		var excerpt string
		if err := r.db.QueryRowContext(ctx, qExcerpt, h.match, h.id).Scan(&excerpt); err != nil {
			return "", fmt.Errorf("Suche: Auszug: %w", err)
		}
		return strings.Join(strings.Fields(excerpt), " "), nil
	}
	var body string
	if err := r.db.QueryRowContext(ctx, qBody, h.id).Scan(&body); err != nil {
		return "", fmt.Errorf("Suche: Auszug: %w", err)
	}
	words := strings.Fields(body)
	if len(words) > excerptWords {
		return strings.Join(words[:excerptWords], " ") + "…", nil
	}
	return strings.Join(words, " "), nil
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
