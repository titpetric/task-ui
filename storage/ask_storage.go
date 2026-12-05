package storage

import (
	"context"
	"os"
	"path/filepath"
)

// AskChunk is a piece of a document a question is answered from: its text and the line it starts at.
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

// AskChunkRow is a chunk read back for ranking: the chunk, the path of the document it came from, and the vector.
type AskChunkRow struct {
	ID         int64
	Path       string
	Text       string
	Start      int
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

// askSchema is the ask database's tables: documents, chunks with vectors, symbols and refs.
const askSchema = `
CREATE TABLE IF NOT EXISTS doc (
	id INTEGER PRIMARY KEY,
	path TEXT NOT NULL UNIQUE,
	hash TEXT NOT NULL,
	ingested_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS chunk (
	id INTEGER PRIMARY KEY,
	doc_id INTEGER NOT NULL,
	ordinal INTEGER NOT NULL,
	text TEXT NOT NULL,
	start INTEGER NOT NULL,
	end INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS chunk_doc ON chunk(doc_id);
CREATE TABLE IF NOT EXISTS chunk_vec (
	chunk_id INTEGER PRIMARY KEY,
	vec BLOB NOT NULL
);
CREATE TABLE IF NOT EXISTS symbol (
	id INTEGER PRIMARY KEY,
	name TEXT NOT NULL,
	kind TEXT NOT NULL,
	file TEXT NOT NULL,
	line INTEGER NOT NULL,
	signature TEXT NOT NULL DEFAULT '',
	parent TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS symbol_name ON symbol(name);
CREATE TABLE IF NOT EXISTS symbol_ref (
	from_id INTEGER NOT NULL,
	to_id INTEGER NOT NULL,
	kind TEXT NOT NULL,
	PRIMARY KEY (from_id, to_id, kind)
);
CREATE TABLE IF NOT EXISTS symbol_edge (
	from_name TEXT NOT NULL,
	to_name TEXT NOT NULL,
	kind TEXT NOT NULL,
	file TEXT NOT NULL,
	PRIMARY KEY (from_name, to_name, kind, file)
);
`

// OpenAsk opens the ask database at path, making the directory and tables it needs.
func OpenAsk(ctx context.Context, path string) (*AskStorage, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	db, err := Open(path)
	if err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, askSchema); err != nil {
		db.Close()
		return nil, err
	}
	return &AskStorage{db: db}, nil
}

// Close closes the ask database.
func (s *AskStorage) Close() error {
	return s.db.Close()
}

// Hashes returns the hash of every document the index holds, by path.
func (s *AskStorage) Hashes(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT path, hash FROM doc")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var path, hash string
		if err := rows.Scan(&path, &hash); err != nil {
			return nil, err
		}
		out[path] = hash
	}
	return out, rows.Err()
}

// Replace writes a document with its chunks and symbols, replacing what the path held.
func (s *AskStorage) Replace(ctx context.Context, path, hash, ingestedAt string, chunks []AskChunk, symbols []AskSymbol) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var docID int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM doc WHERE path = ?", path).Scan(&docID); err == nil {
		if _, err := tx.ExecContext(ctx, "DELETE FROM chunk_vec WHERE chunk_id IN (SELECT id FROM chunk WHERE doc_id = ?)", docID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM chunk WHERE doc_id = ?", docID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM symbol WHERE file = ?", path); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM symbol_edge WHERE file = ?", path); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE doc SET hash = ?, ingested_at = ? WHERE id = ?", hash, ingestedAt, docID); err != nil {
			return err
		}
	} else {
		result, err := tx.ExecContext(ctx, "INSERT INTO doc (path, hash, ingested_at) VALUES (?, ?, ?)", path, hash, ingestedAt)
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
		result, err := tx.ExecContext(ctx, `INSERT INTO chunk (doc_id, ordinal, text, start, end) VALUES (?, ?, ?, ?, ?)`,
			docID, chunk.Ordinal, chunk.Text, chunk.Start, chunk.End)
		if err != nil {
			return err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO chunk_vec (chunk_id, vec) VALUES (?, ?)", id, chunk.Vec); err != nil {
			return err
		}
	}
	for _, symbol := range symbols {
		if _, err := tx.ExecContext(ctx, `INSERT INTO symbol (name, kind, file, line, signature, parent) VALUES (?, ?, ?, ?, ?, ?)`,
			symbol.Name, symbol.Kind, symbol.File, symbol.Line, symbol.Signature, symbol.Parent); err != nil {
			return err
		}
		for _, ref := range symbol.Refs {
			if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO symbol_edge (from_name, to_name, kind, file) VALUES (?, ?, 'calls', ?)",
				symbol.Name, ref, symbol.File); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// ResolveRefs materializes the symbol refs an index's files reach, across files and in both index orders.
func (s *AskStorage) ResolveRefs(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO symbol_ref (from_id, to_id, kind)
		SELECT f.id, t.id, e.kind FROM symbol_edge e
		JOIN symbol f ON f.name = e.from_name JOIN symbol t ON t.name = e.to_name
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
	if err := tx.QueryRowContext(ctx, "SELECT id FROM doc WHERE path = ?", path).Scan(&docID); err != nil {
		return nil
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM chunk_vec WHERE chunk_id IN (SELECT id FROM chunk WHERE doc_id = ?)", docID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM chunk WHERE doc_id = ?", docID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM symbol WHERE file = ?", path); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM symbol_edge WHERE file = ?", path); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM doc WHERE id = ?", docID); err != nil {
		return err
	}
	return tx.Commit()
}

// Chunks returns every chunk, the path of the document it came from and the ingest time, for ranking.
func (s *AskStorage) Chunks(ctx context.Context) ([]AskChunkRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT c.id, d.path, c.text, c.start, d.ingested_at, v.vec
		FROM chunk c JOIN doc d ON d.id = c.doc_id JOIN chunk_vec v ON v.chunk_id = c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AskChunkRow
	for rows.Next() {
		var row AskChunkRow
		if err := rows.Scan(&row.ID, &row.Path, &row.Text, &row.Start, &row.IngestedAt, &row.Vec); err != nil {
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
		"SELECT COUNT(*) FROM doc":        &stats.Documents,
		"SELECT COUNT(*) FROM chunk":      &stats.Chunks,
		"SELECT COUNT(*) FROM symbol":     &stats.Symbols,
		"SELECT COUNT(*) FROM symbol_ref": &stats.Refs,
	} {
		if err := s.db.QueryRowContext(ctx, name).Scan(dest); err != nil {
			return stats, err
		}
	}
	return stats, nil
}
