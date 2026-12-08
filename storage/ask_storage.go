package storage

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// AskChunk is a piece of a document a question is answered from: its text and the lines it spans.
type AskChunk struct {
	Ordinal int
	Text    string
	Start   int
	End     int
	Vec     []byte
}

// AskSymbol is a declaration an ask index keeps, with the names its body reaches.
type AskSymbol struct {
	Name      string
	Kind      string
	File      string
	Line      int
	Signature string
	Parent    string
	Refs      []string
}

// AskChunkRow is a chunk read back for ranking: the chunk and the root, path and time of the document it came from.
type AskChunkRow struct {
	ID         int64
	Workspace  string
	Project    string
	Prefix     string
	Path       string
	Text       string
	Start      int
	End        int
	IngestedAt string
	Vec        []byte
}

// AskStats counts what an ask index holds.
type AskStats struct {
	Documents int
	Chunks    int
	Symbols   int
	Refs      int
}

// AskStorage owns the ask database of a workspace or project: the documents, their chunks and the symbols.
type AskStorage struct {
	db DB
}

// OpenAsk opens the ask database at path and applies schema, the migrations of the ask tables.
func OpenAsk(ctx context.Context, path string, schema fs.FS) (*AskStorage, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	db, err := Open(path)
	if err != nil {
		return nil, err
	}
	if err := Migrate(ctx, db, schema); err != nil {
		db.Close()
		return nil, err
	}
	return &AskStorage{db: db}, nil
}

// Close closes the ask database.
func (s *AskStorage) Close() error {
	return s.db.Close()
}

// AskDoc is what an index remembers of a document: the bytes' hash and the chunker that read them.
type AskDoc struct {
	Hash    string
	Chunker int
}

// Docs returns what the index holds of every document, by path.
func (s *AskStorage) Docs(ctx context.Context) (map[string]AskDoc, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT path, hash, chunker FROM ask_doc")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]AskDoc{}
	for rows.Next() {
		var path string
		var doc AskDoc
		if err := rows.Scan(&path, &doc.Hash, &doc.Chunker); err != nil {
			return nil, err
		}
		out[path] = doc
	}
	return out, rows.Err()
}

