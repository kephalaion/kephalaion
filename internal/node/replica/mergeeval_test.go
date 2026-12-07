//go:build mergeeval

package replica

// Messung des Zusammenlegens von sections_fts an einer Kopie einer Replica
// (Task 051, docs/indizierung.md, „Zusammenlegen messen“): Zeit fester
// Anfragen, Zahl der Segmente, Top 10, und nachgespielte Abgleiche über
// apply, ohne Hub. Hinter dem Build-Tag mergeeval, damit make check es nicht
// sieht; die Kopie liegt nie im Repo, nur unter /tmp/kephalaion-searcheval/.
//
//	MERGEEVAL_DB=/tmp/kephalaion-searcheval/run.db MERGEEVAL_STEP=measure \
//	  go test -tags mergeeval -run TestMergeEval -v -timeout 0 ./internal/node/replica
//
// Schritte (MERGEEVAL_STEP):
//   - measure: Segmente, Datenblöcke, Zeit der Anfragen (MERGEEVAL_ROUNDS
//     Durchgänge, gezählt der schnellste), die Top 10 je Anfrage nach
//     MERGEEVAL_OUT (JSON).
//   - optimize: FTS5 optimize, mit Dauer.
//   - full: tidyIndex, wie der Node es nach dem Abgleich ruft; über der
//     Schwelle das volle Zusammenlegen, mit Dauer.
//   - replay: MERGEEVAL_SYNCS Abgleiche, jeder schreibt MERGEEVAL_DOCS
//     Dokumente unter docs/ der Collection MERGEEVAL_REPLAY (reihum, nach
//     Name) mit höherer Revision in einer Seite über apply, danach das
//     Verfahren MERGEEVAL_METHOD; je Abgleich die Zeit von apply und die des
//     Verfahrens (Zusatzzeit).
//
// Die Anfragen kommen aus dem Goldset in der Kopie (MERGEEVAL_GOLD,
// collection:name): je Fall die Frage allein und, wenn es sie gibt, die
// Agentenanfrage zusammen mit der Frage; gesucht wird in MERGEEVAL_COLLECTION
// unter docs/, höchstens 10 Treffer.

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kephalaion/kephalaion/internal/contract"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(t *testing.T, key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		t.Fatalf("%s: %v", key, err)
	}
	return n
}

func TestMergeEval(t *testing.T) {
	path := os.Getenv("MERGEEVAL_DB")
	if !strings.HasPrefix(path, "/tmp/kephalaion-searcheval/") {
		t.Fatal("MERGEEVAL_DB muss unter /tmp/kephalaion-searcheval/ liegen")
	}
	ctx := context.Background()
	r, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	switch step := envOr("MERGEEVAL_STEP", "measure"); step {
	case "measure":
		evalMeasure(t, ctx, r)
	case "optimize":
		start := time.Now()
		if _, err := r.db.ExecContext(ctx, qIndexOptimize); err != nil {
			t.Fatal(err)
		}
		fmt.Printf("optimize %v\n", time.Since(start).Round(time.Millisecond))
		evalSegments(t, ctx, r)
	case "full":
		start := time.Now()
		merged, err := r.tidyIndex(ctx)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Printf("tidyIndex %v, zusammengelegt %v\n", time.Since(start).Round(time.Millisecond), merged)
		evalSegments(t, ctx, r)
	case "replay":
		evalReplay(t, ctx, r)
	default:
		t.Fatalf("MERGEEVAL_STEP %q unbekannt", step)
	}
}

