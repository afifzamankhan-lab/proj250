// Package classroom - course theke student soranoe (Afif Zaman Khan, 2023331020)
//
// course er class list shuru te batch er sob student. kichu student oi
// course e register kore na (pore nibe, ba onno teacher er shathe), tai
// course teacher tader soraite pare, abar ferot o ante pare.
// soranoe student attendance sheet ar report e thake na, ar tar
// "My Class" page theke course ta chole jay.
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

	"github.com/go-chi/chi/v5"

	"sust-cse-portal/internal/db"
	"sust-cse-portal/internal/utils"
)

var ErrNotInBatch = errors.New("this student is not in the batch of this course")

// RemovalStore: kon course theke kon student ke sorano holo.
type RemovalStore interface {
	List(ctx context.Context) (map[string][]string, error) // offering ID -> sorano reg no
	Set(ctx context.Context, offeringID, regNo string, removed bool) error
}

// SetRemovals: course theke student soranor feature chalu kore.
func (s *Service) SetRemovals(store RemovalStore) { s.removals = store }

// removedFrom: offering ID -> sorano reg no er set.
func (s *Service) removedFrom(ctx context.Context) (map[string]map[string]bool, error) {
	out := map[string]map[string]bool{}
	if s.removals == nil {
		return out, nil
	}
	list, err := s.removals.List(ctx)
	if err != nil {
		return nil, err
	}
	for id, regs := range list {
		out[id] = map[string]bool{}
		for _, r := range regs {
			out[id][r] = true
		}
	}
	return out, nil
}

// courseStudents: batch ke bhag kore: je ra ei course ney ar
// jader teacher soraise.
func (s *Service) courseStudents(ctx context.Context, o Offering) (in, removed []Student, err error) {
	all, err := s.roster(ctx, o.Batch)
	if err != nil {
		return nil, nil, err
	}
	gone, err := s.removedFrom(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, st := range all {
		if gone[o.ID][st.RegNo] {
			removed = append(removed, st)
		} else {
			in = append(in, st)
		}
	}
	return in, removed, nil
}

// SetStudentRemoved: ekjon student ke sorai (removed=true) ba ferot ane (false).
// shudhu oi course er teacher (ba developer) korte pare, ar shudhu oi
// course er batch er student er jonno.
func (s *Service) SetStudentRemoved(ctx context.Context, c Caller, offeringID, regNo string, removed bool) error {
	o, err := s.ownedOffering(c, offeringID)
	if err != nil {
		return err
	}
	if s.removals == nil {
		return ErrNoOffering
	}
	regNo = strings.TrimSpace(regNo)
	all, err := s.roster(ctx, o.Batch)
	if err != nil {
		return err
	}
	for _, st := range all {
		if st.RegNo == regNo {
			return s.removals.Set(ctx, o.ID, regNo, removed)
		}
	}
	return ErrNotInBatch
}

// --- HTTP ---

// POST /api/v1/classroom/teacher/offerings/{id}/students/{reg}/remove
func (h *Handler) RemoveStudent(w http.ResponseWriter, r *http.Request) { h.setRemoved(w, r, true) }

// POST /api/v1/classroom/teacher/offerings/{id}/students/{reg}/restore
func (h *Handler) RestoreStudent(w http.ResponseWriter, r *http.Request) { h.setRemoved(w, r, false) }

func (h *Handler) setRemoved(w http.ResponseWriter, r *http.Request, removed bool) {
	err := h.service.SetStudentRemoved(r.Context(), h.callerFromToken(r),
		chi.URLParam(r, "id"), chi.URLParam(r, "reg"), removed)
	switch {
	case err == nil && removed:
		utils.Success(w, http.StatusOK, "Student removed from this course", nil)
	case err == nil:
		utils.Success(w, http.StatusOK, "Student added back to this course", nil)
	case errors.Is(err, ErrNotInBatch):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	default:
		writeErr(w, err, "change the class list")
	}
}

// --- store ---

// MemoryRemovalStore: PostgreSQL chara (JSON file e save).
type MemoryRemovalStore struct {
	mu       sync.Mutex
	filePath string
	data     map[string][]string
}

func NewMemoryRemovalStore(filePath string) *MemoryRemovalStore {
	m := &MemoryRemovalStore{filePath: filePath, data: map[string][]string{}}
	if filePath != "" {
		if raw, err := os.ReadFile(filePath); err == nil {
			_ = json.Unmarshal(raw, &m.data)
		}
	}
	return m
}

func (m *MemoryRemovalStore) List(_ context.Context) (map[string][]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string][]string, len(m.data))
	for k, v := range m.data {
		out[k] = append([]string(nil), v...)
	}
	return out, nil
}

func (m *MemoryRemovalStore) Set(_ context.Context, offeringID, regNo string, removed bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	keep := []string{}
	for _, r := range m.data[offeringID] {
		if r != regNo {
			keep = append(keep, r)
		}
	}
	if removed {
		keep = append(keep, regNo)
	}
	m.data[offeringID] = keep
	if m.filePath != "" {
		if raw, err := json.MarshalIndent(m.data, "", "  "); err == nil {
			_ = os.MkdirAll(filepath.Dir(m.filePath), 0o755)
			_ = os.WriteFile(m.filePath, raw, 0o600)
		}
	}
	return nil
}

// PostgresRemovalStore: course_removals table (migration 000009).
type PostgresRemovalStore struct{ db *db.DB }

func NewPostgresRemovalStore(d *db.DB) *PostgresRemovalStore { return &PostgresRemovalStore{db: d} }

func (s *PostgresRemovalStore) List(ctx context.Context) (map[string][]string, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT offering_id, reg_no FROM course_removals`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var id, reg string
		if err := rows.Scan(&id, &reg); err != nil {
			return nil, err
		}
		out[id] = append(out[id], reg)
	}
	return out, rows.Err()
}

func (s *PostgresRemovalStore) Set(ctx context.Context, offeringID, regNo string, removed bool) error {
	if removed {
		_, err := s.db.Pool.Exec(ctx, `
			INSERT INTO course_removals (offering_id, reg_no) VALUES ($1, $2)
			ON CONFLICT (offering_id, reg_no) DO NOTHING`, offeringID, regNo)
		return err
	}
	_, err := s.db.Pool.Exec(ctx, `DELETE FROM course_removals WHERE offering_id = $1 AND reg_no = $2`, offeringID, regNo)
	return err
}