// UpsertRoot returns the ID of the tree a document was read from, making the row a database has not seen.
func (s *AskStorage) UpsertRoot(ctx context.Context, workspace, project, path string) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, "SELECT id FROM ask_root WHERE path = ?", path).Scan(&id)
	if err == nil {
		_, err = s.db.ExecContext(ctx, "UPDATE ask_root SET workspace = ?, project = ? WHERE id = ?", workspace, project, id)
		return id, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	result, err := s.db.ExecContext(ctx, "INSERT INTO ask_root (workspace, project, path) VALUES (?, ?, ?)", workspace, project, path)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// PruneRoots drops the trees no document was read from, which a deleted project leaves behind.
func (s *AskStorage) PruneRoots(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM ask_root WHERE id NOT IN (SELECT root_id FROM ask_doc)")
	return err
}

// Replace writes a document with its chunks and symbols, replacing what the path held.
func (s *AskStorage) Replace(ctx context.Context, path string, rootID int64, hash, ingestedAt string, chunker int, chunks []AskChunk, symbols []AskSymbol) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var docID int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM ask_doc WHERE path = ?", path).Scan(&docID); err == nil {
		if err := clearDoc(ctx, tx, docID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE ask_doc SET root_id = ?, hash = ?, chunker = ?, ingested_at = ? WHERE id = ?", rootID, hash, chunker, ingestedAt, docID); err != nil {
			return err
		}
	} else {
		result, err := tx.ExecContext(ctx, "INSERT INTO ask_doc (path, root_id, hash, chunker, ingested_at) VALUES (?, ?, ?, ?, ?)", path, rootID, hash, chunker, ingestedAt)
		if err != nil {
			return err
		}
		if docID, err = result.LastInsertId(); err != nil {
			return err
		}
	}
	for _, chunk := range chunks {
		if chunk.Vec == nil {
			chunk.Vec = []byte{}
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO ask_chunk (doc_id, ordinal, text, start, end) VALUES (?, ?, ?, ?, ?)`,
			docID, chunk.Ordinal, chunk.Text, chunk.Start, chunk.End)
		if err != nil {
			return err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO ask_chunk_vec (chunk_id, vec) VALUES (?, ?)", id, chunk.Vec); err != nil {
			return err
		}
	}
	for _, symbol := range symbols {
		if _, err := tx.ExecContext(ctx, `INSERT INTO ask_symbol (doc_id, name, kind, line, signature, parent) VALUES (?, ?, ?, ?, ?, ?)`,
			docID, symbol.Name, symbol.Kind, symbol.Line, symbol.Signature, symbol.Parent); err != nil {
			return err
		}
		for _, ref := range symbol.Refs {
			if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO ask_symbol_edge (from_name, to_name, kind, doc_id) VALUES (?, ?, 'calls', ?)",
				symbol.Name, ref, docID); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// clearDoc removes the chunks, vectors, symbols, refs and edges a document owns.
func clearDoc(ctx context.Context, tx *sql.Tx, docID int64) error {
	statements := []struct {
		query string
		args  []any
	}{
		{"DELETE FROM ask_symbol_ref WHERE from_id IN (SELECT id FROM ask_symbol WHERE doc_id = ?) OR to_id IN (SELECT id FROM ask_symbol WHERE doc_id = ?)", []any{docID, docID}},
		{"DELETE FROM ask_symbol_edge WHERE doc_id = ?", []any{docID}},
		{"DELETE FROM ask_symbol WHERE doc_id = ?", []any{docID}},
		{"DELETE FROM ask_chunk_vec WHERE chunk_id IN (SELECT id FROM ask_chunk WHERE doc_id = ?)", []any{docID}},
		{"DELETE FROM ask_chunk WHERE doc_id = ?", []any{docID}},
	}
	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement.query, statement.args...); err != nil {
			return err
		}
	}
	return nil
}

// ResolveRefs materializes the symbol refs an index's files reach, across files.
func (s *AskStorage) ResolveRefs(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO ask_symbol_ref (from_id, to_id, kind)
		SELECT f.id, t.id, e.kind FROM ask_symbol_edge e
		JOIN ask_symbol f ON f.doc_id = e.doc_id AND f.name = e.from_name
		JOIN ask_symbol t ON t.name = e.to_name
		WHERE f.id <> t.id`)
	return err
}

// Remove drops a document from the index, and the chunks, symbols and edges it held.
func (s *AskStorage) Remove(ctx context.Context, path string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var docID int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM ask_doc WHERE path = ?", path).Scan(&docID); err != nil {
		return nil
	}
	if err := clearDoc(ctx, tx, docID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM ask_doc WHERE id = ?", docID); err != nil {
		return err
	}
	return tx.Commit()
}

// Chunks returns every chunk, the root and path of the document it came from and the ingest time, for ranking.
func (s *AskStorage) Chunks(ctx context.Context) ([]AskChunkRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT c.id, COALESCE(r.workspace, ''), COALESCE(r.project, ''), COALESCE(r.path, ''), d.path, c.text, c.start, c.end, d.ingested_at
		FROM ask_chunk c JOIN ask_doc d ON d.id = c.doc_id
		LEFT JOIN ask_root r ON r.id = d.root_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AskChunkRow
	for rows.Next() {
		var row AskChunkRow
		if err := rows.Scan(&row.ID, &row.Workspace, &row.Project, &row.Prefix, &row.Path, &row.Text, &row.Start, &row.End, &row.IngestedAt); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// Stats counts the documents, chunks, symbols and refs of the index.
func (s *AskStorage) Stats(ctx context.Context) (AskStats, error) {
	var stats AskStats
	for name, dest := range map[string]*int{
		"SELECT COUNT(*) FROM ask_doc":        &stats.Documents,
		"SELECT COUNT(*) FROM ask_chunk":      &stats.Chunks,
		"SELECT COUNT(*) FROM ask_symbol":     &stats.Symbols,
		"SELECT COUNT(*) FROM ask_symbol_ref": &stats.Refs,
	} {
		if err := s.db.QueryRowContext(ctx, name).Scan(dest); err != nil {
			return stats, err
		}
	}
	return stats, nil
}
