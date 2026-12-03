// Package discussion - Authored by Usama (2023331088) - Day 7
// HTTP handlers for the class discussion channels.
package discussion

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

func writeErr(w http.ResponseWriter, err error, what string) {
	switch {
	case errors.Is(err, ErrNoChannel), errors.Is(err, ErrMessageNotFound):
		utils.Error(w, http.StatusNotFound, err.Error(), nil)
	case errors.Is(err, ErrNoAccess), errors.Is(err, ErrCannotDelete):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrBadBody):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	default:
		log.Printf("discussion %s error: %v", what, err)
		utils.Error(w, http.StatusInternalServerError, "Could not "+what, nil)
	}
}

// GET /api/v1/discussion/channels
func (h *Handler) Channels(w http.ResponseWriter, r *http.Request) {
	c := h.callerFromToken(r)
	utils.Success(w, http.StatusOK, "Your channels", map[string]interface{}{
		"channels": h.service.ChannelsFor(c),
		"is_cr":    h.service.IsCR(c),
	})
}

// GET /api/v1/discussion/channels/{channel}/messages
func (h *Handler) Messages(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.Messages(r.Context(), h.callerFromToken(r), chi.URLParam(r, "channel"))
	if err != nil {
		writeErr(w, err, "load messages")
		return
	}
	utils.Success(w, http.StatusOK, "Messages", list)
}

// POST /api/v1/discussion/channels/{channel}/messages (rate limited)
func (h *Handler) Post(w http.ResponseWriter, r *http.Request) {
	var req PostRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	m, err := h.service.Post(r.Context(), h.callerFromToken(r), chi.URLParam(r, "channel"), req)
	if err != nil {
		writeErr(w, err, "send message")
		return
	}
	utils.Success(w, http.StatusCreated, "Message sent", m)
}

// DELETE /api/v1/discussion/messages/{id}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Delete(r.Context(), h.callerFromToken(r), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err, "delete message")
		return
	}
	utils.Success(w, http.StatusOK, "Message deleted", nil)
}
