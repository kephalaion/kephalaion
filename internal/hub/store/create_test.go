package store

import (
	"context"
	"errors"
	"testing"
)

func TestAdminCreateDocument(t *testing.T) {
	ctx := context.Background()
	s := newDocStore(t)
	first, err := s.CreateDocument(ctx, "a", "x.md", "eins")
	if err != nil || first.Outcome != Created || first.ID == "" {
		t.Fatalf("anlegen: %+v, %v", first, err)
	}
	if _, err := s.CreateDocument(ctx, "a", "x.md", "zwei"); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("belegter Name: %v", err)
	}
	d, err := s.Document(ctx, "a", "x.md")
	if err != nil || d.ID != first.ID || d.Content != "eins" || d.Revision != first.Revision || d.CreatedBy != Admin || d.UpdatedBy != Admin {
		t.Fatalf("Dokument nach Ablehnung: %+v, %v", d, err)
	}
	if got := revision(t, s); got != first.Revision {
		t.Fatalf("Hub-Revision nach Ablehnung: %d, erwartet %d", got, first.Revision)
	}
	if got := docActions(t, s); len(got) != 1 {
		t.Fatalf("actions nach Ablehnung: %v", got)
	}

	if _, err := s.DeleteDocument(ctx, "a", "x.md"); err != nil {
		t.Fatal(err)
	}
	second, err := s.CreateDocument(ctx, "a", "x.md", "neu")
	if err != nil || second.Outcome != Created || second.ID == "" || second.ID == first.ID {
		t.Fatalf("erneut anlegen: %+v, %v", second, err)
	}
	if _, err := s.CreateDocument(ctx, "fehlt", "x.md", "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unbekannte Collection: %v", err)
	}
	if err := s.AddCollection(ctx, "k-playbook", "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateDocument(ctx, "k-playbook", "x.md", "x"); !errors.Is(err, ErrForbidden) {
		t.Errorf("Collection mit Quelle: %v", err)
	}
	for _, name := range []string{"docs/index.md", "docs/README.md/x.md"} {
		if _, err := s.CreateDocument(ctx, "a", name, "x"); !errors.Is(err, ErrGenerated) {
			t.Errorf("Systemname %s: %v", name, err)
		}
	}
	if _, err := s.CreateDocument(ctx, "a", "x.md/y.md", "x"); !errors.Is(err, ErrPathConflict) {
		t.Errorf("Pfadkonflikt: %v", err)
	}
}

func TestAdminCreateDocumentConcurrent(t *testing.T) {
	ctx := context.Background()
	addr := newDB(t)
	a, err := Create(ctx, addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Close() })
	if err := a.AddCollection(ctx, "a", "", false); err != nil {
		t.Fatal(err)
	}
	// Zwei Verbindungen wie bei getrennten CLI-Aufrufen: Die Datenbank
	// muss die Transaktionen reihen, nicht der Pool eines einzelnen Stores.
	b, err := Open(ctx, addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Close() })

	type result struct {
		content string
		put     PutResult
		err     error
	}
	start := make(chan struct{})
	finished := make(chan result, 2)
	for i, s := range []Store{a, b} {
		content := []string{"eins", "zwei"}[i]
		go func() {
			<-start
			put, err := s.CreateDocument(ctx, "a", "x.md", content)
			finished <- result{content, put, err}
		}()
	}
	close(start)
	winner, loser := <-finished, <-finished
	if winner.err != nil {
		winner, loser = loser, winner
	}
	if winner.err != nil || winner.put.Outcome != Created || !errors.Is(loser.err, ErrNameTaken) {
		t.Fatalf("erwartet eine Anlage und ErrNameTaken: %+v / %+v", winner, loser)
	}
	d, err := a.Document(ctx, "a", "x.md")
	if err != nil || d.ID != winner.put.ID || d.Content != winner.content || d.Revision != winner.put.Revision {
		t.Fatalf("gespeichert: %+v, %v; Gewinner: %+v", d, err, winner)
	}
	if got := revision(t, a); got != winner.put.Revision {
		t.Fatalf("Hub-Revision nach beiden Anlagen: %d, erwartet %d", got, winner.put.Revision)
	}
}

func TestAdminCreateDocumentAfterAccount(t *testing.T) {
	ctx := context.Background()
	f := newWriteStore(t)
	r, err := f.s.CreateDocumentAs(ctx, f.as("bob"), "a", "x.md", "vom Account")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.CreateDocument(ctx, "a", "x.md", "vom Admin"); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("belegter Name: %v", err)
	}
	d, err := f.s.Document(ctx, "a", "x.md")
	if err != nil || d.Content != "vom Account" || d.Revision != r.Revision || d.CreatedBy != "kleist" {
		t.Fatalf("Account-Dokument nach Ablehnung: %+v, %v", d, err)
	}
}
