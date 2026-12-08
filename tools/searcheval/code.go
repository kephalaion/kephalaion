//go:build searcheval

package main

// Messung über Code (Task 049, docs/indizierung.md, „Suche messen“): Zu
// Fragen über ein Repo wird die richtige Code-Stelle gesucht, Gold ist Datei
// plus Symbol (Funktion, Methode, Klasse; ausnahmsweise der Modulkopf). Die
// Code-Stücke liefert codechunks.py als JSONL. Verglichen werden vier Wege:
//
//	A     search über die Code-Doku einer Collection, wie das Werkzeug
//	B     Volltext über die Code-Stücke: dieselbe Suche (replica.Search) über
//	      eine eigene Replica, in der jedes Stück ein Dokument ist
//	C     Vektoren über die Code-Stücke (vectors.go)
//	D-BC  B mit C in derselben RRF (Einstieg von replica.Search)
//	D-AC  A mit C: RRF über die Ausgabe von A und die Liste C, nur im
//	      Messprogramm — nicht wie ein künftiger Betrieb, denn replica.Search
//	      verwirft Schlüssel, die der Index nicht kennt
//
// Ein Abschnitt der Code-Doku trifft die Datei, wenn sein eigener Text ihren
// Pfad nennt, und das Symbol, wenn einer seiner Verweise datei:zeile im
// Symbol liegt oder er Datei und Symbol ausdrücklich nennt. Die Verweise
// bildet codechunks.py locate auf dem Stand ab, der zu generated der Doku
// galt (letzter Commit davor), und das Symbol geht über seinen Symbolpfad auf
// den gemessenen Stand.

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/kephalaion/kephalaion/internal/fusion"
	"github.com/kephalaion/kephalaion/internal/node/replica"
	"github.com/kephalaion/kephalaion/internal/sections"
	"github.com/kephalaion/kephalaion/internal/sqlitedb"
)

// codeChunk ist ein Code-Stück, eine Zeile der Ausgabe von codechunks.py.
type codeChunk struct {
	ID        string   `json:"id"`
	Path      string   `json:"path"`
	Symbol    string   `json:"symbol"`
	Start     int      `json:"start"`
	End       int      `json:"end"`
	Kind      string   `json:"kind"`
	Text      string   `json:"text"`
	Idents    []string `json:"idents"`
	Truncated bool     `json:"truncated"`
	// Targets sind bei einem Stück aus einer Zuordnung (etwa Begriffe der
	// Oberfläche → Code) die Code-Stellen, auf die es zeigt. Ein solches
	// Stück ist nie selbst Gold: Es trifft wie ein Verweis der Doku die
	// Datei bzw. das Symbol seiner Ziele; ohne Ziele trifft es nichts.
	Targets []codeGold `json:"targets,omitempty"`
}

// mappedKind ist die Art eines Stücks aus einer Zuordnung (Targets).
const mappedKind = "mapped"

// moduleSymbol ist das Symbol des Modulkopfs.
const moduleSymbol = "<module>"

// codeGold ist eine richtige Code-Stelle.
type codeGold struct {
	Path   string `json:"path"`
	Symbol string `json:"symbol"`
}

func (g codeGold) id() string { return g.Path + "::" + g.Symbol }

// codeCase ist ein Fall des Goldsets über Code.
type codeCase struct {
	ID       string     `json:"id"`
	Group    string     `json:"group"`  // inhalt, bezeichner, oberflaeche
	Origin   string     `json:"origin"` // verlauf, doku, selbst
	Lang     string     `json:"lang"`
	Question string     `json:"question"`
	Gold     []codeGold `json:"gold"`
	Flags    []string   `json:"flags,omitempty"`
	// Split ist dev oder test, fest im Goldset; leer: codeSplits.
	Split string `json:"split,omitempty"`
}

// Die Gruppen der Fälle.
var codeGroups = []string{"inhalt", "bezeichner", "oberflaeche"}

// Die Wege.
const (
	wayA   = "A"
	wayB   = "B"
	wayC   = "C"
	wayDBC = "D-BC"
	wayDAC = "D-AC"
)

// codeParams sind die freien Parameter der Messung über Code (-code-params).
type codeParams struct {
	// DocSearch sind die Parameter der Suche für A über die Code-Doku
	// (Standard: wie das Werkzeug search), Search die für B (und D-BC).
	DocSearch replica.SearchParams `json:"doc_search"`
	Search    replica.SearchParams `json:"search"`
	// WeightVector und VectorDepth: die Vektorliste in D-BC.
	WeightVector float64 `json:"weight_vector"`
	VectorDepth  int     `json:"vector_depth"`
	// ACWeightA, ACWeightC, ACDepth, ACRRFK: die RRF von D-AC über die
	// Ausgabe von A (ACDepth Treffer) und die Liste C (ACDepth Stücke).
	ACWeightA float64 `json:"ac_weight_a"`
	ACWeightC float64 `json:"ac_weight_c"`
	ACDepth   int     `json:"ac_depth"`
	ACRRFK    float64 `json:"ac_rrf_k"`
}

