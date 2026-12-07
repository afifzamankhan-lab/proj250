package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sust-cse-portal/internal/auth"

	"github.com/go-chi/chi/v5"
)

func newTestStore(t *testing.T) *auth.MemoryStore {
	t.Helper()
	store := auth.NewPersistentMemoryStore(filepath.Join(t.TempDir(), "auth.json"))
	auth.SeedDemoStudents(context.Background(), store)
	auth.SeedTeachers(context.Background(), store, "Teacher@123")
	auth.SeedDemoAdmin(context.Background(), store, "Admin@123")
	return store
}

func decode(t *testing.T, rec *httptest.ResponseRecorder, v interface{}) {
	t.Helper()
	var body struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(body.Data, v); err != nil {
		t.Fatal(err)
	}
}

func TestOverviewCountsRolesAndBatches(t *testing.T) {
	h := NewHandler(newTestStore(t))
	rec := httptest.NewRecorder()
	h.Overview(rec, httptest.NewRequest(http.MethodGet, "/admin/overview", nil))
	var ov Overview
	decode(t, rec, &ov)
	if ov.ByRole["admin"] != 1 || ov.ByRole["teacher"] != 5 {
		t.Fatalf("roles = %v, want 1 admin and 5 teachers", ov.ByRole)
	}
	if ov.ByBatch["2023"] == 0 {
		t.Fatalf("batch 2023 should have students: %v", ov.ByBatch)
	}
}

func TestUsersFilterAndNoPasswordHash(t *testing.T) {
	h := NewHandler(newTestStore(t))
	rec := httptest.NewRecorder()
	h.Users(rec, httptest.NewRequest(http.MethodGet, "/admin/users?role=student&batch=2023&q=afif", nil))
	var rows []UserRow
	decode(t, rec, &rows)
	if len(rows) != 1 || rows[0].RegNo != "2023331020" {
		t.Fatalf("got %+v, want only Afif", rows)
	}
	if strings.Contains(rec.Body.String(), "$2a$") {
		t.Fatal("password hash leaked in the response")
	}
}

func TestUnlockClearsLock(t *testing.T) {
	store := newTestStore(t)
	u, _ := store.FindByLogin(context.Background(), "2023331088")
	until := time.Now().Add(15 * time.Minute)
	_ = store.SetLoginFailures(context.Background(), u.ID, 5, &until)

	r := chi.NewRouter()
	h := NewHandler(store)
	r.Post("/admin/users/{id}/unlock", h.Unlock)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/users/"+u.ID+"/unlock", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	after, _ := store.FindByID(context.Background(), u.ID)
	if after.FailedAttempts != 0 || after.LockedUntil != nil {
		t.Fatal("account is still locked")
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/users/no-such-id/unlock", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown id: status %d, want 404", rec.Code)
	}
}
