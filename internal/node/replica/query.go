package replica

import (
	"strings"
	"unicode"
)

// Anfragebildung der Suche (Task 046, docs/indizierung.md, „Wie die Anfrage
// aussieht“): Aus einer Formulierung in einfachen Wörtern werden Begriffe —
// Wörter, Bezeichner und Text in Anführungszeichen —, Füllwörter fallen weg,
// und daraus entstehen Teilanfragen an FTS5: alle Begriffe zugleich (AND),
// irgendeiner (OR) und nur die Bezeichner als Phrase. Search führt ihre
// Listen per gewichteter RRF zusammen (internal/fusion).

// term ist ein Begriff einer Anfrage: ein Wort oder eine Phrase — ein
// Bezeichner oder Text in Anführungszeichen. FTS5 zerlegt eine Phrase mit
// demselben Tokenizer wie den Text und sucht ihre Wörter hintereinander.
type term struct {
	text   string
	phrase bool
	// parts sind die Wörter des Begriffs (bei einem Wort es selbst).
	parts []string
}

// fts ist der Begriff als String in FTS5: in Anführungszeichen, ein '"'
// darin verdoppelt; so fällt jedes Sonderzeichen aus der Syntax heraus.
func (t term) fts() string { return `"` + strings.ReplaceAll(t.text, `"`, `""`) + `"` }

// parsedQuery ist eine zerlegte Formulierung.
type parsedQuery struct {
	terms []term
}

// stopWords sind Füllwörter, deutsch und englisch, klein geschrieben. Eine
// kurze feste Liste: Sie trifft, was in Fragen vorkommt und in englischer
// Doku nichts unterscheidet — oder im einzigen deutschen Dokument alles.
var stopWords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`
		a an the and or of to in on at for with by from as is are was were be been being do does did
		how what which who whom why when where can could should would will shall may might must
		i me my we our you your he she it its they them their this that these those there here
		not no if then than so but about into after before also just only some any has have had
		get got use used using please

		der die das den dem des ein eine einen einem einer eines und oder aber ist sind war waren
		wird werden wurde wurden hat haben hatte ich du er sie es wir ihr mich mir dich dir uns euch
		ihn ihm ihnen mein meine meinen meinem meiner dein deine unser unsere sein seine
		im am auf aus bei mit nach von vom zu zum zur für über unter vor durch um als wie
		was wer wo wann warum welche welcher welches welchen dass daß ob wenn nicht kein keine auch
		noch schon nur doch mal bitte da dann denn hier dort man kann können kannst muss müssen
		soll sollen sollte will wollen habe hast gibt sich etwas eigentlich bereits überhaupt jetzt
		nun ja nein bin bist seit diese dieser dieses diesem diesen gerade immer weiterhin also`) {
		m[w] = true
	}
	return m
}()

// quotePairs sind öffnende und schließende Anführungszeichen für Text, der
// als Phrase gesucht wird, etwa ein Fehlertext.
var quotePairs = map[rune]rune{'"': '"', '„': '“', '“': '”', '«': '»'}

// isWordRune sagt, ob ein Zeichen zu einem Wort gehört: Buchstaben und
// Ziffern, wie im Tokenizer unicode61.
func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// words zerlegt Text in Wörter aus Buchstaben und Ziffern.
func words(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !isWordRune(r) })
}

// identSeparators verbinden die Teile eines Bezeichners.
const identSeparators = "_-.:/"

// isIdent sagt, ob ein Wort ohne Satzzeichen am Rand ein Bezeichner ist:
// Teile verbunden durch _ - . : /, camelCase oder Ziffern zwischen
// Buchstaben.
func isIdent(tok string) bool {
	rs := []rune(tok)
	letters, digits := false, false
	for i, r := range rs {
		switch {
		case unicode.IsLetter(r):
			letters = true
		case unicode.IsDigit(r):
			digits = true
		case strings.ContainsRune(identSeparators, r):
			if i > 0 && i < len(rs)-1 && isWordRune(rs[i-1]) && isWordRune(rs[i+1]) {
				return true
			}
		}
		if i > 0 && unicode.IsLower(rs[i-1]) && unicode.IsUpper(r) {
			return true
		}
	}
	return letters && digits
}

// identParts zerlegt einen Bezeichner in seine Teile: an den Trennzeichen,
// an Übergängen von klein zu groß (camelCase) und am Ende einer Folge von
// Großbuchstaben vor einem kleinen (HTTPServer → HTTP, Server).
func identParts(tok string) []string {
	var out []string
	for _, w := range words(tok) {
		rs := []rune(w)
		start := 0
		for i := 1; i < len(rs); i++ {
			lowerUpper := unicode.IsLower(rs[i-1]) && unicode.IsUpper(rs[i])
			acronymEnd := i+1 < len(rs) && unicode.IsUpper(rs[i-1]) && unicode.IsUpper(rs[i]) && unicode.IsLower(rs[i+1])
			if lowerUpper || acronymEnd {
				out = append(out, string(rs[start:i]))
				start = i
			}
		}
		out = append(out, string(rs[start:]))
	}
	return out
}

