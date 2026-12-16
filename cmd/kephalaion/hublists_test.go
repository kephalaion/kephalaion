package main

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kephalaion/kephalaion/internal/hub/source"
)

func checkHubListJSON(t *testing.T, r result, code int, want string) {
	t.Helper()
	r.want(t, code)
	if r.errOut != "" {
		t.Fatalf("unerwartetes stderr: %q", r.errOut)
	}
	var got, expected any
	if err := json.Unmarshal([]byte(r.out), &got); err != nil {
		t.Fatalf("stdout ist kein einzelner JSON-Wert: %v", err)
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("JSON entspricht nicht dem erwarteten Schema oder Inhalt: %s", r.out)
	}
}

func TestHubCollectionAndAccountListJSON(t *testing.T) {
	cfg := setup(t, isolate(t))
	hub := func(args ...string) result {
		return runT(t, append(append([]string{"hub"}, args...), "--config="+cfg, "--json")...)
	}
	checkHubListJSON(t, hub("collection", "list"), 0, `[]`)
	checkHubListJSON(t, hub("account", "list"), 0, `[]`)
	checkHubListJSON(t, hub("account", "list", "--user", "fehlt"), 0, `[]`)

	s := hubStore(t, cfg)
	ctx := context.Background()
	for _, c := range []struct {
		name, desc string
		public     bool
	}{
		{"privat", "Nur mit Grant", false}, {"offen", "", true}, {"k-playbook", "Vorgaben", false},
	} {
		if err := s.AddCollection(ctx, c.name, c.desc, c.public); err != nil {
			t.Fatal(err)
		}
	}
	src, ok := source.Lookup("k-playbook")
	if !ok {
		t.Fatal("Quelle fehlt")
	}
	collections := hub("collection", "list")
	checkHubListJSON(t, collections, 0, `[
  {"name":"k-playbook","description":"Vorgaben","public":true,"source":"`+src.Git+`"},
  {"name":"offen","description":"","public":true,"source":""},
  {"name":"privat","description":"Nur mit Grant","public":false,"source":""}
 ]`)

	c := "--config=" + cfg
	for _, args := range [][]string{
		{"add", "alice", "--user", "gemischt", "--description", "Aktiv"},
		{"add", "bob", "--user", "gemischt"},
		{"add", "carol", "--user", "gesperrt"},
		{"add", "dave", "--user", "leser"},
		{"grant", "bob", "privat", "--write", "--supersede", "--vendor", "vorlagen", "--dir", "a/b/"},
		{"grant", "dave", "privat"}, {"lock", "bob"}, {"lock", "carol"},
	} {
		runT(t, append(append([]string{"hub", "account"}, args...), c)...).want(t, 0)
	}
	const alice = `{"name":"alice","user":"gemischt","locked":false,"description":"Aktiv","collections":[]}`
	const bob = `{"name":"bob","user":"gemischt","locked":true,"description":"","collections":[{"collection":"privat","rights":["read","write","supersede","vendor/vorlagen","dir a/b/"],"dirs":["a/b"]}]}`
	const carol = `{"name":"carol","user":"gesperrt","locked":true,"description":"","collections":[]}`
	const dave = `{"name":"dave","user":"leser","locked":false,"description":"","collections":[{"collection":"privat","rights":["read"],"dirs":[]}]}`
	checkHubListJSON(t, hub("account", "list"), 0, `[`+alice+`,`+bob+`,`+carol+`,`+dave+`]`)
	checkHubListJSON(t, hub("account", "list", "--user", "gemischt"), 0, `[`+alice+`,`+bob+`]`)

	var cols []hubCollectionJSON
	if err := json.Unmarshal([]byte(collections.out), &cols); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		user     string
		readable []string
	}{
		{"gemischt", []string{"k-playbook", "offen"}}, {"leser", []string{"k-playbook", "offen", "privat"}},
		{"fehlt", nil}, {"gesperrt", nil},
	} {
		r := hub("account", "list", "--user", tc.user)
		r.want(t, 0)
		var accounts []hubAccountJSON
		if err := json.Unmarshal([]byte(r.out), &accounts); err != nil {
			t.Fatal(err)
		}
		// So kann ein Client die Lesbarkeit aus beiden Antworten ableiten.
		var readable []string
		for _, col := range cols {
			if slices.ContainsFunc(accounts, func(a hubAccountJSON) bool {
				return !a.Locked && (col.Public || slices.ContainsFunc(a.Collections, func(g hubGrantJSON) bool {
					return g.Collection == col.Name && slices.Contains(g.Rights, "read")
				}))
			}) {
				readable = append(readable, col.Name)
			}
		}
		if !slices.Equal(readable, tc.readable) {
			t.Errorf("%s liest %v, erwartet %v", tc.user, readable, tc.readable)
		}
	}
}

