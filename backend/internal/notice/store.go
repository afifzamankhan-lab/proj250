// Package notice - Authored by Afif Zaman Khan (2023331020) - Day 6
package notice

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"sust-cse-portal/internal/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("notice not found")

// Store is the storage the Service talks to (same idea as auth.Store):
// PostgresStore for production, MemoryStore when no database is configured.
type Store interface {
	Create(ctx context.Context, n *Notice) error
	// List returns notices for one batch PLUS notices sent to "all".
	// batch == "" means every notice (used for teachers/admins).
	List(ctx context.Context, batch string, limit int) ([]Notice, error)
	FindByID(ctx context.Context, id string) (*Notice, error)
	Delete(ctx context.Context, id string) error
}

// sortFeed puts urgent notices first, then newest first.
func sortFeed(list []Notice) {
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].IsUrgent != list[j].IsUrgent {
			return list[i].IsUrgent
		}
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})
}

// ─── MemoryStore (local development) ─────────────────────────────────────────

type MemoryStore struct {
	mu       sync.Mutex
	filePath string // optional: save notices as JSON so they survive a restart
	notices  map[string]*Notice
}

func NewMemoryStore(filePath string) *MemoryStore {
	m := &MemoryStore{filePath: filePath, notices: make(map[string]*Notice)}
	if filePath != "" {
		if data, err := os.ReadFile(filePath); err == nil {
			var list []diskNotice
			if json.Unmarshal(data, &list) == nil {
				for _, d := range list {
					n := d.Notice
					n.AuthorID = d.AuthorID
					m.notices[n.ID] = &n
				}
			}
		}
	}
	return m
}

// diskNotice includes AuthorID, which Notice hides from JSON responses.
type diskNotice struct {
	Notice
	AuthorID string `json:"author_id"`
}

func (m *MemoryStore) saveLocked() {
	if m.filePath == "" {
		return
	}
	list := make([]diskNotice, 0, len(m.notices))
	for _, n := range m.notices {
		list = append(list, diskNotice{Notice: *n, AuthorID: n.AuthorID})
	}
	if data, err := json.MarshalIndent(list, "", "  "); err == nil {
		_ = os.MkdirAll(filepath.Dir(m.filePath), 0o755)
		_ = os.WriteFile(m.filePath, data, 0o600)
	}
}

func (m *MemoryStore) Create(_ context.Context, n *Notice) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	n.ID = uuid.NewString()
	n.CreatedAt = time.Now()
	cp := *n
	m.notices[n.ID] = &cp
	m.saveLocked()
	return nil
}

func (m *MemoryStore) List(_ context.Context, batch string, limit int) ([]Notice, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Notice
	for _, n := range m.notices {
		if batch == "" || n.TargetBatch == "all" || n.TargetBatch == batch {
			out = append(out, *n)
		}
	}
	sortFeed(out)
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (m *MemoryStore) FindByID(_ context.Context, id string) (*Notice, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n, ok := m.notices[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *n
	return &cp, nil
}

func (m *MemoryStore) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.notices[id]; !ok {
		return ErrNotFound
	}
	delete(m.notices, id)
	m.saveLocked()
	return nil
}

// ─── PostgresStore (production: Supabase) ────────────────────────────────────

type PostgresStore struct {
	db *db.DB
}

func NewPostgresStore(database *db.DB) *PostgresStore {
	return &PostgresStore{db: database}
}

const noticeColumns = `id::text, title, content, category, target_batch, is_urgent,
	COALESCE(posted_by::text, ''), author_name, author_reg_no, target_role, created_at`

func scanNotice(row pgx.Row) (*Notice, error) {
	var n Notice
	err := row.Scan(&n.ID, &n.Title, &n.Content, &n.Category, &n.TargetBatch, &n.IsUrgent,
		&n.AuthorID, &n.AuthorName, &n.AuthorRegNo, &n.AuthorRole, &n.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &n, err
}

// All queries use $1, $2 placeholders: user text is never glued into the SQL string,
// so SQL injection is impossible here.
func (s *PostgresStore) Create(ctx context.Context, n *Notice) error {
	// target_role (an existing column) stores the author's role, e.g. "student" (CR) or "teacher".
	return s.db.Pool.QueryRow(ctx, `
		INSERT INTO notices (title, content, category, target_batch, is_urgent, posted_by, author_name, author_reg_no, target_role)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, '')::uuid, $7, $8, $9)
		RETURNING id::text, created_at`,
		n.Title, n.Content, n.Category, n.TargetBatch, n.IsUrgent, n.AuthorID, n.AuthorName, n.AuthorRegNo, n.AuthorRole,
	).Scan(&n.ID, &n.CreatedAt)
}

func (s *PostgresStore) List(ctx context.Context, batch string, limit int) ([]Notice, error) {
	rows, err := s.db.Pool.Query(ctx, `
		SELECT `+noticeColumns+` FROM notices
		WHERE $1 = '' OR target_batch = 'all' OR target_batch = $1
		ORDER BY is_urgent DESC, created_at DESC
		LIMIT $2`, batch, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Notice
	for rows.Next() {
		n, err := scanNotice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *n)
	}
	return out, rows.Err()
}

func (s *PostgresStore) FindByID(ctx context.Context, id string) (*Notice, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrNotFound
	}
	return scanNotice(s.db.Pool.QueryRow(ctx, `SELECT `+noticeColumns+` FROM notices WHERE id = $1`, id))
}

func (s *PostgresStore) Delete(ctx context.Context, id string) error {
	tag, err := s.db.Pool.Exec(ctx, `DELETE FROM notices WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
