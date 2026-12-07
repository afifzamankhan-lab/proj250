// Package resultpub - HTTP handlers (Afif Zaman Khan, 2023331020)
package resultpub

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"sust-cse-portal/internal/utils"
)

type Handler struct {
	service      *Service
	nameResolver func(ctx context.Context, userID string) string
}

func NewHandler(s *Service, nameResolver func(ctx context.Context, userID string) string) *Handler {
	return &Handler{service: s, nameResolver: nameResolver}
}

// callerFromToken: who is calling comes only from the verified JWT.
func (h *Handler) callerFromToken(r *http.Request) Caller {
	c := Caller{}
	c.UserID, _ = r.Context().Value("user_id").(string)
	c.Role, _ = r.Context().Value("role").(string)
	c.RegNo, _ = r.Context().Value("reg_no").(string)
	if h.nameResolver != nil {
		c.Name = h.nameResolver(r.Context(), c.UserID)
	}
	if c.Name == "" {
		c.Name = "SUST CSE Office"
	}
	return c
}

// decode reads a small JSON body and rejects unknown fields.
func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func writeErr(w http.ResponseWriter, err error, what string) {
	switch {
	case errors.Is(err, ErrNotDeveloper), errors.Is(err, ErrNotStudent):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrNotFound):
		utils.Error(w, http.StatusNotFound, err.Error(), nil)
	case errors.Is(err, ErrBadTitle), errors.Is(err, ErrBadLink), errors.Is(err, ErrBadBatch), errors.Is(err, ErrBadNotes):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	default:
		log.Printf("results: %s: %v", what, err)
		utils.Error(w, http.StatusInternalServerError, "Could not "+what, nil)
	}
}

// GET /api/v1/results
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.List(r.Context(), h.callerFromToken(r))
	if err != nil {
		writeErr(w, err, "load results")
		return
	}
	utils.Success(w, http.StatusOK, "Published results", list)
}

// POST /api/v1/results (developer)
func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	var req PublishRequest
	if err := decode(r, &req); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	p, err := h.service.Publish(r.Context(), h.callerFromToken(r), req)
	switch {
	case err == nil:
		utils.Success(w, http.StatusCreated, "Result published and the batch was told on the Notice Board", p)
	case p != nil: // saved, but the notice could not be posted
		log.Printf("results: notice failed: %v", err)
		utils.Success(w, http.StatusCreated, "Result published, but the notice could not be posted", p)
	default:
		writeErr(w, err, "publish the result")
	}
}

// DELETE /api/v1/results/{id} (developer)
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Delete(r.Context(), h.callerFromToken(r), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err, "delete the result")
		return
	}
	utils.Success(w, http.StatusOK, "Result removed", nil)
}

// GET /api/v1/results/my-notes (student)
func (h *Handler) MyNotes(w http.ResponseWriter, r *http.Request) {
	n, err := h.service.MyNotes(r.Context(), h.callerFromToken(r))
	if err != nil {
		writeErr(w, err, "load your notes")
		return
	}
	utils.Success(w, http.StatusOK, "Your result notes", n)
}

// PUT /api/v1/results/my-notes (student)
func (h *Handler) SaveMyNotes(w http.ResponseWriter, r *http.Request) {
	var n Notes
	if err := decode(r, &n); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	saved, err := h.service.SaveMyNotes(r.Context(), h.callerFromToken(r), n)
	if err != nil {
		writeErr(w, err, "save your notes")
		return
	}
	utils.Success(w, http.StatusOK, "Notes saved", saved)
}
