// Package admin - Authored by Afif Zaman Khan (2023331020) - Day 8
// Admin Panel: see every account, how many users each batch has, and unlock
// accounts that got locked after 5 wrong passwords.
//
// Security: the router only lets role "admin" in (RequireRoles), and the admin
// account itself can only be created by the server seed, never from the API.
package admin

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"sust-cse-portal/internal/auth"
	"sust-cse-portal/internal/utils"

	"github.com/go-chi/chi/v5"
)

// UserStore is the small part of auth.Store the admin panel needs.
type UserStore interface {
	ListUsers(ctx context.Context) ([]auth.UserRecord, error)
	FindByID(ctx context.Context, userID string) (*auth.UserRecord, error)
	SetLoginFailures(ctx context.Context, userID string, attempts int, lockedUntil *time.Time) error
}

// UserRow is one line in the admin's user table. No password hash is ever sent.
type UserRow struct {
	ID             string    `json:"id"`
	Email          string    `json:"email"`
	Role           string    `json:"role"`
	Name           string    `json:"name"`
	RegNo          string    `json:"reg_no,omitempty"`
	Batch          string    `json:"batch,omitempty"`
	Locked         bool      `json:"locked"`
	FailedAttempts int       `json:"failed_attempts"`
	CreatedAt      time.Time `json:"created_at"`
}

// Overview is the numbers on the admin's first page.
type Overview struct {
	TotalUsers int            `json:"total_users"`
	ByRole     map[string]int `json:"by_role"`
	ByBatch    map[string]int `json:"students_by_batch"`
	Locked     int            `json:"locked_accounts"`
}

type Handler struct {
	store UserStore
	now   func() time.Time
}

func NewHandler(store UserStore) *Handler {
	return &Handler{store: store, now: time.Now}
}

func (h *Handler) toRow(u auth.UserRecord) UserRow {
	row := UserRow{
		ID: u.ID, Email: u.Email, Role: u.Role, Name: "Department Admin",
		FailedAttempts: u.FailedAttempts, CreatedAt: u.CreatedAt,
		Locked: u.LockedUntil != nil && u.LockedUntil.After(h.now()),
	}
	switch {
	case u.Student != nil:
		row.Name, row.RegNo, row.Batch = u.Student.FullName, u.Student.RegNo, u.Student.Batch
	case u.Teacher != nil:
		row.Name = u.Teacher.FullName
	}
	return row
}

// GET /api/v1/admin/overview
func (h *Handler) Overview(w http.ResponseWriter, r *http.Request) {
	users, err := h.store.ListUsers(r.Context())
	if err != nil {
		log.Printf("admin overview error: %v", err)
		utils.Error(w, http.StatusInternalServerError, "Could not load users", nil)
		return
	}
	ov := Overview{TotalUsers: len(users), ByRole: map[string]int{}, ByBatch: map[string]int{}}
	for _, u := range users {
		row := h.toRow(u)
		ov.ByRole[row.Role]++
		if row.Batch != "" {
			ov.ByBatch[row.Batch]++
		}
		if row.Locked {
			ov.Locked++
		}
	}
	utils.Success(w, http.StatusOK, "Admin overview", ov)
}

// GET /api/v1/admin/users?role=student&batch=2023&q=afif
func (h *Handler) Users(w http.ResponseWriter, r *http.Request) {
	users, err := h.store.ListUsers(r.Context())
	if err != nil {
		log.Printf("admin users error: %v", err)
		utils.Error(w, http.StatusInternalServerError, "Could not load users", nil)
		return
	}
	role := r.URL.Query().Get("role")
	batch := r.URL.Query().Get("batch")
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))

	rows := []UserRow{}
	for _, u := range users {
		row := h.toRow(u)
		if role != "" && row.Role != role {
			continue
		}
		if batch != "" && row.Batch != batch {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(row.Name+" "+row.Email+" "+row.RegNo), q) {
			continue
		}
		rows = append(rows, row)
	}
	// Locked accounts first, then by role and reg no / email.
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Locked != rows[j].Locked {
			return rows[i].Locked
		}
		if rows[i].Role != rows[j].Role {
			return rows[i].Role < rows[j].Role
		}
		return rows[i].RegNo+rows[i].Email < rows[j].RegNo+rows[j].Email
	})
	utils.Success(w, http.StatusOK, "Users retrieved", rows)
}

// POST /api/v1/admin/users/{id}/unlock — clears the wrong-password counter and the lock.
func (h *Handler) Unlock(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, err := h.store.FindByID(r.Context(), id); err != nil {
		if errors.Is(err, auth.ErrUserNotFound) {
			utils.Error(w, http.StatusNotFound, "User not found", nil)
			return
		}
		utils.Error(w, http.StatusBadRequest, "Invalid user id", nil)
		return
	}
	if err := h.store.SetLoginFailures(r.Context(), id, 0, nil); err != nil {
		log.Printf("admin unlock error: %v", err)
		utils.Error(w, http.StatusInternalServerError, "Could not unlock the account", nil)
		return
	}
	utils.Success(w, http.StatusOK, "Account unlocked", nil)
}
