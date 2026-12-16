package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/kephalaion/kephalaion/internal/frontmatter"
	hubstore "github.com/kephalaion/kephalaion/internal/hub/store"
	"github.com/kephalaion/kephalaion/internal/ident"
)

func runHubDocList(args []string, stdout, stderr io.Writer) int {
	c := newCommand("hub doc list", hubDocUsage, stdout, stderr, "<collection>")
	c.optional = 1
	asJSON := c.fs.Bool("json", false, "")
	recursive := c.fs.Bool("recursive", false, "")
	withFrontmatter := c.fs.Bool("frontmatter", false, "")
	pos, code, ok := c.parse(args)
	if !ok {
		return code
	}
	collection, dir := pos[0], ""
	if len(pos) > 1 {
		dir = pos[1]
	}
	var prefix string
	if *asJSON {
		var err error
		if err := ident.CheckName("Collection", collection); err != nil {
			c.fail(err)
			return 2
		}
		prefix, err = ident.DocDirPrefix(dir)
		if err != nil {
			c.fail(err)
			return 2
		}
	} else if c.isSet("recursive") || c.isSet("frontmatter") {
		c.fail(errors.New("--recursive und --frontmatter sind nur mit --json gültig"))
		return 2
	}

	ctx := context.Background()
	s, err := c.openHub(ctx)
	if err != nil {
		return c.fail(err)
	}
	defer s.Close()
	if *asJSON {
		out := hubDocListJSON{Collection: collection, Dir: strings.TrimSuffix(prefix, "/"), Entries: []hubDocEntryJSON{}}
		err := s.ListDocuments(ctx, collection, dir, *recursive, *withFrontmatter, func(d hubstore.DocumentListEntry) {
			out.Entries = append(out.Entries, hubDocEntry(d))
		})
		if errors.Is(err, hubstore.ErrNotFound) {
			missing := hubDocListError{Code: "collection_not_found", Collection: collection, Message: err.Error()}
			if err := json.NewEncoder(stdout).Encode(missing); err != nil {
				return c.fail(err)
			}
			return 3
		}
		if err != nil {
			return c.fail(err)
		}
		if err := json.NewEncoder(stdout).Encode(out); err != nil {
			return c.fail(err)
		}
		return 0
	}

	docs, err := s.Documents(ctx, collection, dir)
	if err != nil {
		return c.fail(err)
	}
	listed := make([]listedDoc, 0, len(docs))
	for _, d := range docs {
		listed = append(listed, listedDoc{d.Name, d.Revision, d.UpdatedAt, d.UpdatedBy})
	}
	if err := printListing(stdout, collection, dir, listed); err != nil {
		return c.fail(err)
	}
	return 0
}

type hubDocListError struct {
	Code       string `json:"code"`
	Collection string `json:"collection"`
	Message    string `json:"message"`
}

type hubDocListJSON struct {
	Collection string            `json:"collection"`
	Dir        string            `json:"dir"`
	Entries    []hubDocEntryJSON `json:"entries"`
}

type hubDocEntryJSON struct {
	Kind             string          `json:"kind"`
	Name             string          `json:"name"`
	ID               string          `json:"id,omitempty"`
	Revision         *int64          `json:"revision,omitempty"`
	Updated          *hubDocStamp    `json:"updated,omitempty"`
	Frontmatter      *map[string]any `json:"frontmatter,omitempty"`
	FrontmatterError string          `json:"frontmatter_error,omitempty"`
}

type hubDocStamp struct {
	At time.Time `json:"at"`
	By string    `json:"by"`
}

func hubDocEntry(d hubstore.DocumentListEntry) hubDocEntryJSON {
	if d.Directory {
		return hubDocEntryJSON{Kind: "directory", Name: d.Name}
	}
	entry := hubDocEntryJSON{
		Kind: "document", Name: d.Name, ID: d.ID, Revision: &d.Revision,
		Updated: &hubDocStamp{At: time.UnixMilli(d.UpdatedAt).UTC(), By: d.UpdatedBy},
	}
	if len(d.FrontmatterHead) > 0 {
		fm, ok, err := frontmatter.Parse(d.FrontmatterHead)
		if err != nil {
			entry.FrontmatterError = err.Error()
		} else if ok {
			entry.Frontmatter = &fm
		}
	}
	return entry
}
