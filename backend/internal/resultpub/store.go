// Package resultpub - stores (Afif Zaman Khan, 2023331020)
package resultpub

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"sust-cse-portal/internal/db"
)

// MemoryStore is used without PostgreSQL (saved to a JSON file).
type MemoryStore struct {
	mu       sync.Mutex
	filePath string
	data     memoryData
}

type memoryData struct {
	Results []Published      `json:"results"`
	Notes   map[string]Notes `json:"notes"`
}

func NewMemoryStore(filePath string) *MemoryStore {
	m := &MemoryStore{filePath: filePath, data: memoryData{Notes: map[string]Notes{}}}
	if filePath != "" {
		if raw, err := os.ReadFile(filePath); err == nil {
			_ = json.Unmarshal(raw, &m.data)
		}
	}
	if m.data.Notes == nil {
		m.data.Notes = map[string]Notes{}
	}
	return m
}

func (m *MemoryStore) save() {
	if m.filePath == "" {
		return
	}
	if raw, err := json.MarshalIndent(m.data, "", "  "); err == nil {
		_ = os.MkdirAll(filepath.Dir(m.filePath), 0o755)
		_ = os.WriteFile(m.filePath, raw, 0o600)
	}
}

func (m *MemoryStore) List(_ context.Context) ([]Published, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := append([]Published(nil), m.data.Results...)
	sort.Slice(out, func(i, j int) bool { return out[i].PublishedAt.After(out[j].PublishedAt) })
	return out, nil
}

func (m *MemoryStore) Add(_ context.Context, p *Published) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p.ID = uuid.NewString()
	m.data.Results = append(m.data.Results, *p)
	m.save()
	return nil
}

func (m *MemoryStore) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, p := range m.data.Results {
		if p.ID == id {
			m.data.Results = append(m.data.Results[:i], m.data.Results[i+1:]...)
			m.save()
			return nil
		}
	}
	return ErrNotFound
}

func (m *MemoryStore) GetNotes(_ context.Context, userID string) (Notes, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := m.data.Notes[userID]
	if n.Rows == nil {
		n.Rows = []NoteRow{}
	}
	return n, nil
}

func (m *MemoryStore) SaveNotes(_ context.Context, userID string, n Notes) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data.Notes[userID] = n
	m.save()
	return nil
}

// PostgresStore uses the published_results and result_notes tables (migration 000011).
type PostgresStore struct{ db *db.DB }

func NewPostgresStore(d *db.DB) *PostgresStore { return &PostgresStore{db: d} }

func (s *PostgresStore) List(ctx context.Context) ([]Published, error) {
	rows, err := s.db.Pool.Query(ctx, `
		SELECT id::text, batch, title, pdf_url, published_by, published_at
		FROM published_results ORDER BY published_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Published{}
	for rows.Next() {
		var p Published
		if err := rows.Scan(&p.ID, &p.Batch, &p.Title, &p.PDFURL, &p.PublishedBy, &p.PublishedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *PostgresStore) Add(ctx context.Context, p *Published) error {
	p.ID = uuid.NewString()
	_, err := s.db.Pool.Exec(ctx, `
		INSERT INTO published_results (id, batch, title, pdf_url, published_by, published_at)
		VALUES ($1, $2, $3, $4, $5, $6)`, p.ID, p.Batch, p.Title, p.PDFURL, p.PublishedBy, p.PublishedAt)
	return err
}

func (s *PostgresStore) Delete(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrNotFound
	}
	tag, err := s.db.Pool.Exec(ctx, `DELETE FROM published_results WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) GetNotes(ctx context.Context, userID string) (Notes, error) {
	n := Notes{Rows: []NoteRow{}}
	var raw []byte
	err := s.db.Pool.QueryRow(ctx, `SELECT notes FROM result_notes WHERE user_id = $1`, userID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return n, nil
	}
	if err != nil {
		return n, err
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return n, err
	}
	if n.Rows == nil {
		n.Rows = []NoteRow{}
	}
	return n, nil
}

func (s *PostgresStore) SaveNotes(ctx context.Context, userID string, n Notes) error {
	raw, err := json.Marshal(n)
	if err != nil {
		return err
	}
	_, err = s.db.Pool.Exec(ctx, `
		INSERT INTO result_notes (user_id, notes, updated_at) VALUES ($1, $2, NOW())
		ON CONFLICT (user_id) DO UPDATE SET notes = EXCLUDED.notes, updated_at = NOW()`, userID, raw)
	return err
}
