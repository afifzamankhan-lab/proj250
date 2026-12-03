// Package classroom - Authored by Afif Zaman Khan (2023331020) - Day 7
package classroom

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

var ErrPostNotFound = errors.New("post not found")

// Store: PostgresStore in production, MemoryStore (JSON file) locally.
type Store interface {
	// SaveSession replaces the attendance of one class day (offering + date).
	SaveSession(ctx context.Context, s Session) error
	// Sessions returns every marked day of one offering, oldest first.
	Sessions(ctx context.Context, offeringID string) ([]Session, error)

	CreatePost(ctx context.Context, p *Post) error
	// Posts returns the posts of the given offerings, newest first.
	Posts(ctx context.Context, offeringIDs []string, limit int) ([]Post, error)
	FindPost(ctx context.Context, id string) (*Post, error)
	DeletePost(ctx context.Context, id string) error
}

// ─── MemoryStore ─────────────────────────────────────────────────────────────

type MemoryStore struct {
	mu       sync.Mutex
	filePath string
	data     memoryData
}

type memoryData struct {
	Sessions map[string]Session  `json:"sessions"` // key: offeringID + "|" + date
	Posts    map[string]diskPost `json:"posts"`
}

// diskPost keeps AuthorID, which Post hides from JSON responses.
type diskPost struct {
	Post
	AuthorID string `json:"author_id"`
}

func NewMemoryStore(filePath string) *MemoryStore {
	m := &MemoryStore{filePath: filePath}
	if filePath != "" {
		if raw, err := os.ReadFile(filePath); err == nil {
			_ = json.Unmarshal(raw, &m.data)
		}
	}
	if m.data.Sessions == nil {
		m.data.Sessions = map[string]Session{}
	}
	if m.data.Posts == nil {
		m.data.Posts = map[string]diskPost{}
	}
	return m
}

func (m *MemoryStore) saveLocked() {
	if m.filePath == "" {
		return
	}
	if raw, err := json.MarshalIndent(m.data, "", "  "); err == nil {
		_ = os.MkdirAll(filepath.Dir(m.filePath), 0o755)
		_ = os.WriteFile(m.filePath, raw, 0o600)
	}
}

func (m *MemoryStore) SaveSession(_ context.Context, s Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data.Sessions[s.OfferingID+"|"+s.Date] = s
	m.saveLocked()
	return nil
}

func (m *MemoryStore) Sessions(_ context.Context, offeringID string) ([]Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Session
	for _, s := range m.data.Sessions {
		if s.OfferingID == offeringID {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out, nil
}

func (m *MemoryStore) CreatePost(_ context.Context, p *Post) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p.ID = uuid.NewString()
	p.CreatedAt = time.Now()
	m.data.Posts[p.ID] = diskPost{Post: *p, AuthorID: p.AuthorID}
	m.saveLocked()
	return nil
}

func (m *MemoryStore) Posts(_ context.Context, offeringIDs []string, limit int) ([]Post, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	wanted := map[string]bool{}
	for _, id := range offeringIDs {
		wanted[id] = true
	}
	var out []Post
	for _, d := range m.data.Posts {
		if wanted[d.OfferingID] {
			p := d.Post
			p.AuthorID = d.AuthorID
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (m *MemoryStore) FindPost(_ context.Context, id string) (*Post, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.data.Posts[id]
	if !ok {
		return nil, ErrPostNotFound
	}
	p := d.Post
	p.AuthorID = d.AuthorID
	return &p, nil
}

func (m *MemoryStore) DeletePost(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.data.Posts[id]; !ok {
		return ErrPostNotFound
	}
	delete(m.data.Posts, id)
	m.saveLocked()
	return nil
}

// ─── PostgresStore ───────────────────────────────────────────────────────────
// Tables: class_attendance and class_posts (migrations/000004_day7_classroom.up.sql).
// Every query uses $1, $2 placeholders, so there is no SQL injection.

type PostgresStore struct {
	db *db.DB
}

func NewPostgresStore(database *db.DB) *PostgresStore {
	return &PostgresStore{db: database}
}

// SaveSession runs in ONE transaction: delete the old marks of that day, insert
// the new ones. If anything fails, nothing is changed (no half-saved attendance).
func (s *PostgresStore) SaveSession(ctx context.Context, sess Session) error {
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM class_attendance WHERE offering_id = $1 AND class_date = $2`,
		sess.OfferingID, sess.Date); err != nil {
		return err
	}
	insert := func(reg string, present bool) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO class_attendance (offering_id, class_date, reg_no, present, marked_by_name)
			VALUES ($1, $2, $3, $4, $5)`, sess.OfferingID, sess.Date, reg, present, sess.MarkedByName)
		return err
	}
	for _, reg := range sess.Present {
		if err := insert(reg, true); err != nil {
			return err
		}
	}
	for _, reg := range sess.Absent {
		if err := insert(reg, false); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *PostgresStore) Sessions(ctx context.Context, offeringID string) ([]Session, error) {
	rows, err := s.db.Pool.Query(ctx, `
		SELECT to_char(class_date, 'YYYY-MM-DD'), reg_no, present, marked_by_name, marked_at
		FROM class_attendance WHERE offering_id = $1
		ORDER BY class_date, reg_no`, offeringID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Session
	for rows.Next() {
		var date, reg, by string
		var present bool
		var at time.Time
		if err := rows.Scan(&date, &reg, &present, &by, &at); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].Date != date {
			out = append(out, Session{OfferingID: offeringID, Date: date, MarkedByName: by, MarkedAt: at,
				Present: []string{}, Absent: []string{}})
		}
		last := &out[len(out)-1]
		if present {
			last.Present = append(last.Present, reg)
		} else {
			last.Absent = append(last.Absent, reg)
		}
	}
	return out, rows.Err()
}

const postColumns = `id::text, offering_id, course_code, course_title, kind, title, details, due_date,
	COALESCE(author_id::text, ''), author_name, created_at`

func scanPost(row pgx.Row) (*Post, error) {
	var p Post
	err := row.Scan(&p.ID, &p.OfferingID, &p.CourseCode, &p.CourseTitle, &p.Kind, &p.Title, &p.Details,
		&p.DueDate, &p.AuthorID, &p.AuthorName, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPostNotFound
	}
	return &p, err
}

func (s *PostgresStore) CreatePost(ctx context.Context, p *Post) error {
	return s.db.Pool.QueryRow(ctx, `
		INSERT INTO class_posts (offering_id, course_code, course_title, kind, title, details, due_date, author_id, author_name)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, '')::uuid, $9)
		RETURNING id::text, created_at`,
		p.OfferingID, p.CourseCode, p.CourseTitle, p.Kind, p.Title, p.Details, p.DueDate, p.AuthorID, p.AuthorName,
	).Scan(&p.ID, &p.CreatedAt)
}

func (s *PostgresStore) Posts(ctx context.Context, offeringIDs []string, limit int) ([]Post, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT `+postColumns+` FROM class_posts
		WHERE offering_id = ANY($1) ORDER BY created_at DESC LIMIT $2`, offeringIDs, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Post
	for rows.Next() {
		p, err := scanPost(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (s *PostgresStore) FindPost(ctx context.Context, id string) (*Post, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrPostNotFound
	}
	return scanPost(s.db.Pool.QueryRow(ctx, `SELECT `+postColumns+` FROM class_posts WHERE id = $1`, id))
}

func (s *PostgresStore) DeletePost(ctx context.Context, id string) error {
	tag, err := s.db.Pool.Exec(ctx, `DELETE FROM class_posts WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrPostNotFound
	}
	return nil
}
