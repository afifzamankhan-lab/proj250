// Package labbooking - Usama (2023331088), Day 7
// lab booking er REST endpoint er handler.
package labbooking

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

// callerFromToken: ke call korse shudhu verified JWT (AuthMiddleware) theke, body theke kokhono na.
func (h *Handler) callerFromToken(r *http.Request) Caller {
	c := Caller{}
	c.UserID, _ = r.Context().Value("user_id").(string)
	c.Role, _ = r.Context().Value("role").(string)
	c.RegNo, _ = r.Context().Value("reg_no").(string)
	if h.nameResolver != nil {
		c.Name = h.nameResolver(r.Context(), c.UserID)
	}
	if c.Name == "" {
		c.Name = "SUST CSE"
	}
	return c
}

// GET /api/v1/labs?date=YYYY-MM-DD - oi din er sob lab er booking ar khali shomoy.
func (h *Handler) Day(w http.ResponseWriter, r *http.Request) {
	day, err := h.service.Day(r.Context(), r.URL.Query().Get("date"))
	if errors.Is(err, ErrBadDate) {
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
		return
	}
	if err != nil {
		log.Printf("lab day error: %v", err)
		utils.Error(w, http.StatusInternalServerError, "Could not load the lab schedule", nil)
		return
	}
	utils.Success(w, http.StatusOK, "Lab schedule", day)
}

// GET /api/v1/labs/permissions - ei user book korte pare kina, kon batch er jonno?
func (h *Handler) Permissions(w http.ResponseWriter, r *http.Request) {
	utils.Success(w, http.StatusOK, "Lab booking permissions", h.service.PermissionsFor(h.callerFromToken(r)))
}

// POST /api/v1/labs/bookings (CR / teacher, rate limit ase)
func (h *Handler) Book(w http.ResponseWriter, r *http.Request) {
	var req BookRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // jemon {"booked_by_name":"Head of Dept"} pathale reject
	if err := dec.Decode(&req); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	b, err := h.service.Book(r.Context(), h.callerFromToken(r), req)
	var conflict *ConflictError
	switch {
	case err == nil:
		utils.Success(w, http.StatusCreated, "Lab booked", b)
	case errors.As(err, &conflict):
		// 409 Conflict + je booking ta majhe pore ase
		utils.Error(w, http.StatusConflict, conflict.Reason, conflict.With)
	case errors.Is(err, ErrForbidden):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrUnknownLab), errors.Is(err, ErrBadDate), errors.Is(err, ErrPastDate),
		errors.Is(err, ErrTooFar), errors.Is(err, ErrBadTime), errors.Is(err, ErrOutsideHours),
		errors.Is(err, ErrBadDuration), errors.Is(err, ErrStartPassed), errors.Is(err, ErrBadPurpose),
		errors.Is(err, ErrBadCourse), errors.Is(err, ErrBadBatch):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	default:
		log.Printf("lab booking error: %v", err)
		utils.Error(w, http.StatusInternalServerError, "Could not book the lab", nil)
	}
}

// DELETE /api/v1/labs/bookings/{id}
func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	err := h.service.Cancel(r.Context(), h.callerFromToken(r), chi.URLParam(r, "id"))
	switch {
	case err == nil:
		utils.Success(w, http.StatusOK, "Booking cancelled", nil)
	case errors.Is(err, ErrNotFound):
		utils.Error(w, http.StatusNotFound, err.Error(), nil)
	case errors.Is(err, ErrCannotCancel):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	default:
		log.Printf("lab cancel error: %v", err)
		utils.Error(w, http.StatusInternalServerError, "Could not cancel the booking", nil)
	}
}
