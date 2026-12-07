// Package fusion führt Trefferlisten zusammen (Task 046, docs/indizierung.md,
// „Suche über MCP“): gewichtete Reciprocal Rank Fusion über beliebig viele
// Listen von Schlüsseln. Die Suche des Nodes legt so die Teilanfragen und
// Formulierungen einer Anfrage zusammen; eine weitere Liste, etwa die der
// semantischen Suche vom Hub, kommt ohne Umbau dazu. Das Paket ist neutral —
// ohne Hub, Node und Datenbank.
package fusion

import "sort"

// List ist eine Trefferliste nach Rang, der beste Schlüssel zuerst, mit
// ihrem Gewicht in der Fusion.
type List struct {
	Weight float64
	Keys   []string
}

// RRF fusioniert die Listen nach gewichteter Reciprocal Rank Fusion: Ein
// Schlüssel bekommt je Liste, in der er steht, Weight / (k + Rang), Rang ab
// 1; ein Schlüssel, der in einer Liste mehrfach steht, zählt dort nur an
// seiner ersten Stelle. Das Ergebnis ist nach Summe absteigend geordnet, bei
// Gleichstand nach dem besten Rang, dann nach dem Schlüssel. Listen mit
// Gewicht 0 oder darunter zählen nicht.
func RRF(k float64, lists ...List) []string {
	keys, _ := RRFScores(k, lists...)
	return keys
}

// RRFScores ist RRF samt der Summe je Schlüssel, etwa um Abschnitte nach
// ihrem Abstand zum besten zu wählen.
func RRFScores(k float64, lists ...List) ([]string, map[string]float64) {
	score := map[string]float64{}
	best := map[string]int{}
	for _, l := range lists {
		if l.Weight <= 0 {
			continue
		}
		seen := map[string]bool{}
		rank := 0
		for _, key := range l.Keys {
			if seen[key] {
				continue
			}
			seen[key] = true
			rank++
			score[key] += l.Weight / (k + float64(rank))
			if b, ok := best[key]; !ok || rank < b {
				best[key] = rank
			}
		}
	}
	out := make([]string, 0, len(score))
	for key := range score {
		out = append(out, key)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if score[a] != score[b] {
			return score[a] > score[b]
		}
		if best[a] != best[b] {
			return best[a] < best[b]
		}
		return a < b
	})
	return out, score
}
