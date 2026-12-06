// Package classroom - Course allocation (Afif Zaman Khan, 2023331020)
//
// Course teachers change every year. The developer account decides which
// (approved) teacher teaches which course; the choice is saved in the
// database (course_assignments) and overrides DefaultOfferings.
package classroom

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"sust-cse-portal/internal/db"
	"sust-cse-portal/internal/utils"
)

var (
	ErrNotDeveloper   = errors.New("only the developer account can allocate courses")
	ErrUnknownTeacher = errors.New("choose an approved teacher")
)

const allocationCacheFor = 15 * time.Second

// Assignment = who teaches one offering now.
type Assignment struct {
	TeacherEmail string `json:"teacher_email"`
	TeacherName  string `json:"teacher_name"`
}

// AllocationStore keeps the developer's choices.
type AllocationStore interface {
	List(ctx context.Context) (map[string]Assignment, error) // key: offering ID
	Set(ctx context.Context, offeringID string, a Assignment) error
}

// Teacher is one approved teacher the developer can pick.
type Teacher struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// TeacherListFunc returns approved teachers (from the auth store).
type TeacherListFunc func(ctx context.Context) ([]Teacher, error)

// allocState is kept on the Service.
type allocState struct {
	store    AllocationStore
	teachers TeacherListFunc
	mu       sync.Mutex
	cache    map[string]Assignment
	cachedAt time.Time
}

// SetAllocations turns on course allocation by the developer.
func (s *Service) SetAllocations(store AllocationStore, teachers TeacherListFunc) {
	s.alloc = &allocState{store: store, teachers: teachers}
}

// currentOfferings = DefaultOfferings with the developer's changes applied.
func (s *Service) currentOfferings() []Offering {
	if s.alloc == nil {
		return s.offerings
	}
	a := s.alloc
	a.mu.Lock()
	if a.cache == nil || time.Since(a.cachedAt) > allocationCacheFor {
		if m, err := a.store.List(context.Background()); err == nil {
			a.cache, a.cachedAt = m, time.Now()
		}
	}
	overrides := a.cache
	a.mu.Unlock()

	out := make([]Offering, len(s.offerings))
	copy(out, s.offerings)
	for i := range out {
		if as, ok := overrides[out[i].ID]; ok {
			out[i].TeacherEmail, out[i].TeacherName = as.TeacherEmail, as.TeacherName
		}
	}
	return out
}

// AllocationRow is one course in the developer's allocation table.
type AllocationRow struct {
	Offering
	TeacherEmailShown string `json:"teacher_email"` // shown to the developer only
}

type AllocationView struct {
	Courses  []AllocationRow `json:"courses"`
	Teachers []Teacher       `json:"teachers"`
}

func (s *Service) Allocations(ctx context.Context, c Caller) (*AllocationView, error) {
	if c.Role != "admin" {
		return nil, ErrNotDeveloper
	}
	view := &AllocationView{Courses: []AllocationRow{}, Teachers: []Teacher{}}
	for _, o := range s.currentOfferings() {
		view.Courses = append(view.Courses, AllocationRow{Offering: o, TeacherEmailShown: o.TeacherEmail})
	}
	if s.alloc != nil {
		t, err := s.alloc.teachers(ctx)
		if err != nil {
			return nil, err
		}
		view.Teachers = t
	}
	return view, nil
}

// Allocate gives one course to an approved teacher.
func (s *Service) Allocate(ctx context.Context, c Caller, offeringID, teacherEmail string) error {
	if c.Role != "admin" {
		return ErrNotDeveloper
	}
	if s.alloc == nil {
		return ErrNotDeveloper
	}
	found := false
	for _, o := range s.offerings {
		if o.ID == offeringID {
			found = true
		}
	}
	if !found {
		return ErrNoOffering
	}
	teachers, err := s.alloc.teachers(ctx)
	if err != nil {
		return err
	}
	for _, t := range teachers {
		if strings.EqualFold(t.Email, strings.TrimSpace(teacherEmail)) {
			if err := s.alloc.store.Set(ctx, offeringID, Assignment{TeacherEmail: t.Email, TeacherName: t.Name}); err != nil {
				return err
			}
			s.alloc.mu.Lock()
			s.alloc.cache = nil // this instance sees the change at once
			s.alloc.mu.Unlock()
			return nil
		}
	}
	return ErrUnknownTeacher
}