func TestHubDocListJSON(t *testing.T) {
	dir := isolate(t)
	cfg := setup(t, dir)
	c := "--config=" + cfg
	runT(t, "hub", "collection", "add", "privat", c).want(t, 0)
	runT(t, "hub", "account", "add", "alice", c).want(t, 0)
	runT(t, "hub", "account", "grant", "alice", "privat", c).want(t, 0)
	for _, doc := range []struct{ name, content string }{
		{"post/brief.md", "---\nid: 42\nok: true\n---\nText"},
		{"post/kaputt.md", "---\nkein Ende"},
		{"post/leer.md", "---\n---\n"},
		{"post/ohne.md", "Text"},
		{"post/plain.txt", "---\nid: 42\n---\n"},
		{"post/done/README.md", "---\ntitle: Archiv\n---\n"},
		{"post/done/tiefer/b.md", "Text"},
		{"post/geloescht/weg.md", "Text"},
		{"postfach/anders.md", "Text"},
	} {
		runIn(t, doc.content, "hub", "doc", "put", "privat", doc.name, c).want(t, 0)
	}
	runT(t, "hub", "doc", "rm", "privat", "post/geloescht/weg.md", c).want(t, 0)
	list := func(args ...string) result {
		return runT(t, append([]string{"hub", "doc", "list", c}, args...)...)
	}
	s := hubStore(t, cfg)
	doc := func(name, extra string) string {
		t.Helper()
		d, err := s.Document(context.Background(), "privat", name)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf(`{"kind":"document","name":%q,"id":%q,"revision":%d,"updated":{"at":%q,"by":"admin"}%s}`, name, d.ID, d.Revision, time.UnixMilli(d.UpdatedAt).UTC().Format(time.RFC3339Nano), extra)
	}
	want := func(dir string, entries ...string) string {
		return fmt.Sprintf(`{"collection":"privat","dir":%q,"entries":[%s]}`, dir, strings.Join(entries, ","))
	}
	checkHubListJSON(t, list("privat", "post/", "--json", "--frontmatter"), 0, want("post",
		doc("post/brief.md", `,"frontmatter":{"id":42,"ok":true}`),
		`{"kind":"directory","name":"post/done"}`,
		doc("post/kaputt.md", `,"frontmatter_error":"Frontmatter nicht geschlossen: keine zweite Zeile ---"`),
		doc("post/leer.md", `,"frontmatter":{}`), doc("post/ohne.md", ""), doc("post/plain.txt", "")))
	checkHubListJSON(t, list("privat", "--json", "post", "--recursive"), 0, want("post",
		doc("post/brief.md", ""), doc("post/done/README.md", ""), doc("post/done/tiefer/b.md", ""),
		doc("post/kaputt.md", ""), doc("post/leer.md", ""), doc("post/ohne.md", ""), doc("post/plain.txt", "")))
	checkHubListJSON(t, list("privat", "post", "--json", "--recursive", "--frontmatter"), 0, want("post",
		doc("post/brief.md", `,"frontmatter":{"id":42,"ok":true}`),
		doc("post/done/README.md", `,"frontmatter":{"title":"Archiv"}`), doc("post/done/tiefer/b.md", ""),
		doc("post/kaputt.md", `,"frontmatter_error":"Frontmatter nicht geschlossen: keine zweite Zeile ---"`),
		doc("post/leer.md", `,"frontmatter":{}`), doc("post/ohne.md", ""), doc("post/plain.txt", "")))
	checkHubListJSON(t, list("privat", "/", "--json"), 0, want("",
		`{"kind":"directory","name":"post"}`, `{"kind":"directory","name":"postfach"}`))
	for _, prefix := range []string{"post/fehlt", "post/geloescht"} {
		checkHubListJSON(t, list("privat", prefix, "--json"), 0, want(prefix))
	}
	checkHubListJSON(t, list("unbekannt", "post", "--json"), 3,
		`{"code":"collection_not_found","collection":"unbekannt","message":"Collection unbekannt gibt es nicht"}`)
	r := list("privat", "post/")
	r.want(t, 0)
	if r.errOut != "" || !strings.HasPrefix(r.out, "NAME") || !strings.Contains(r.out, "done/") || strings.Contains(r.out, "post/brief.md") || strings.Contains(r.out, "README.md") {
		t.Fatalf("unerwartete Textliste: %+v", r)
	}
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"privat", "--recursive"}, 2}, {[]string{"privat", "--frontmatter=false", "--json=false"}, 2},
		{[]string{"privat", "../post", "--json"}, 2}, {[]string{"nicht/gültig", "--json"}, 2},
		{[]string{"--json"}, 2}, {[]string{"privat", "--json", "--falsch"}, 2},
		{[]string{"privat", "--json", "--config=" + filepath.Join(dir, "fehlt.yaml")}, 1},
		{[]string{"unbekannt"}, 1},
	} {
		r := list(tc.args...)
		r.want(t, tc.code)
		if r.out != "" || r.errOut == "" {
			t.Fatalf("%v: erwartet nur Diagnose auf stderr, bekam %+v", tc.args, r)
		}
	}
}
