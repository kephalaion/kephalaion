package replica

import (
	"context"
	"errors"
	"strings"

	"github.com/kephalaion/kephalaion/internal/sections"
)

// Text der besten Treffer in der Antwort von search (Task 046,
// docs/indizierung.md): Die ersten Treffer tragen den Text ihres Abschnitts,
// wie read mit section ihn liefert, solange ein Budget reicht; ein Text, der
// nicht mehr ganz hineinpasst, endet an einer Zeilengrenze und ist als
// gekürzt markiert. Werkzeug und Messprogramm nehmen denselben Weg.

// Standard und Grenzen für den Text in der Antwort, gewählt nach Messung
// (docs/indizierung.md, „Suche messen“). Ein Token gilt grob als vier Bytes.
const (
	DefaultTextHits  = 3
	DefaultMaxTokens = 2000
	MaxMaxTokens     = 8000
	BytesPerToken    = 4
)

// TextBudget ist, wie viele Treffer noch Text bekommen und wie viele Bytes
// er noch haben darf; AttachText verbraucht es, über mehrere Listen hinweg.
type TextBudget struct {
	Hits  int
	Bytes int
}

// AttachText setzt Text und Truncated an den Treffern einer Collection in
// ihrer Reihenfolge, solange b reicht. Ein Treffer, dessen Dokument es nicht
// mehr gibt, bleibt ohne Text. Passt von einem Abschnitt nicht einmal die
// erste Zeile, bekommt er keinen Text, und das Budget ist erschöpft.
func (r *Replica) AttachText(ctx context.Context, collection string, hits []Hit, b *TextBudget) error {
	for i := range hits {
		if b.Hits <= 0 || b.Bytes <= 0 {
			return nil
		}
		d, err := r.Document(ctx, collection, hits[i].Name)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if d.Content == nil {
			continue
		}
		text, ok := sectionText(*d.Content, hits[i].Anchor)
		if !ok {
			continue
		}
		if len(text) > b.Bytes {
			cut := strings.LastIndexByte(text[:b.Bytes], '\n')
			if cut < 0 {
				b.Bytes = 0
				return nil
			}
			text = text[:cut+1]
			hits[i].Truncated = true
		}
		hits[i].Text = text
		b.Hits--
		b.Bytes -= len(text)
	}
	return nil
}

// sectionText ist der Abschnitt mit dem Anker wie bei read mit section; ohne
// Anker der Text vor der ersten Überschrift.
func sectionText(content, anchor string) (string, bool) {
	if anchor != "" {
		s, ok := sections.Find(content, anchor)
		return s.Content, ok
	}
	ss := sections.Split(content)
	if len(ss) == 0 || ss[0].Anchor != "" {
		return "", false
	}
	return ss[0].Content, true
}