// ─── HTTP ────────────────────────────────────────────────────────────────────

// GET /api/v1/classroom/allocations (developer)
func (h *Handler) Allocations(w http.ResponseWriter, r *http.Request) {
	v, err := h.service.Allocations(r.Context(), h.callerFromToken(r))
	if errors.Is(err, ErrNotDeveloper) {
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
		return
	}
	if err != nil {
		writeErr(w, err, "load course allocation")
		return
	}
	utils.Success(w, http.StatusOK, "Course allocation", v)
}

// PUT /api/v1/classroom/allocations/{id} (developer) body {"teacher_email": "..."}
func (h *Handler) Allocate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		TeacherEmail string `json:"teacher_email"`
	}
	if err := decodeStrict(r, &body); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	err := h.service.Allocate(r.Context(), h.callerFromToken(r), chi.URLParam(r, "id"), body.TeacherEmail)
	switch {
	case err == nil:
		utils.Success(w, http.StatusOK, "Course allocated", nil)
	case errors.Is(err, ErrNotDeveloper):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrUnknownTeacher):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	default:
		writeErr(w, err, "allocate course")
	}
}

// ─── Stores ──────────────────────────────────────────────────────────────────

type MemoryAllocationStore struct {
	mu       sync.Mutex
	filePath string
	data     map[string]Assignment
}

func NewMemoryAllocationStore(filePath string) *MemoryAllocationStore {
	m := &MemoryAllocationStore{filePath: filePath, data: map[string]Assignment{}}
	if filePath != "" {
		if raw, err := os.ReadFile(filePath); err == nil {
			_ = json.Unmarshal(raw, &m.data)
		}
	}
	return m
}

func (m *MemoryAllocationStore) List(_ context.Context) (map[string]Assignment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]Assignment, len(m.data))
	for k, v := range m.data {
		out[k] = v
	}
	return out, nil
}

func (m *MemoryAllocationStore) Set(_ context.Context, id string, a Assignment) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[id] = a
	if m.filePath != "" {
		if raw, err := json.MarshalIndent(m.data, "", "  "); err == nil {
			_ = os.MkdirAll(filepath.Dir(m.filePath), 0o755)
			_ = os.WriteFile(m.filePath, raw, 0o600)
		}
	}
	return nil
}

type PostgresAllocationStore struct{ db *db.DB }

func NewPostgresAllocationStore(d *db.DB) *PostgresAllocationStore {
	return &PostgresAllocationStore{db: d}
}

func (s *PostgresAllocationStore) List(ctx context.Context) (map[string]Assignment, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT offering_id, teacher_email, teacher_name FROM course_assignments`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Assignment{}
	for rows.Next() {
		var id string
		var a Assignment
		if err := rows.Scan(&id, &a.TeacherEmail, &a.TeacherName); err != nil {
			return nil, err
		}
		out[id] = a
	}
	return out, rows.Err()
}

func (s *PostgresAllocationStore) Set(ctx context.Context, id string, a Assignment) error {
	_, err := s.db.Pool.Exec(ctx, `
		INSERT INTO course_assignments (offering_id, teacher_email, teacher_name, updated_at) VALUES ($1, $2, $3, NOW())
		ON CONFLICT (offering_id) DO UPDATE SET teacher_email = EXCLUDED.teacher_email, teacher_name = EXCLUDED.teacher_name, updated_at = NOW()
	`, id, a.TeacherEmail, a.TeacherName)
	return err
}
