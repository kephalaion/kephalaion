package store

import (
	"context"
	"database/sql"
	"fmt"
	"unicode/utf8"

	"github.com/kephalaion/kephalaion/internal/frontmatter"
	"github.com/kephalaion/kephalaion/internal/ident"
)

// DocumentListEntry enthält nur die Angaben für eine Liste. Bei einem
// Verzeichnis sind nur Name und Directory gesetzt.
type DocumentListEntry struct {
	Name            string
	Directory       bool
	ID              string
	Revision        int64
	UpdatedAt       int64
	UpdatedBy       string
	FrontmatterHead []byte
}

// Der LEFT JOIN unterscheidet im selben Lesestand eine fehlende Collection
// (keine Zeile) von einer Liste ohne Treffer (eine Zeile mit NULL als Dokumentname).
// SQL substr zählt bei Text Zeichen: $4 ist der Zeichenindex nach dem Präfix.
// $5 begrenzt den gelesenen Anfang; Parse begrenzt anschließend in Bytes.
const documentListSelect = `SELECT d.name, d.id, d.revision, d.updated_at, d.updated_by,
	CASE WHEN $2 AND lower(substr(d.name, length(d.name) - 2, 3)) = '.md'
		AND ($3 OR substr(d.name, $4) NOT LIKE '%/%')
		THEN substr(d.content, 1, $5) END
	FROM collections c LEFT JOIN documents d
		ON d.collection = c.name AND d.deleted = 0 AND substr(d.name, 1, 7) <> 'SYSTEM:'`

func (s *sqliteStore) ListDocuments(ctx context.Context, collection, dir string, recursive, withFrontmatter bool, visit func(DocumentListEntry)) error {
	prefix, err := ident.DocDirPrefix(dir)
	if err != nil {
		return err
	}

	query := queries.DocumentListAll
	args := []any{collection, withFrontmatter, recursive, utf8.RuneCountInString(prefix) + 1, frontmatter.MaxBytes}
	if prefix != "" {
		lo, hi := dirRange(prefix)
		query = queries.DocumentListInDir
		args = append(args, lo, hi)
	}
	rows, err := s.db.QueryContext(ctx, q(query), args...)
	if err != nil {
		return fmt.Errorf("Dokumente lesen: %w", err)
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return fmt.Errorf("Dokumente lesen: %w", err)
		}
		return fmt.Errorf("Collection %s %w", collection, ErrNotFound)
	}
	var lastDir string
	for more := true; more; more = rows.Next() {
		var name, id, updatedBy sql.NullString
		var revision, updatedAt sql.NullInt64
		var head []byte
		if err := rows.Scan(&name, &id, &revision, &updatedAt, &updatedBy, &head); err != nil {
			return fmt.Errorf("Dokumente lesen: %w", err)
		}
		if !name.Valid {
			continue
		}
		d := DocumentListEntry{
			Name: name.String, ID: id.String, Revision: revision.Int64,
			UpdatedAt: updatedAt.Int64, UpdatedBy: updatedBy.String, FrontmatterHead: head,
		}
		if !recursive {
			child, isDir, ok := ident.DocChild(prefix, d.Name)
			if !ok {
				continue
			}
			if isDir {
				name := prefix + child
				if name != lastDir {
					visit(DocumentListEntry{Name: name, Directory: true})
					lastDir = name
				}
				continue
			}
		}
		visit(d)
	}
	return rows.Err()
}
