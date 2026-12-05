package storage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/titpetric/task-ui/app/model"
)

// MemoryPoint holds a durable answer a workspace or project keeps: a question, its answer and the evidence for it.
type MemoryPoint struct {
	ID           string
	Scope        string
	WorkspaceID  string
	ProjectID    string
	Kind         string
	Question     string
	Answer       string
	Evidence     string
	CreatedAt    string
	UpdatedAt    string
	SupersededBy string
}

// MemoryLink names the relation of one memory point to another.
type MemoryLink struct {
	From string
	Rel  string
	To   string
}

// MemoryStorage owns the memory database of a workspace: the points, their links and the full-text index.
type MemoryStorage struct {
	db DB
}

// memorySchema is the memory database's tables: a point, a link and the full-text index over the points.
const memorySchema = `
CREATE TABLE IF NOT EXISTS memory_point (
	id TEXT PRIMARY KEY,
	scope TEXT NOT NULL,
	workspace_id TEXT NOT NULL DEFAULT '',
	project_id TEXT NOT NULL DEFAULT '',
	kind TEXT NOT NULL,
	question TEXT NOT NULL,
	answer TEXT NOT NULL,
	evidence TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	superseded_by TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS memory_link (
	from_id TEXT NOT NULL,
	rel TEXT NOT NULL,
	to_id TEXT NOT NULL,
	PRIMARY KEY (from_id, rel, to_id)
);
CREATE VIRTUAL TABLE IF NOT EXISTS memory_fts USING fts5(id UNINDEXED, question, answer);
`

// OpenMemory opens the memory database at path, making its directory and tables.
func OpenMemory(ctx context.Context, path string) (*MemoryStorage, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	db, err := Open(path)
	if err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, memorySchema); err != nil {
		db.Close()
		return nil, err
	}
	return &MemoryStorage{db: db}, nil
}

// Close closes the memory database.
func (m *MemoryStorage) Close() error {
	return m.db.Close()
}

// Add writes a point, indexed for search, and answers it with its ID and stamps.
func (m *MemoryStorage) Add(ctx context.Context, point MemoryPoint) (MemoryPoint, error) {
	if point.ID == "" {
		point.ID = model.NewID()
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if point.CreatedAt == "" {
		point.CreatedAt = now
	}
	point.UpdatedAt = now
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return point, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO memory_point
		(id, scope, workspace_id, project_id, kind, question, answer, evidence, created_at, updated_at, superseded_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '')`,
		point.ID, point.Scope, point.WorkspaceID, point.ProjectID, point.Kind,
		point.Question, point.Answer, point.Evidence, point.CreatedAt, point.UpdatedAt)
	if err != nil {
		return point, err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO memory_fts (id, question, answer) VALUES (?, ?, ?)", point.ID, point.Question, point.Answer); err != nil {
		return point, err
	}
	return point, tx.Commit()
}

// Ask returns up to limit points that match query, best first, a superseded point never.
func (m *MemoryStorage) Ask(ctx context.Context, query string, limit int) ([]MemoryPoint, error) {
	terms := memoryTerms(query)
	if terms == "" {
		return nil, nil
	}
	if limit <= 0 {
		limit = 5
	}
	rows, err := m.db.QueryContext(ctx, `SELECT p.id, p.scope, p.workspace_id, p.project_id, p.kind, p.question,
		p.answer, p.evidence, p.created_at, p.updated_at, p.superseded_by
		FROM memory_fts f JOIN memory_point p ON p.id = f.id
		WHERE memory_fts MATCH ? AND p.superseded_by = ''
		ORDER BY f.rank LIMIT ?`, terms, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MemoryPoint
	for rows.Next() {
		point, err := scanMemoryPoint(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, point)
	}
	return out, rows.Err()
}

// Show returns one point with the links that name it or leave it.
func (m *MemoryStorage) Show(ctx context.Context, id string) (MemoryPoint, []MemoryLink, error) {
	row := m.db.QueryRowContext(ctx, `SELECT id, scope, workspace_id, project_id, kind, question,
		answer, evidence, created_at, updated_at, superseded_by FROM memory_point WHERE id = ?`, id)
	point, err := scanMemoryPoint(row)
	if err != nil {
		return point, nil, notFound(err)
	}
	links, err := m.links(ctx, id)
	return point, links, err
}

// Related returns the points one link away from id.
func (m *MemoryStorage) Related(ctx context.Context, id string) ([]MemoryPoint, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT id, scope, workspace_id, project_id, kind, question,
		answer, evidence, created_at, updated_at, superseded_by FROM memory_point
		WHERE superseded_by = '' AND id IN (
			SELECT to_id FROM memory_link WHERE from_id = ?
			UNION SELECT from_id FROM memory_link WHERE to_id = ?
		) ORDER BY question`, id, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MemoryPoint
	for rows.Next() {
		point, err := scanMemoryPoint(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, point)
	}
	return out, rows.Err()
}

// Link writes a relation between two points, once.
func (m *MemoryStorage) Link(ctx context.Context, from, rel, to string) error {
	_, err := m.db.ExecContext(ctx, "INSERT OR IGNORE INTO memory_link (from_id, rel, to_id) VALUES (?, ?, ?)", from, rel, to)
	return err
}

// Supersede marks old as answered by next, which keeps it out of Ask.
func (m *MemoryStorage) Supersede(ctx context.Context, old, next string) error {
	_, err := m.db.ExecContext(ctx, "UPDATE memory_point SET superseded_by = ?, updated_at = ? WHERE id = ?",
		next, time.Now().UTC().Format(time.RFC3339), old)
	return err
}

// links returns the links of a point in either direction.
func (m *MemoryStorage) links(ctx context.Context, id string) ([]MemoryLink, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT from_id, rel, to_id FROM memory_link
		WHERE from_id = ? OR to_id = ? ORDER BY rel, from_id, to_id`, id, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MemoryLink
	for rows.Next() {
		var link MemoryLink
		if err := rows.Scan(&link.From, &link.Rel, &link.To); err != nil {
			return nil, err
		}
		out = append(out, link)
	}
	return out, rows.Err()
}

// scanner is what Scan memorizes a row's pointer arguments for.
type scanner interface {
	Scan(dest ...any) error
}

// scanMemoryPoint scans the eleven columns of a memory_point, in schema order.
func scanMemoryPoint(row scanner) (MemoryPoint, error) {
	var point MemoryPoint
	err := row.Scan(&point.ID, &point.Scope, &point.WorkspaceID, &point.ProjectID, &point.Kind,
		&point.Question, &point.Answer, &point.Evidence, &point.CreatedAt, &point.UpdatedAt, &point.SupersededBy)
	return point, err
}

// memoryTerms turns a question into an FTS5 query of quoted words, "" for no words.
func memoryTerms(query string) string {
	fields := strings.Fields(query)
	terms := make([]string, 0, len(fields))
	for _, field := range fields {
		field = strings.ReplaceAll(field, `"`, `""`)
		terms = append(terms, `"`+field+`"`)
	}
	return strings.Join(terms, " ")
}
