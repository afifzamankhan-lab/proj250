// Package labbooking - Authored by Usama (2023331088) - Day 7
package labbooking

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

var ErrNotFound = errors.New("booking not found")

// CheckFunc gets every booking of that day and returns an error if the new
// booking clashes. The store calls it INSIDE its lock / transaction, so two CRs
// pressing "Book" at the same moment can never both get the same slot.
type CheckFunc func(sameDay []Booking) error

type Store interface {
	CreateChecked(ctx context.Context, b *Booking, check CheckFunc) error
	ListByDate(ctx context.Context, date string) ([]Booking, error)
	FindByID(ctx context.Context, id string) (*Booking, error)
	Delete(ctx context.Context, id string) error
}

func sortBookings(list []Booking) {
	sort.Slice(list, func(i, j int) bool {
		if list[i].LabID != list[j].LabID {
			return list[i].LabID < list[j].LabID
		}
		return list[i].Start < list[j].Start
	})
}

// ─── MemoryStore (local) ─────────────────────────────────────────────────────

type MemoryStore struct {
	mu       sync.Mutex
	filePath string
	bookings map[string]diskBooking
}

// diskBooking keeps BookedByID, which Booking hides from JSON responses.
type diskBooking struct {
	Booking
	BookedByID string `json:"booked_by_id"`
}

func NewMemoryStore(filePath string) *MemoryStore {
	m := &MemoryStore{filePath: filePath, bookings: map[string]diskBooking{}}
	if filePath != "" {
		if raw, err := os.ReadFile(filePath); err == nil {
			_ = json.Unmarshal(raw, &m.bookings)
		}
	}
	return m
}

func (m *MemoryStore) saveLocked() {
	if m.filePath == "" {
		return
	}
	if raw, err := json.MarshalIndent(m.bookings, "", "  "); err == nil {
		_ = os.MkdirAll(filepath.Dir(m.filePath), 0o755)
		_ = os.WriteFile(m.filePath, raw, 0o600)
	}
}

func (m *MemoryStore) dayLocked(date string) []Booking {
	var out []Booking
	for _, d := range m.bookings {
		if d.Date == date {
			b := d.Booking
			b.BookedByID = d.BookedByID
			out = append(out, b)
		}
	}
	sortBookings(out)
	return out
}

func (m *MemoryStore) CreateChecked(_ context.Context, b *Booking, check CheckFunc) error {
	m.mu.Lock() // check + insert happen under ONE lock
	defer m.mu.Unlock()
	if err := check(m.dayLocked(b.Date)); err != nil {
		return err
	}
	b.ID = uuid.NewString()
	b.CreatedAt = time.Now()
	m.bookings[b.ID] = diskBooking{Booking: *b, BookedByID: b.BookedByID}
	m.saveLocked()
	return nil
}

func (m *MemoryStore) ListByDate(_ context.Context, date string) ([]Booking, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.dayLocked(date), nil
}

func (m *MemoryStore) FindByID(_ context.Context, id string) (*Booking, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.bookings[id]
	if !ok {
		return nil, ErrNotFound
	}
	b := d.Booking
	b.BookedByID = d.BookedByID
	return &b, nil
}

func (m *MemoryStore) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.bookings[id]; !ok {
		return ErrNotFound
	}
	delete(m.bookings, id)
	m.saveLocked()
	return nil
}

// ─── PostgresStore (production) ──────────────────────────────────────────────
// Table lab_bookings (migrations/000005_day7_labs_discussion.up.sql).

type PostgresStore struct {
	db *db.DB
}

func NewPostgresStore(database *db.DB) *PostgresStore {
	return &PostgresStore{db: database}
}

const bookingColumns = `id::text, lab_id, to_char(booking_date, 'YYYY-MM-DD'), start_time, end_time, batch,
	course_code, purpose, COALESCE(booked_by::text, ''), booked_by_name, booked_by_reg, booked_by_role, created_at`

func scanBooking(row pgx.Row) (*Booking, error) {
	var b Booking
	err := row.Scan(&b.ID, &b.LabID, &b.Date, &b.Start, &b.End, &b.Batch, &b.CourseCode, &b.Purpose,
		&b.BookedByID, &b.BookedByName, &b.BookedByReg, &b.BookedByRole, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &b, err
}

func listRows(rows pgx.Rows) ([]Booking, error) {
	defer rows.Close()
	var out []Booking
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *b)
	}
	return out, rows.Err()
}

// CreateChecked: pg_advisory_xact_lock makes every booking for the SAME DATE
// wait in a queue, so the "is it free?" check and the INSERT cannot be
// interleaved by another request (no race condition / double booking).
func (s *PostgresStore) CreateChecked(ctx context.Context, b *Booking, check CheckFunc) error {
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('lab-booking:' || $1))`, b.Date); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT `+bookingColumns+` FROM lab_bookings WHERE booking_date = $1`, b.Date)
	if err != nil {
		return err
	}
	sameDay, err := listRows(rows)
	if err != nil {
		return err
	}
	if err := check(sameDay); err != nil {
		return err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO lab_bookings (lab_id, booking_date, start_time, end_time, batch, course_code, purpose,
		                          booked_by, booked_by_name, booked_by_reg, booked_by_role)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, '')::uuid, $9, $10, $11)
		RETURNING id::text, created_at`,
		b.LabID, b.Date, b.Start, b.End, b.Batch, b.CourseCode, b.Purpose,
		b.BookedByID, b.BookedByName, b.BookedByReg, b.BookedByRole,
	).Scan(&b.ID, &b.CreatedAt)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *PostgresStore) ListByDate(ctx context.Context, date string) ([]Booking, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT `+bookingColumns+` FROM lab_bookings
		WHERE booking_date = $1 ORDER BY lab_id, start_time`, date)
	if err != nil {
		return nil, err
	}
	return listRows(rows)
}

func (s *PostgresStore) FindByID(ctx context.Context, id string) (*Booking, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrNotFound
	}
	return scanBooking(s.db.Pool.QueryRow(ctx, `SELECT `+bookingColumns+` FROM lab_bookings WHERE id = $1`, id))
}

func (s *PostgresStore) Delete(ctx context.Context, id string) error {
	tag, err := s.db.Pool.Exec(ctx, `DELETE FROM lab_bookings WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
