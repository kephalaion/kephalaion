//go:build searcheval

package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kephalaion/kephalaion/internal/node/replica"
)

// Zählung mit Nachbarn und Länge der Antwort (Task 053): Gewinnt ein
// Nachbarabschnitt des Gold-Abschnitts den Platz seines Dokuments, verfehlt
// die strenge Zählung den Fall. Mit also nennt der Treffer den Gold-Abschnitt,
// die Zählung mit Nachbarn trifft auf seinem Rang, die Rangfolge bleibt, und
// die Antwort wird um die Nennung länger.
func TestNeighborsAndAnswerBytes(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "r.db")
	r, err := replica.Create(ctx, path, "h", "e")
	if err != nil {
		t.Fatal(err)
	}
	r.Close()
	if err := writeDocs(ctx, path, "doku", map[string]string{
		"docs/fruit.md": "# Apricot harvest\n\nThe apricot harvest starts early.\n\n# Storage\n\nStore the apricot harvest cool.\n",
		"docs/other.md": "# Pear\n\nNothing about the matter.\n",
	}); err != nil {
		t.Fatal(err)
	}
	if r, err = replica.Open(ctx, path); err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	cases := []goldCase{{ID: "g1", Lang: "en", Question: "apricot harvest",
		Gold: []gold{{Doc: "docs/fruit.md", Anchor: "storage", Grade: 2}}}}
	e := evaluator{r: r, cfg: config{collection: "doku", prefix: "docs/", limit: 10, split: "all",
		textHits: replica.DefaultTextHits, maxTokens: replica.DefaultMaxTokens}, cases: cases, split: splits(cases)}
	p := defaultParams()
	p.Also = 0
	off, err := e.evaluate(ctx, p)
	if err != nil || len(off) != 1 {
		t.Fatalf("%+v %v", off, err)
	}
	if x := off[0]; x.FirstRank != 0 || x.FirstRankN != 0 || x.AnswerBytes == 0 || len(x.Top) != 1 {
		t.Fatalf("ohne also: %+v", x)
	}
	p.Also, p.AlsoMax = 0.01, 1
	on, err := e.evaluate(ctx, p)
	if err != nil || len(on) != 1 {
		t.Fatalf("%+v %v", on, err)
	}
	x := on[0]
	if x.FirstRank != 0 || x.FirstRankN != 1 || strings.Join(x.Top, " ") != strings.Join(off[0].Top, " ") {
		t.Errorf("mit also: %+v", x)
	}
	if want := off[0].AnswerBytes + len(`,"also":[{"heading":"Storage","anchor":"storage"}]`); x.AnswerBytes != want {
		t.Errorf("Länge der Antwort %d, erwartet %d", x.AnswerBytes, want)
	}
	if n := withNeighbors(on); n[0].FirstRank != 1 || on[0].FirstRank != 0 {
		t.Errorf("withNeighbors: %+v, Quelle %+v", n[0], on[0])
	}
	// Ein Ergebnis ohne das Feld (Lauf vor Task 053) bleibt.
	if n := withNeighbors([]result{{FirstRank: 3}}); n[0].FirstRank != 3 {
		t.Errorf("ohne first_rank_n: %+v", n[0])
	}
	var buf bytes.Buffer
	answerSummary(&buf, on, off)
	if s := buf.String(); !strings.Contains(s, "über 1 Antworten") || !strings.Contains(s, "Verhältnis 1.") {
		t.Errorf("answerSummary: %q", s)
	}
	// Ohne Treffer die Antwort mit dem Hinweis.
	if n, err := answerBytes("doku", nil); err != nil || n < len(`{"results":[],"hint":""}`) {
		t.Errorf("ohne Treffer: %d %v", n, err)
	}
}
