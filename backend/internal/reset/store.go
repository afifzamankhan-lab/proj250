// Package reset - Authored by Usama (2023331088) - Day 6
package reset

import (
	"context"
	"errors"
	"sync"
	"time"

	"sust-cse-portal/internal/db"

	"github.com/jackc/pgx/v5"
)

var errNoOTP = errors.New("no active otp")

// OTPRecord is one pending reset code (only its hash is kept).
type OTPRecord struct {
	UserID    string
	OTPHash   string
	Attempts  int
	ExpiresAt time.Time
	CreatedAt time.Time
}

// Store keeps at most ONE active OTP per user: requesting a new code replaces the old one.
type Store interface {
	Save(ctx context.Context, rec OTPRecord) error
	Find(ctx context.Context, userID string) (*OTPRecord, error)
	IncrementAttempts(ctx context.Context, userID string) error
	Delete(ctx context.Context, userID string) error
}

// ─── MemoryStore (local development) ─────────────────────────────────────────

type MemoryStore struct {
	mu   sync.Mutex
	otps map[string]OTPRecord
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{otps: make(map[string]OTPRecord)}
}

func (m *MemoryStore) Save(_ context.Context, rec OTPRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.otps[rec.UserID] = rec
	return nil
}

func (m *MemoryStore) Find(_ context.Context, userID string) (*OTPRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.otps[userID]
	if !ok {
		return nil, errNoOTP
	}
	return &rec, nil
}

func (m *MemoryStore) IncrementAttempts(_ context.Context, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if rec, ok := m.otps[userID]; ok {
		rec.Attempts++
		m.otps[userID] = rec
	}
	return nil
}

func (m *MemoryStore) Delete(_ context.Context, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.otps, userID)
	return nil
}

// ─── PostgresStore (production: Supabase) ────────────────────────────────────

type PostgresStore struct {
	db *db.DB
}

func NewPostgresStore(database *db.DB) *PostgresStore {
	return &PostgresStore{db: database}
}

// Save inserts or replaces the user's OTP ("upsert"), so only the newest code is valid.
func (s *PostgresStore) Save(ctx context.Context, rec OTPRecord) error {
	_, err := s.db.Pool.Exec(ctx, `
		INSERT INTO password_reset_otps (user_id, otp_hash, attempts, expires_at, created_at)
		VALUES ($1, $2, 0, $3, $4)
		ON CONFLICT (user_id) DO UPDATE
		SET otp_hash = EXCLUDED.otp_hash, attempts = 0, expires_at = EXCLUDED.expires_at, created_at = EXCLUDED.created_at`,
		rec.UserID, rec.OTPHash, rec.ExpiresAt, rec.CreatedAt)
	return err
}

func (s *PostgresStore) Find(ctx context.Context, userID string) (*OTPRecord, error) {
	var rec OTPRecord
	err := s.db.Pool.QueryRow(ctx, `
		SELECT user_id::text, otp_hash, attempts, expires_at, created_at
		FROM password_reset_otps WHERE user_id = $1`, userID,
	).Scan(&rec.UserID, &rec.OTPHash, &rec.Attempts, &rec.ExpiresAt, &rec.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errNoOTP
	}
	return &rec, err
}

func (s *PostgresStore) IncrementAttempts(ctx context.Context, userID string) error {
	_, err := s.db.Pool.Exec(ctx, `UPDATE password_reset_otps SET attempts = attempts + 1 WHERE user_id = $1`, userID)
	return err
}

func (s *PostgresStore) Delete(ctx context.Context, userID string) error {
	_, err := s.db.Pool.Exec(ctx, `DELETE FROM password_reset_otps WHERE user_id = $1`, userID)
	return err
}
