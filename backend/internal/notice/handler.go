// Package notice - Authored by Afif Zaman Khan (2023331020) - Day 6
// HTTP handlers for the notice board REST endpoints.
package notice

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"sust-cse-portal/internal/utils"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service      *Service
	nameResolver func(ctx context.Context, userID string) string
}

func NewHandler(service *Service, nameResolver func(ctx context.Context, userID string) string) *Handler {
	return &Handler{service: service, nameResolver: nameResolver}
}

// authorFromToken reads who is calling from the context that AuthMiddleware filled
// from the verified JWT. Nothing here comes from the request body or URL.
func (h *Handler) authorFromToken(r *http.Request) Author {
	a := Author{}
	a.UserID, _ = r.Context().Value("user_id").(string)
	a.Role, _ = r.Context().Value("role").(string)
	a.RegNo, _ = r.Context().Value("reg_no").(string)
	if h.nameResolver != nil {
		a.Name = h.nameResolver(r.Context(), a.UserID)
	}
	if a.Name == "" {
		a.Name = "SUST CSE"
	}
	return a
}

// GET /api/v1/notices (JWT) — the caller's notice feed, urgent first.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.Feed(r.Context(), h.authorFromToken(r), r.URL.Query().Get("batch"))
	if err != nil {
		log.Printf("notice list error: %v", err)
		utils.Error(w, http.StatusInternalServerError, "Could not load notices", nil)
		return
	}
	utils.Success(w, http.StatusOK, "Notice feed retrieved", list)
}

// GET /api/v1/notices/permissions (JWT) — can this user post, and to which batches?
func (h *Handler) Permissions(w http.ResponseWriter, r *http.Request) {
	utils.Success(w, http.StatusOK, "Notice permissions", h.service.PermissionsFor(h.authorFromToken(r)))
}

// POST /api/v1/notices (JWT + CR/teacher + rate limited)
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // e.g. {"author_name":"Head of Dept"} is rejected
	if err := dec.Decode(&req); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	n, err := h.service.Create(r.Context(), h.authorFromToken(r), req)
	switch {
	case err == nil:
		utils.Success(w, http.StatusCreated, "Notice published", n)
	case errors.Is(err, ErrForbidden), errors.Is(err, ErrWrongBatch):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrInvalidTitle), errors.Is(err, ErrInvalidContent),
		errors.Is(err, ErrInvalidCategory), errors.Is(err, ErrInvalidTarget):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	default:
		log.Printf("notice create error: %v", err)
		utils.Error(w, http.StatusInternalServerError, "Could not publish notice", nil)
	}
}

// DELETE /api/v1/notices/{id} (JWT)
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	err := h.service.Delete(r.Context(), h.authorFromToken(r), chi.URLParam(r, "id"))
	switch {
	case err == nil:
		utils.Success(w, http.StatusOK, "Notice deleted", nil)
	case errors.Is(err, ErrNotFound):
		utils.Error(w, http.StatusNotFound, err.Error(), nil)
	case errors.Is(err, ErrCannotDelete):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	default:
		log.Printf("notice delete error: %v", err)
		utils.Error(w, http.StatusInternalServerError, "Could not delete notice", nil)
	}
}
