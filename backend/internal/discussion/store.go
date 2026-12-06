// Package discussion - Authored by Usama (2023331088) - Day 7
package discussion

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

type Store interface {
	Create(ctx context.Context, m *Message) error
	Latest(ctx context.Context, channelID string, limit int) ([]Message, error) // oldest first
	Find(ctx context.Context, id string) (*Message, error)
	Delete(ctx context.Context, id string) error
}

// ─── MemoryStore (local) ─────────────────────────────────────────────────────

type MemoryStore struct {
	mu       sync.Mutex
	filePath string
	messages map[string]diskMessage
}

type diskMessage struct {
	Message
	AuthorID string `json:"author_id"`
}

func NewMemoryStore(filePath string) *MemoryStore {
	m := &MemoryStore{filePath: filePath, messages: map[string]diskMessage{}}
	if filePath != "" {
		if raw, err := os.ReadFile(filePath); err == nil {
			_ = json.Unmarshal(raw, &m.messages)
		}
	}
	return m
}

func (m *MemoryStore) saveLocked() {
	if m.filePath == "" {
		return
	}
	if raw, err := json.MarshalIndent(m.messages, "", "  "); err == nil {
		_ = os.MkdirAll(filepath.Dir(m.filePath), 0o755)
		_ = os.WriteFile(m.filePath, raw, 0o600)
	}
}

func (m *MemoryStore) Create(_ context.Context, msg *Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	msg.ID = uuid.NewString()
	msg.CreatedAt = time.Now()
	m.messages[msg.ID] = diskMessage{Message: *msg, AuthorID: msg.AuthorID}
	m.saveLocked()
	return nil
}

func (m *MemoryStore) Latest(_ context.Context, channelID string, limit int) ([]Message, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Message
	for _, d := range m.messages {
		if d.ChannelID == channelID {
			msg := d.Message
			msg.AuthorID = d.AuthorID
			out = append(out, msg)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	if len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out, nil
}

func (m *MemoryStore) Find(_ context.Context, id string) (*Message, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.messages[id]
	if !ok {
		return nil, ErrMessageNotFound
	}
	msg := d.Message
	msg.AuthorID = d.AuthorID
	return &msg, nil
}

func (m *MemoryStore) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.messages[id]; !ok {
		return ErrMessageNotFound
	}
	delete(m.messages, id)
	m.saveLocked()
	return nil
}

// ─── PostgresStore (production) ──────────────────────────────────────────────

type PostgresStore struct {
	db *db.DB
}

func NewPostgresStore(database *db.DB) *PostgresStore {
	return &PostgresStore{db: database}
}

const msgColumns = `id::text, channel_id, body, COALESCE(author_id::text, ''), author_name, author_role, author_reg, is_cr, created_at`

func scanMessage(row pgx.Row) (*Message, error) {
	var m Message
	err := row.Scan(&m.ID, &m.ChannelID, &m.Body, &m.AuthorID, &m.AuthorName, &m.AuthorRole, &m.AuthorReg, &m.IsCR, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrMessageNotFound
	}
	return &m, err
}

func (s *PostgresStore) Create(ctx context.Context, m *Message) error {
	return s.db.Pool.QueryRow(ctx, `
		INSERT INTO discussion_messages (channel_id, body, author_id, author_name, author_role, author_reg, is_cr)
		VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5, $6, $7)
		RETURNING id::text, created_at`,
		m.ChannelID, m.Body, m.AuthorID, m.AuthorName, m.AuthorRole, m.AuthorReg, m.IsCR,
	).Scan(&m.ID, &m.CreatedAt)
}

// Latest: newest `limit` messages, then reversed so the chat reads top to bottom.
func (s *PostgresStore) Latest(ctx context.Context, channelID string, limit int) ([]Message, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT `+msgColumns+` FROM discussion_messages
		WHERE channel_id = $1 ORDER BY created_at DESC LIMIT $2`, channelID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append([]Message{*m}, out...)
	}
	return out, rows.Err()
}

func (s *PostgresStore) Find(ctx context.Context, id string) (*Message, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrMessageNotFound
	}
	return scanMessage(s.db.Pool.QueryRow(ctx, `SELECT `+msgColumns+` FROM discussion_messages WHERE id = $1`, id))
}

func (s *PostgresStore) Delete(ctx context.Context, id string) error {
	tag, err := s.db.Pool.Exec(ctx, `DELETE FROM discussion_messages WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrMessageNotFound
	}
	return nil
}