// defaultCodeParams sind die Startwerte: die Suche über die Doku wie das
// Werkzeug, die Vektorliste wie in Task 048 gestartet, A und C gleich
// gewichtet. Die Suche über die Code-Stücke (Weg B) bleibt bei den Werten,
// mit denen sie seit Task 049 gemessen ist: Die Standardwerte aus Task 053
// (doc_fields document, also) sind an der Doku gewählt; auf dem Index der
// Code-Stücke kostet die Dokumentzeile Treffer (Hit@5 Symbol 23 → 21 von 45).
func defaultCodeParams() codeParams {
	chunks := replica.DefaultSearchParams()
	chunks.DocFields, chunks.Also = replica.DocFieldsSection, 0
	return codeParams{DocSearch: replica.DefaultSearchParams(), Search: chunks, WeightVector: 1,
		VectorDepth: 50, ACWeightA: 1, ACWeightC: 1, ACDepth: 50, ACRRFK: 1}
}

// codeConfig sind die Angaben der Messung über Code.
type codeConfig struct {
	chunks, gold, codeDB, repo, rev, chunker, params, pool, out string
	// docVariant ist ein Verzeichnis mit Dokumenten, die in einer Kopie
	// von db die gleichnamigen unter prefix ersetzen (Varianten der Doku).
	docVariant                    string
	db, collection, prefix, split string
	limit                         int
	embed                         embedConfig
	embedTiming                   bool
}

// readJSONL liest eine JSONL-Datei Zeile für Zeile in fn.
func readJSONL(path string, fn func([]byte) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		if err := fn(sc.Bytes()); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	return sc.Err()
}

// loadChunks liest die Stücke; eine id darf nur einmal vorkommen, sonst
// behielte byID nur das letzte Stück und B und C führten es doppelt.
func loadChunks(path string) ([]codeChunk, error) {
	var out []codeChunk
	seen := map[string]bool{}
	err := readJSONL(path, func(b []byte) error {
		var c codeChunk
		if err := json.Unmarshal(b, &c); err != nil {
			return err
		}
		if seen[c.ID] {
			return fmt.Errorf("Stück-id %q doppelt", c.ID)
		}
		seen[c.ID] = true
		out = append(out, c)
		return nil
	})
	return out, err
}

func loadCodeGold(path string) ([]codeCase, error) {
	var out []codeCase
	err := readJSONL(path, func(b []byte) error {
		var c codeCase
		if err := strictUnmarshal(b, &c); err != nil {
			return err
		}
		out = append(out, c)
		return nil
	})
	return out, err
}