// parseQuery zerlegt eine Formulierung in Begriffe: Text in
// Anführungszeichen wird eine Phrase, ein Bezeichner ebenso, alles andere
// einzelne Wörter. Mit dropStop fallen Füllwörter weg, aber nie alle: Besteht
// die Anfrage nur aus Füllwörtern, bleibt sie. Mehr als MaxQueryWords Wörter
// werden gekürzt; Doppelte fallen weg.
func parseQuery(query string, dropStop bool) parsedQuery {
	var all []term
	var rest []rune
	flush := func() {
		for _, f := range strings.Fields(string(rest)) {
			all = append(all, plainTerms(f)...)
		}
		rest = rest[:0]
	}
	rs := []rune(query)
	for i := 0; i < len(rs); i++ {
		closing, ok := quotePairs[rs[i]]
		end := -1
		for j := i + 1; ok && j < len(rs); j++ {
			if rs[j] == closing || (closing == '“' && rs[j] == '”') {
				end = j
				break
			}
		}
		if end < 0 {
			rest = append(rest, rs[i])
			continue
		}
		flush()
		text := strings.Join(strings.Fields(string(rs[i+1:end])), " ")
		if ws := words(text); len(ws) > 0 {
			all = append(all, term{text: text, phrase: len(ws) > 1, parts: ws})
		}
		i = end
	}
	flush()
	var out parsedQuery
	seen := map[string]bool{}
	n := 0
	keep := func(t term) {
		k := strings.ToLower(t.text)
		if seen[k] || n+len(t.parts) > MaxQueryWords {
			return
		}
		seen[k] = true
		n += len(t.parts)
		out.terms = append(out.terms, t)
	}
	stopOnly := true
	for _, t := range all {
		if t.phrase || !stopWords[strings.ToLower(t.text)] {
			stopOnly = false
		}
	}
	for _, t := range all {
		if dropStop && !stopOnly && !t.phrase && len(t.parts) == 1 && stopWords[strings.ToLower(t.text)] {
			continue
		}
		keep(t)
	}
	return out
}

// plainTerms macht aus einem Stück ohne Leerraum Begriffe: einen
// Bezeichner (bei mehreren Teilen als Phrase) oder Wörter.
func plainTerms(f string) []term {
	tok := strings.TrimFunc(f, func(r rune) bool { return !isWordRune(r) })
	if tok == "" {
		return nil
	}
	if isIdent(tok) {
		parts := words(tok)
		// camelCase oder Ziffern im Wort sind für unicode61 ein Wort.
		return []term{{text: tok, phrase: len(parts) > 1, parts: parts}}
	}
	var out []term
	for _, w := range words(tok) {
		out = append(out, term{text: w, parts: []string{w}})
	}
	return out
}

// identTerms sind die Begriffe, die als Bezeichner gelten: Phrasen und
// einzelne Wörter mit camelCase oder Ziffern zwischen Buchstaben.
func (q parsedQuery) identTerms() []term {
	var out []term
	for _, t := range q.terms {
		if t.phrase || isIdent(t.text) {
			out = append(out, t)
		}
	}
	return out
}

// allMatch verlangt alle Begriffe zugleich (AND); leer ohne Begriff.
func (q parsedQuery) allMatch() string {
	var s []string
	for _, t := range q.terms {
		s = append(s, t.fts())
	}
	return strings.Join(s, " AND ")
}

// anyMatch verlangt irgendeinen Begriff (OR); mit parts zusätzlich die
// Teilwörter jeder Phrase, ohne Füllwörter.
func (q parsedQuery) anyMatch(parts bool) string {
	var s []string
	seen := map[string]bool{}
	add := func(t term) {
		k := strings.ToLower(t.text)
		if !seen[k] {
			seen[k] = true
			s = append(s, t.fts())
		}
	}
	for _, t := range q.terms {
		add(t)
		if !parts || len(t.parts) < 2 {
			continue
		}
		for _, p := range t.parts {
			if !stopWords[strings.ToLower(p)] {
				add(term{text: p, parts: []string{p}})
			}
		}
	}
	return strings.Join(s, " OR ")
}

// identMatch verlangt irgendeinen Bezeichner als Phrase (OR); leer ohne
// Bezeichner.
func (q parsedQuery) identMatch() string {
	var s []string
	for _, t := range q.identTerms() {
		s = append(s, t.fts())
	}
	return strings.Join(s, " OR ")
}

// HasTerms sagt, ob eine Formulierung mindestens ein Wort trägt, nach dem
// gesucht werden kann.
func HasTerms(query string) bool { return len(parseQuery(query, true).terms) > 0 }