func evalSegments(t *testing.T, ctx context.Context, r *Replica) (segs, blocks int) {
	t.Helper()
	segs, err := indexSegments(ctx, r.db)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sections_fts_data`).Scan(&blocks); err != nil {
		t.Fatal(err)
	}
	fmt.Printf("Segmente %d, Datenblöcke %d\n", segs, blocks)
	return segs, blocks
}

// evalQueries liest die Anfragen aus dem Goldset der Kopie.
func evalQueries(t *testing.T, ctx context.Context, r *Replica) [][]string {
	t.Helper()
	gold := envOr("MERGEEVAL_GOLD", "kephalaion-dev:results/2026-12-01-goldset-omni/goldset.jsonl")
	coll, name, ok := strings.Cut(gold, ":")
	if !ok {
		t.Fatal("MERGEEVAL_GOLD: collection:name")
	}
	d, err := r.Document(ctx, coll, name)
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	sc := bufio.NewScanner(strings.NewReader(*d.Content))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var c struct {
			Question   string  `json:"question"`
			AgentQuery *string `json:"agent_query"`
		}
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		out = append(out, []string{c.Question})
		if c.AgentQuery != nil && *c.AgentQuery != "" {
			out = append(out, []string{*c.AgentQuery, c.Question})
		}
	}
	return out
}

func evalMeasure(t *testing.T, ctx context.Context, r *Replica) {
	evalSegments(t, ctx, r)
	queries := evalQueries(t, ctx, r)
	coll := envOr("MERGEEVAL_COLLECTION", "omni")
	rounds := envInt(t, "MERGEEVAL_ROUNDS", 3)
	var best time.Duration
	var tops [][]string
	for i := 0; i < rounds; i++ {
		tops = tops[:0]
		start := time.Now()
		for _, q := range queries {
			hits, err := r.Search(ctx, coll, "docs/", q, 10, DefaultSearchParams())
			if err != nil {
				t.Fatal(err)
			}
			keys := make([]string, len(hits))
			for j, h := range hits {
				keys[j] = h.key()
			}
			tops = append(tops, keys)
		}
		if d := time.Since(start); i == 0 || d < best {
			best = d
		}
	}
	fmt.Printf("%d Anfragen, schnellster von %d Durchgängen %v\n", len(queries), rounds, best.Round(time.Millisecond))
	if out := os.Getenv("MERGEEVAL_OUT"); out != "" {
		b, err := json.Marshal(tops)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(out, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// evalMethod ist ein Verfahren nach einem Abgleich mit Änderungen; die
// Einstellungen der Tabelle setzt evalSetup einmal vorher.
func evalMethod(ctx context.Context, r *Replica, method string) error {
	name, arg, _ := strings.Cut(method, ":")
	n, _ := strconv.Atoi(arg)
	switch name {
	case "none", "automerge", "crisismerge", "securedelete":
		return nil
	case "optimize":
		_, err := r.db.ExecContext(ctx, qIndexOptimize)
		return err
	case "merge":
		// Eine begrenzte Runde: n Seiten (negativ: über die Ebenen hinweg).
		_, err := r.db.ExecContext(ctx, `INSERT INTO sections_fts(sections_fts, rank) VALUES('merge', ?)`, n)
		return err
	case "node":
		// Das Verfahren des Nodes (tidyIndex).
		_, err := r.tidyIndex(ctx)
		return err
	case "threshold":
		segs, err := indexSegments(ctx, r.db)
		if err != nil || segs <= n {
			return err
		}
		_, err = r.db.ExecContext(ctx, qIndexOptimize)
		return err
	}
	return fmt.Errorf("Verfahren %q unbekannt", method)
}

func evalSetup(ctx context.Context, r *Replica, method string) error {
	name, arg, _ := strings.Cut(method, ":")
	switch name {
	case "automerge", "crisismerge":
		n, _ := strconv.Atoi(arg)
		_, err := r.db.ExecContext(ctx, `INSERT INTO sections_fts(sections_fts, rank) VALUES(?, ?)`, name, n)
		return err
	case "securedelete":
		_, err := r.db.ExecContext(ctx, `INSERT INTO sections_fts(sections_fts, rank) VALUES('secure-delete', 1)`)
		return err
	}
	return nil
}

func evalReplay(t *testing.T, ctx context.Context, r *Replica) {
	coll := envOr("MERGEEVAL_REPLAY", "omni")
	syncs := envInt(t, "MERGEEVAL_SYNCS", 20)
	perSync := envInt(t, "MERGEEVAL_DOCS", 21)
	method := envOr("MERGEEVAL_METHOD", "none")
	if err := evalSetup(ctx, r, method); err != nil {
		t.Fatal(err)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT `+documentColumns+` FROM documents
		WHERE collection = ? AND deleted = 0 AND name >= 'docs/' AND name < 'docs0' ORDER BY name`, coll)
	if err != nil {
		t.Fatal(err)
	}
	var docs []contract.Row
	for rows.Next() {
		d, err := scanDocument(rows)
		if err != nil {
			t.Fatal(err)
		}
		if indexable(d) {
			docs = append(docs, d)
		}
	}
	rows.Close()
	var rev int64
	if err := r.db.QueryRowContext(ctx, `SELECT MAX(revision) FROM documents`).Scan(&rev); err != nil {
		t.Fatal(err)
	}
	orig := make([]string, len(docs))
	for i, d := range docs {
		orig[i] = *d.Content
	}
	writes := make([]int, len(docs))
	var applyT, extraT []time.Duration
	next := 0
	for s := 0; s < syncs; s++ {
		var p page
		for k := 0; k < perSync; k++ {
			i := next % len(docs)
			next++
			writes[i]++
			rev++
			d := docs[i]
			// Abwechselnd mit und ohne Zusatz am Ende: Jede Seite ändert
			// den Text, der Endstand hängt nur an der Zahl der Schreibvorgänge.
			c := orig[i]
			if writes[i]%2 == 1 {
				c += "\n\nRegenerated text, pass " + strconv.Itoa(writes[i]) + ".\n"
			}
			d.Content, d.Revision = &c, rev
			p.rows = append(p.rows, d)
		}
		start := time.Now()
		if _, err := r.apply(ctx, p); err != nil {
			t.Fatal(err)
		}
		mid := time.Now()
		if err := evalMethod(ctx, r, method); err != nil {
			t.Fatal(err)
		}
		applyT = append(applyT, mid.Sub(start))
		extraT = append(extraT, time.Since(mid))
	}
	fmt.Printf("Verfahren %s, %d Abgleiche zu je %d Dokumenten aus %d\n", method, syncs, perSync, len(docs))
	fmt.Printf("apply:     %s\n", durStats(applyT))
	fmt.Printf("Zusatzzeit: %s\n", durStats(extraT))
	evalSegments(t, ctx, r)
}

func durStats(ds []time.Duration) string {
	if len(ds) == 0 {
		return "-"
	}
	s := append([]time.Duration(nil), ds...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	var sum time.Duration
	for _, d := range s {
		sum += d
	}
	q := func(p float64) time.Duration { return s[int(p*float64(len(s)-1))].Round(100 * time.Microsecond) }
	return fmt.Sprintf("Median %v, p95 %v, Max %v, Summe %v", q(0.5), q(0.95), s[len(s)-1].Round(100*time.Microsecond),
		sum.Round(time.Millisecond))
}