// codeSplits ordnet jedem Fall dev oder test zu: ein Split im Goldset gilt,
// sonst je Gruppe und Herkunft nach einem Hash der id sortiert, die ersten
// 60 % dev — geschichtet, fest, nur die id zählt.
func codeSplits(cases []codeCase) map[string]string {
	out := map[string]string{}
	strata := map[string][]string{}
	for _, c := range cases {
		if c.Split != "" {
			out[c.ID] = c.Split
			continue
		}
		k := c.Group + "/" + c.Origin
		strata[k] = append(strata[k], c.ID)
	}
	h := func(id string) uint32 {
		f := fnv.New32a()
		f.Write([]byte(id))
		return f.Sum32()
	}
	for _, ids := range strata {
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

// codeDocName ist der Name des Dokuments für das i-te Stück in der Replica
// von B.
func codeDocName(i int) string { return fmt.Sprintf("docs/c/%05d.md", i) }

// codeCollection ist die Collection der Replica von B.
const codeCollection = "code"

// codeMarkdown ist ein Stück als Dokument: der Pfad als Titel, der
// Symbolpfad als Überschrift, der Code in einem Zaun, der im Code nicht
// vorkommt — so zerlegt sections es in genau einen Abschnitt, und die
// Bezeichner aus Überschrift und Code kommen wie bei der Doku in die Spalte
// idents.
func codeMarkdown(c codeChunk) string {
	body := c.Text
	if _, rest, ok := strings.Cut(body, "\n\n"); ok {
		body = rest
	}
	longest := 0
	for _, line := range strings.Split(body, "\n") {
		t := strings.TrimLeft(line, " ")
		n := 0
		for n < len(t) && t[n] == '~' {
			n++
		}
		longest = max(longest, n)
	}
	fence := strings.Repeat("~", max(3, longest+1))
	heading := c.Symbol
	return fmt.Sprintf("---\ntitle: %q\n---\n\n# %s\n\n%spython\n%s\n%s\n", c.Path, heading, fence, body, fence)
}

// writeDocs schreibt Dokumente in eine Replica-Datei und baut ihren Index
// neu, wie es der Node nach einem Wechsel der Fassung täte: Zeilen in
// documents (je Name ersetzt), Fassung in db_info zurück, EnsureIndex. Für
// die Replica von B und für die Varianten der Doku in einer Kopie.
func writeDocs(ctx context.Context, path, collection string, docs map[string]string) error {
	db, err := sqlitedb.Open(ctx, path)
	if err != nil {
		return err
	}
	err = func() error {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		now := time.Now().UnixMilli()
		names := make([]string, 0, len(docs))
		for n := range docs {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			if _, err := tx.ExecContext(ctx, `DELETE FROM documents WHERE collection = ? AND name = ?`, collection,
				n); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO documents (id, collection, name, content, meta, deleted,
				revision, created_at, created_by, updated_at, updated_by) VALUES (?, ?, ?, ?, NULL, 0, 1, ?, 'searcheval',
				?, 'searcheval')`, "searcheval:"+collection+":"+n, collection, n, docs[n], now, now); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM db_info WHERE key = ?`, replica.KeySectionsVersion); err != nil {
			return err
		}
		return tx.Commit()
	}()
	if cerr := db.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("Dokumente in %s schreiben: %w", path, err)
	}
	r, err := replica.Open(ctx, path)
	if err != nil {
		return err
	}
	defer r.Close()
	return r.EnsureIndex(ctx)
}

// applyDocVariant kopiert die Replica db nach <dir>.db und ersetzt dort die
// Dokumente unter prefix durch die Markdown-Dateien aus dir (gleicher Name
// ersetzt, neuer Name kommt hinzu), dann baut sie den Index wie der Node neu
// (writeDocs). So misst A eine Variante der Doku mit der Statistik der ganzen
// Kopie, ohne Binary und Hub. Liefert den Pfad der Kopie.
func applyDocVariant(ctx context.Context, db, collection, prefix, dir string) (string, error) {
	dir = filepath.Clean(dir)
	if !strings.HasPrefix(dir, "/tmp/") {
		return "", fmt.Errorf("-code-doc-variant %s: nur unter /tmp", dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	docs := map[string]string{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return "", err
		}
		docs[strings.TrimSuffix(prefix, "/")+"/"+e.Name()] = string(b)
	}
	if len(docs) == 0 {
		return "", fmt.Errorf("-code-doc-variant %s: keine Markdown-Dateien", dir)
	}
	dst := dir + ".db"
	if err := replica.Remove(dst); err != nil {
		return "", err
	}
	if err := copyFile(db, dst); err != nil {
		return "", err
	}
	if err := writeDocs(ctx, dst, collection, docs); err != nil {
		return "", err
	}
	return dst, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// codeIndex ist die Replica von B mit der Zuordnung zwischen Schlüsseln und
// Stücken.
type codeIndex struct {
	r       *replica.Replica
	keyOf   map[string]string // Stück-id → Schlüssel name#anchor
	chunkOf map[string]string // Dokumentname → Stück-id
}

// buildCodeIndex legt die Replica von B neu an (eine vorhandene Datei wird
// ersetzt) und schreibt je Stück ein Dokument.
func buildCodeIndex(ctx context.Context, path string, chunks []codeChunk) (*codeIndex, error) {
	if err := replica.Remove(path); err != nil {
		return nil, err
	}
	r, err := replica.Create(ctx, path, "searcheval", "searcheval")
	if err != nil {
		return nil, err
	}
	_ = r.Close()
	docs := make(map[string]string, len(chunks))
	ci := &codeIndex{keyOf: map[string]string{}, chunkOf: map[string]string{}}
	for i, c := range chunks {
		n := codeDocName(i)
		md := codeMarkdown(c)
		docs[n] = md
		ci.chunkOf[n] = c.ID
		for _, s := range sections.Parse(n, md).Sections {
			if s.Heading != "" {
				ci.keyOf[c.ID] = n + "#" + s.Anchor
			}
		}
	}
	if err := writeDocs(ctx, path, codeCollection, docs); err != nil {
		return nil, err
	}
	if ci.r, err = replica.Open(ctx, path); err != nil {
		return nil, err
	}
	return ci, nil
}

// refPattern findet Verweise datei.py:zeile (auch datei.py:zeile-zeile; es
// zählt die erste Zeile).
var refPattern = regexp.MustCompile(`([A-Za-z0-9_][A-Za-z0-9_./-]*\.py):(\d+)`)

// docRef ist ein Verweis in einem Abschnitt der Code-Doku.
type docRef struct {
	Path string
	Line int
}

// docSection ist ein Abschnitt der Code-Doku mit dem, was er nennt.
type docSection struct {
	key, doc, heading, text string
	refs                    []docRef
	// chunks sind die Stücke, auf die seine Verweise zeigen, auf dem
	// gemessenen Stand.
	chunks map[string]bool
}

// keyPlacesHeading ist die Überschrift, unter der die Code-Doku ihre
// Verweise sammelt.
const keyPlacesHeading = "Key places in the code"

// codeDoc ist die Code-Doku: alle Abschnitte unter dem Pfad und der Stand,
// zu dem jedes Dokument erzeugt wurde.
type codeDoc struct {
	sections  map[string]*docSection
	generated map[string]string // Dokument → generated.at
	// stats zählt die Abbildung der Verweise.
	stats refStats
}

type refStats struct {
	Refs, NotPy, Unresolved, ModuleLevel, MissingAtRev, Mapped int
	ByRev                                                      map[string]int
}

var generatedAt = regexp.MustCompile(`(?m)^generated:.*\bat:\s*["']?([0-9][0-9T:.+\-Z]+)`)

// loadCodeDoc liest die Abschnitte der Code-Doku aus der Replica-Kopie.
func loadCodeDoc(ctx context.Context, r *replica.Replica, collection, prefix string) (*codeDoc, error) {
	docs, err := r.Documents(ctx, collection, strings.TrimSuffix(prefix, "/"))
	if err != nil {
		return nil, err
	}
	cd := &codeDoc{sections: map[string]*docSection{}, generated: map[string]string{}}
	for _, d := range docs {
		if d.Content == nil || !strings.HasSuffix(d.Name, ".md") || strings.HasSuffix(d.Name, "/index.md") ||
			strings.HasSuffix(d.Name, "/README.md") {
			continue
		}
		if m := generatedAt.FindStringSubmatch(*d.Content); m != nil {
			cd.generated[d.Name] = m[1]
		}
		for _, s := range sections.Parse(d.Name, *d.Content).Sections {
			ds := &docSection{key: d.Name + "#" + s.Anchor, doc: d.Name, heading: s.Heading, text: s.Content,
				chunks: map[string]bool{}}
			for _, m := range refPattern.FindAllStringSubmatch(s.Content, -1) {
				var line int
				fmt.Sscan(m[2], &line)
				ds.refs = append(ds.refs, docRef{Path: m[1], Line: line})
			}
			cd.sections[ds.key] = ds
		}
	}
	return cd, nil
}

// resolveRefs bildet die Verweise auf Stücke des gemessenen Stands ab: je
// Dokument der letzte Commit vor generated (sonst rev), dort das umschließende
// Symbol (codechunks.py locate), dann dasselbe Symbol in chunks.
func (cd *codeDoc) resolveRefs(ctx context.Context, repo, rev, chunker string, chunks []codeChunk) error {
	// Bekannt ist ein Symbol über Pfad und Symbolpfad, nicht über die id:
	// Gleichnamige Definitionen einer Datei tragen eine Nummer in der id.
	known := map[string]bool{}
	for _, c := range chunks {
		known[codeGold{Path: c.Path, Symbol: c.Symbol}.id()] = true
	}
	revOf := map[string]string{}
	for doc, at := range cd.generated {
		out, err := exec.CommandContext(ctx, "git", "-C", repo, "rev-list", "-1", "--before="+at, rev).Output()
		if err != nil {
			return fmt.Errorf("git rev-list: %w", err)
		}
		if r := strings.TrimSpace(string(out)); r != "" {
			revOf[doc] = r
		}
	}
	type locReq struct {
		Rev  string `json:"rev"`
		Path string `json:"path"`
		Line int    `json:"line"`
	}
	var reqs []locReq
	var owners []*docSection
	cd.stats.ByRev = map[string]int{}
	keys := make([]string, 0, len(cd.sections))
	for k := range cd.sections {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		s := cd.sections[k]
		for _, ref := range s.refs {
			cd.stats.Refs++
			r := revOf[s.doc]
			if r == "" {
				r = rev
			}
			cd.stats.ByRev[r]++
			reqs = append(reqs, locReq{Rev: r, Path: ref.Path, Line: ref.Line})
			owners = append(owners, s)
		}
	}
	if len(reqs) == 0 {
		return nil
	}
	var in strings.Builder
	for _, q := range reqs {
		b, _ := json.Marshal(q)
		in.Write(b)
		in.WriteByte('\n')
	}
	cmd := exec.CommandContext(ctx, "python3", "-B", chunker, "locate", "--repo", repo)
	cmd.Stdin = strings.NewReader(in.String())
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("codechunks.py locate: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != len(reqs) {
		return fmt.Errorf("codechunks.py locate: %d Antworten auf %d Verweise", len(lines), len(reqs))
	}
	for i, l := range lines {
		var a struct {
			Path   string  `json:"path"`
			Symbol *string `json:"symbol"`
		}
		if err := json.Unmarshal([]byte(l), &a); err != nil {
			return err
		}
		switch {
		case a.Symbol == nil:
			cd.stats.Unresolved++
			continue
		case *a.Symbol == moduleSymbol:
			cd.stats.ModuleLevel++
		}
		id := a.Path + "::" + *a.Symbol
		if !known[id] {
			cd.stats.MissingAtRev++
			continue
		}
		cd.stats.Mapped++
		owners[i].chunks[id] = true
	}
	return nil
}

// namesPath sagt, ob ein Text den Pfad nennt: als ganzes Wort, nicht als
// Teil eines längeren Pfads.
func namesPath(text, path string) bool {
	for i := 0; ; {
		j := strings.Index(text[i:], path)
		if j < 0 {
			return false
		}
		j += i
		before := j == 0 || !isPathByte(text[j-1])
		end := j + len(path)
		after := end == len(text) || !isPathByte(text[end])
		if before && after {
			return true
		}
		i = j + 1
	}
}

func isPathByte(b byte) bool {
	return b == '/' || b == '_' || b == '-' || b == '.' || ('a' <= b && b <= 'z') || ('A' <= b && b <= 'Z') ||
		('0' <= b && b <= '9')
}

// namesSymbol sagt, ob ein Text das Symbol ausdrücklich nennt: path::symbol
// oder der Symbolpfad (Klasse.methode) als ganzes Wort, zusammen mit dem
// Pfad im selben Text. Den Modulkopf nennt kein Text ausdrücklich.
func namesSymbol(text string, g codeGold) bool {
	if g.Symbol == moduleSymbol {
		return false
	}
	if strings.Contains(text, g.id()) {
		return true
	}
	if !namesPath(text, g.Path) {
		return false
	}
	return namesWord(text, g.Symbol)
}

func namesWord(text, word string) bool {
	for i := 0; ; {
		j := strings.Index(text[i:], word)
		if j < 0 {
			return false
		}
		j += i
		end := j + len(word)
		isW := func(b byte) bool {
			return b == '_' || b == '.' || ('a' <= b && b <= 'z') || ('A' <= b && b <= 'Z') || ('0' <= b && b <= '9')
		}
		if (j == 0 || !isW(text[j-1])) && (end == len(text) || !isW(text[end])) {
			return true
		}
		i = j + 1
	}
}

// item ist ein Eintrag einer Trefferliste: ein Stück (code:id) oder ein
// Abschnitt der Doku (doc:name#anchor).
type item = string

func codeItem(id string) item { return "code:" + id }
func docItem(key string) item { return "doc:" + key }

// judge sagt, ob ein Eintrag eine Gold-Stelle auf Ebene Datei bzw. Symbol
// trifft, und ob ein Abschnitt sie nur als Sammelabschnitt der Verweise
// trifft.
type judge struct {
	chunks map[string]codeChunk
	doc    *codeDoc
}

func (j judge) hit(it item, g codeGold) (file, symbol, keyPlaces bool) {
	switch {
	case strings.HasPrefix(it, "code:"):
		c, ok := j.chunks[strings.TrimPrefix(it, "code:")]
		if !ok {
			return false, false, false
		}
		if c.Kind == mappedKind {
			for _, t := range c.Targets {
				file = file || t.Path == g.Path
				symbol = symbol || t.id() == g.id()
			}
			return file, symbol, false
		}
		return c.Path == g.Path, c.Path == g.Path && c.Symbol == g.Symbol, false
	case strings.HasPrefix(it, "doc:"):
		s := j.doc.sections[strings.TrimPrefix(it, "doc:")]
		if s == nil {
			return false, false, false
		}
		file = namesPath(s.text, g.Path)
		symbol = s.chunks[g.id()] || namesSymbol(s.text, g)
		return file, symbol, symbol && s.heading == keyPlacesHeading
	}
	return false, false, false
}

// codeResult ist das Ergebnis eines Falls auf einem Weg.
type codeResult struct {
	ID     string `json:"id"`
	Group  string `json:"group"`
	Origin string `json:"origin"`
	Split  string `json:"split"`
	Way    string `json:"way"`
	// FirstFile und FirstSymbol: Rang des ersten Treffers auf Ebene Datei
	// bzw. Symbol, 0 ohne Treffer.
	FirstFile   int     `json:"first_file"`
	FirstSymbol int     `json:"first_symbol"`
	RecallFile  float64 `json:"recall5_file"`
	RecallSym   float64 `json:"recall5_symbol"`
	// KeyPlaces: der erste Treffer auf Ebene Symbol unter den Top 5 kam
	// nur über den Sammelabschnitt der Verweise.
	KeyPlaces bool     `json:"key_places,omitempty"`
	Top       []string `json:"top"`
}

// score wertet eine Trefferliste gegen das Gold eines Falls.
func (j judge) score(c codeCase, way string, items []item) codeResult {
	res := codeResult{ID: c.ID, Group: c.Group, Origin: c.Origin, Way: way, Top: []string{}}
	files := map[string]bool{}
	for _, g := range c.Gold {
		files[g.Path] = true
	}
	foundFile, foundSym := map[string]bool{}, map[string]bool{}
	for i, it := range items {
		res.Top = append(res.Top, it)
		for _, g := range c.Gold {
			f, s, kp := j.hit(it, g)
			if f && res.FirstFile == 0 {
				res.FirstFile = i + 1
			}
			if s && res.FirstSymbol == 0 {
				res.FirstSymbol = i + 1
				res.KeyPlaces = kp && i < 5
			}
			if i < 5 {
				if f {
					foundFile[g.Path] = true
				}
				if s {
					foundSym[g.id()] = true
				}
			}
		}
	}
	if len(c.Gold) > 0 {
		res.RecallFile = float64(len(foundFile)) / float64(min(len(files), 5))
		res.RecallSym = float64(len(foundSym)) / float64(min(len(c.Gold), 5))
	}
	return res
}

// coverage sagt je Fall, ob die Code-Doku die Gold-Stelle irgendwo nennt:
// die Obergrenze von A.
func (j judge) coverage(c codeCase) (file, symbol bool) {
	for _, s := range j.doc.sections {
		for _, g := range c.Gold {
			f, sy, _ := j.hit(docItem(s.key), g)
			file = file || f
			symbol = symbol || sy
		}
	}
	return file, symbol
}

// codeEval hält alles, was die Wege brauchen.
type codeEval struct {
	cfg    codeConfig
	docR   *replica.Replica
	ci     *codeIndex
	chunks []codeChunk
	j      judge
	emb    *embedder
	vec    *vectorIndex
}

// lists liefert die Trefferlisten aller Wege zu einer Frage, je depth tief.
func (e *codeEval) lists(ctx context.Context, q string, p codeParams, depth int) (map[string][]item, error) {
	out := map[string][]item{}
	// A: wie das Werkzeug search über die Code-Doku.
	aHits, err := e.docR.Search(ctx, e.cfg.collection, e.cfg.prefix, []string{q}, max(depth, p.ACDepth), p.DocSearch)
	if err != nil {
		return nil, err
	}
	var aKeys []string
	for _, h := range aHits {
		aKeys = append(aKeys, docItem(h.Name+"#"+h.Anchor))
	}
	out[wayA] = aKeys[:min(depth, len(aKeys))]
	// B: dieselbe Suche über die Stücke.
	toItems := func(hits []replica.Hit) []item {
		var its []item
		for _, h := range hits {
			if id, ok := e.ci.chunkOf[h.Name]; ok {
				its = append(its, codeItem(id))
			}
		}
		return its
	}
	bHits, err := e.ci.r.Search(ctx, codeCollection, "docs/", []string{q}, depth, p.Search)
	if err != nil {
		return nil, err
	}
	out[wayB] = toItems(bHits)
	if e.vec == nil {
		return out, nil
	}
	v, err := e.emb.queryVector(ctx, q)
	if err != nil {
		return nil, err
	}
	cIDs := e.vec.search(v, max(depth, p.VectorDepth, p.ACDepth))
	var cItems []item
	for _, id := range cIDs {
		cItems = append(cItems, codeItem(id))
	}
	out[wayC] = cItems[:min(depth, len(cItems))]
	// D-BC: die Liste C über den Einstieg von replica.Search in dieselbe
	// RRF wie B.
	var cKeys []string
	for _, id := range cIDs[:min(p.VectorDepth, len(cIDs))] {
		cKeys = append(cKeys, e.ci.keyOf[id])
	}
	dHits, err := e.ci.r.Search(ctx, codeCollection, "docs/", []string{q}, depth, p.Search,
		fusion.List{Weight: p.WeightVector, Keys: cKeys})
	if err != nil {
		return nil, err
	}
	out[wayDBC] = toItems(dHits)
	// D-AC: RRF über die Ausgabe von A und die Liste C, nur hier.
	ac := fusion.RRF(p.ACRRFK,
		fusion.List{Weight: p.ACWeightA, Keys: aKeys[:min(p.ACDepth, len(aKeys))]},
		fusion.List{Weight: p.ACWeightC, Keys: cItems[:min(p.ACDepth, len(cItems))]})
	out[wayDAC] = ac[:min(depth, len(ac))]
	return out, nil
}

// codeWays sind die Wege in der Reihenfolge des Berichts.
var codeWays = []string{wayA, wayB, wayC, wayDBC, wayDAC}

// runCode ist die Messung über Code.
func runCode(cfg codeConfig) error {
	switch cfg.split {
	case "dev", "test", "all":
	default:
		return fmt.Errorf("-split %q: erwartet dev, test oder all", cfg.split)
	}
	for name, v := range map[string]string{"-db": cfg.db, "-code-gold": cfg.gold, "-code-db": cfg.codeDB,
		"-code-repo": cfg.repo, "-code-rev": cfg.rev} {
		if v == "" {
			return fmt.Errorf("%s fehlt", name)
		}
	}
	ctx := context.Background()
	chunks, err := loadChunks(cfg.chunks)
	if err != nil {
		return err
	}
	cases, err := loadCodeGold(cfg.gold)
	if err != nil {
		return err
	}
	p := defaultCodeParams()
	if cfg.params != "" {
		b, err := os.ReadFile(cfg.params)
		if err != nil {
			return err
		}
		if err := strictUnmarshal(b, &p); err != nil {
			return fmt.Errorf("-code-params: %w", err)
		}
	}
	if cfg.docVariant != "" {
		if cfg.db, err = applyDocVariant(ctx, cfg.db, cfg.collection, cfg.prefix, cfg.docVariant); err != nil {
			return err
		}
	}
	docR, err := replica.Open(ctx, cfg.db)
	if err != nil {
		return err
	}
	defer docR.Close()
	if err := prepare(ctx, docR); err != nil {
		return err
	}
	cd, err := loadCodeDoc(ctx, docR, cfg.collection, cfg.prefix)
	if err != nil {
		return err
	}
	if err := cd.resolveRefs(ctx, cfg.repo, cfg.rev, cfg.chunker, chunks); err != nil {
		return err
	}
	ci, err := buildCodeIndex(ctx, cfg.codeDB, chunks)
	if err != nil {
		return err
	}
	defer ci.r.Close()
	byID := make(map[string]codeChunk, len(chunks))
	for _, c := range chunks {
		byID[c.ID] = c
	}
	e := &codeEval{cfg: cfg, docR: docR, ci: ci, chunks: chunks, j: judge{chunks: byID, doc: cd}}
	if cfg.embed.url != "" {
		if cfg.embed.model == "" {
			return errors.New("-embed-model fehlt")
		}
		if e.emb, err = newEmbedder(cfg.embed); err != nil {
			return err
		}
		secs := make([]section, len(chunks))
		for i, c := range chunks {
			secs[i] = section{key: c.ID, text: c.Text}
		}
		start := time.Now()
		if e.vec, err = buildIndex(ctx, e.emb, secs); err != nil {
			_ = e.emb.save()
			return err
		}
		fmt.Printf("Vektoren: Modell %s, %d Stücke, %d Dim.; %d neu eingebettet, %d aus dem Cache, %s\n",
			cfg.embed.model, len(e.vec.keys), e.vec.dims(), e.emb.fresh, e.emb.cached, time.Since(start).Round(time.Second))
		if err := e.emb.save(); err != nil {
			return err
		}
		if cfg.embedTiming {
			var qs []string
			for _, c := range cases {
				qs = append(qs, c.Question)
			}
			if err := timing(ctx, os.Stdout, e.emb, e.vec, qs); err != nil {
				return err
			}
		}
	}
	split := codeSplits(cases)
	pb, _ := json.Marshal(p)
	fmt.Printf("Parameter: %s\nSplit: %s, Doku %s %s, Stücke %d, Top %d\n\n", pb, cfg.split, cfg.collection, cfg.prefix,
		len(chunks), cfg.limit)
	refReport(os.Stdout, cd.stats)
	var res []codeResult
	pool := map[string]map[string][]item{}
	for _, c := range cases {
		sp := split[c.ID]
		if cfg.split != "all" && sp != cfg.split {
			continue
		}
		ls, err := e.lists(ctx, c.Question, p, cfg.limit)
		if err != nil {
			return err
		}
		pool[c.ID] = ls
		if len(c.Gold) == 0 {
			continue
		}
		for _, w := range codeWays {
			if items, ok := ls[w]; ok {
				r := e.j.score(c, w, items)
				r.Split = sp
				res = append(res, r)
			}
		}
	}
	codeReport(os.Stdout, res)
	coverageReport(os.Stdout, e.j, cases, split, cfg.split)
	perCase(os.Stdout, res)
	if cfg.out != "" {
		b, _ := json.MarshalIndent(res, "", " ")
		if err := os.WriteFile(cfg.out, b, 0o600); err != nil {
			return err
		}
	}
	if cfg.pool != "" {
		if err := writePool(cfg.pool, e, cases, pool); err != nil {
			return err
		}
	}
	return nil
}

func refReport(w io.Writer, s refStats) {
	pct := func(n int) string {
		if s.Refs == 0 {
			return "–"
		}
		return f2(float64(n) / float64(s.Refs))
	}
	fmt.Fprintf(w, "Verweise datei:zeile in der Code-Doku: %d auf %d Ständen; abgebildet %d (%s), Zeile in keinem Symbol "+
		"(Modulkopf) %d (%s), Datei fehlt oder nicht lesbar %d (%s), Symbol auf dem gemessenen Stand fehlt %d (%s)\n\n",
		s.Refs, len(s.ByRev), s.Mapped, pct(s.Mapped), s.ModuleLevel, pct(s.ModuleLevel), s.Unresolved,
		pct(s.Unresolved), s.MissingAtRev, pct(s.MissingAtRev))
}

type codeAgg struct {
	n                                int
	h1, h3, h5, mrr, rec, keyPlaces5 float64
}

func (a codeAgg) div(x float64) float64 {
	if a.n == 0 {
		return 0
	}
	return x / float64(a.n)
}

// aggregateCode fasst je Weg, Ebene und Gruppe zusammen; Gruppe alle
// umfasst jede.
func aggregateCode(res []codeResult) map[string]*codeAgg {
	out := map[string]*codeAgg{}
	for _, x := range res {
		for _, lvl := range []string{"datei", "symbol"} {
			first, rec := x.FirstFile, x.RecallFile
			if lvl == "symbol" {
				first, rec = x.FirstSymbol, x.RecallSym
			}
			for _, g := range []string{"alle", x.Group} {
				k := x.Way + "/" + lvl + "/" + g
				a := out[k]
				if a == nil {
					a = &codeAgg{}
					out[k] = a
				}
				a.n++
				if first == 1 {
					a.h1++
				}
				if first > 0 && first <= 3 {
					a.h3++
				}
				if first > 0 && first <= 5 {
					a.h5++
					if lvl == "symbol" && x.KeyPlaces {
						a.keyPlaces5++
					}
				}
				if first > 0 {
					a.mrr += 1 / float64(first)
				}
				a.rec += rec
			}
		}
	}
	return out
}

// codeReport schreibt je Ebene eine Tabelle Weg × Gruppe.
func codeReport(w io.Writer, res []codeResult) {
	a := aggregateCode(res)
	for _, lvl := range []string{"symbol", "datei"} {
		fmt.Fprintf(w, "Ebene %s\n\n", lvl)
		fmt.Fprintln(w, "| Weg | Gruppe | n | Hit@1 | Hit@3 | Hit@5 | MRR | Recall@5 | davon Key places@5 |")
		fmt.Fprintln(w, "|---|---|---|---|---|---|---|---|---|")
		for _, way := range codeWays {
			for _, g := range append([]string{"alle"}, codeGroups...) {
				x := a[way+"/"+lvl+"/"+g]
				if x == nil {
					continue
				}
				kp := "–"
				if way == wayA && lvl == "symbol" {
					kp = fmt.Sprint(int(x.keyPlaces5))
				}
				fmt.Fprintf(w, "| %s | %s | %d | %s | %s | %s | %s | %s | %s |\n", way, g, x.n, f2(x.div(x.h1)),
					f2(x.div(x.h3)), f2(x.div(x.h5)), f2(x.div(x.mrr)), f2(x.div(x.rec)), kp)
			}
		}
		fmt.Fprintln(w)
	}
}

// coverageReport nennt je Gruppe, wie oft die Code-Doku die Gold-Stelle
// irgendwo nennt (Obergrenze von A).
func coverageReport(w io.Writer, j judge, cases []codeCase, split map[string]string, only string) {
	type cnt struct{ n, file, sym int }
	by := map[string]*cnt{}
	for _, c := range cases {
		if len(c.Gold) == 0 || (only != "all" && split[c.ID] != only) {
			continue
		}
		f, s := j.coverage(c)
		for _, g := range []string{"alle", c.Group} {
			x := by[g]
			if x == nil {
				x = &cnt{}
				by[g] = x
			}
			x.n++
			if f {
				x.file++
			}
			if s {
				x.sym++
			}
		}
	}
	fmt.Fprintln(w, "Abdeckung (Gold irgendwo in der Code-Doku genannt, Obergrenze von A)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| Gruppe | n | Datei | Symbol |")
	fmt.Fprintln(w, "|---|---|---|---|")
	for _, g := range append([]string{"alle"}, codeGroups...) {
		if x := by[g]; x != nil {
			fmt.Fprintf(w, "| %s | %d | %s | %s |\n", g, x.n, f2(float64(x.file)/float64(x.n)),
				f2(float64(x.sym)/float64(x.n)))
		}
	}
	fmt.Fprintln(w)
}

// perCase nennt je Fall den ersten Rang auf Ebene Symbol je Weg — daraus
// lesen sich Gewinn und Verlust zwischen den Wegen.
func perCase(w io.Writer, res []codeResult) {
	ranks := map[string]map[string]codeResult{}
	var ids []string
	for _, x := range res {
		if ranks[x.ID] == nil {
			ranks[x.ID] = map[string]codeResult{}
			ids = append(ids, x.ID)
		}
		ranks[x.ID][x.Way] = x
	}
	sort.Strings(ids)
	fmt.Fprintln(w, "Je Fall: erster Rang Symbol (Datei)")
	fmt.Fprintln(w)
	head := "| Fall | Gruppe | Split |"
	sep := "|---|---|---|"
	for _, way := range codeWays {
		head += " " + way + " |"
		sep += "---|"
	}
	fmt.Fprintln(w, head)
	fmt.Fprintln(w, sep)
	for _, id := range ids {
		var any codeResult
		for _, x := range ranks[id] {
			any = x
			break
		}
		line := fmt.Sprintf("| %s | %s | %s |", id, any.Group, any.Split)
		for _, way := range codeWays {
			x, ok := ranks[id][way]
			if !ok {
				line += " |"
				continue
			}
			line += fmt.Sprintf(" %s (%s) |", rank(x.FirstSymbol), rank(x.FirstFile))
		}
		fmt.Fprintln(w, line)
	}
	fmt.Fprintln(w)
}

// poolEntry ist ein Kandidat für das Vorlabel: ein Stück mit den Wegen, die
// es brachten (bei A über die Verweise des Abschnitts).
type poolEntry struct {
	ID     string   `json:"id"`
	Path   string   `json:"path"`
	Symbol string   `json:"symbol"`
	Kind   string   `json:"kind"`
	Start  int      `json:"start"`
	End    int      `json:"end"`
	Ways   []string `json:"ways"`
	// BestRank ist der beste Rang über alle Wege.
	BestRank int `json:"best_rank"`
}

// poolCase sind die Kandidaten eines Falls und die Abschnitte von A.
type poolCase struct {
	ID         string      `json:"id"`
	Question   string      `json:"question"`
	Candidates []poolEntry `json:"candidates"`
	DocHits    []string    `json:"doc_hits"`
}

// writePool schreibt die Top-Listen aller Wege als Kandidaten je Fall
// (JSONL): Stücke direkt, Abschnitte der Doku mit den Stücken ihrer Verweise
// und ihrer ausdrücklichen Nennungen.
func writePool(path string, e *codeEval, cases []codeCase, pool map[string]map[string][]item) error {
	var b strings.Builder
	for _, c := range cases {
		ls, ok := pool[c.ID]
		if !ok {
			continue
		}
		cands := map[string]*poolEntry{}
		add := func(id, way string, r int) {
			ch, ok := e.j.chunks[id]
			if !ok {
				return
			}
			pe := cands[id]
			if pe == nil {
				pe = &poolEntry{ID: id, Path: ch.Path, Symbol: ch.Symbol, Kind: ch.Kind, Start: ch.Start, End: ch.End,
					BestRank: r}
				cands[id] = pe
			}
			if !contains(pe.Ways, way) {
				pe.Ways = append(pe.Ways, way)
			}
			pe.BestRank = min(pe.BestRank, r)
		}
		pc := poolCase{ID: c.ID, Question: c.Question}
		for _, way := range codeWays {
			for i, it := range ls[way] {
				switch {
				case strings.HasPrefix(it, "code:"):
					add(strings.TrimPrefix(it, "code:"), way, i+1)
				case strings.HasPrefix(it, "doc:"):
					key := strings.TrimPrefix(it, "doc:")
					if way == wayA {
						pc.DocHits = append(pc.DocHits, key)
					}
					// Ein Sammelabschnitt nennt Dutzende Stellen: nur die
					// Verweise der besten drei Abschnitte werden Kandidaten.
					if s := e.j.doc.sections[key]; s != nil && i < 3 {
						for id := range s.chunks {
							add(id, way+"-ref", i+1)
						}
					}
				}
			}
		}
		for _, pe := range cands {
			pc.Candidates = append(pc.Candidates, *pe)
		}
		sort.Slice(pc.Candidates, func(i, j int) bool {
			a, b := pc.Candidates[i], pc.Candidates[j]
			if a.BestRank != b.BestRank {
				return a.BestRank < b.BestRank
			}
			return a.ID < b.ID
		})
		line, _ := json.Marshal(pc)
		b.Write(line)
		b.WriteByte('\n')
	}
	return os.WriteFile(path, []byte(b.String()), 0o600)
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
