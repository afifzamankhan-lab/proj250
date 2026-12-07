// Package cr - HTTP handler (Usama, 2023331088)
package cr

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"sust-cse-portal/internal/utils"
)

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }

// caller: ke jiggesh korse shudhu verified JWT theke.
func caller(r *http.Request) Caller {
	c := Caller{}
	c.UserID, _ = r.Context().Value("user_id").(string)
	c.Role, _ = r.Context().Value("role").(string)
	c.RegNo, _ = r.Context().Value("reg_no").(string)
	return c
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid JSON body", nil)
		return false
	}
	return true
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotDeveloper), errors.Is(err, ErrNotYourBatch):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrNoElection):
		utils.Error(w, http.StatusNotFound, err.Error(), nil)
	case errors.Is(err, ErrElectionOpen), errors.Is(err, ErrAlreadyVoted), errors.Is(err, ErrElectionClosed), errors.Is(err, ErrStillOpen), errors.Is(err, ErrDeleteOpen):
		utils.Error(w, http.StatusConflict, err.Error(), nil)
	case errors.Is(err, ErrBadBatch), errors.Is(err, ErrNotInBatch), errors.Is(err, ErrTooFewCandidates),
		errors.Is(err, ErrNotCandidate), errors.Is(err, ErrNoWinner), errors.Is(err, ErrBadTitle):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	default:
		log.Printf("cr: %v", err)
		utils.Error(w, http.StatusInternalServerError, "Something went wrong", nil)
	}
}

// GET /api/v1/cr/batches (developer)
func (h *Handler) ListCRs(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.ListCRs(r.Context(), caller(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	utils.Success(w, http.StatusOK, "Batch CRs", list)
}

// PUT /api/v1/cr/batches/{batch} (developer) body {"reg_no": "..."}
func (h *Handler) SetCR(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RegNo string `json:"reg_no"`
	}
	if !decode(w, r, &body) {
		return
	}
	if err := h.service.SetCR(r.Context(), caller(r), chi.URLParam(r, "batch"), body.RegNo); err != nil {
		writeErr(w, err)
		return
	}
	utils.Success(w, http.StatusOK, "CR updated", nil)
}

// GET /api/v1/cr/elections (developer)
func (h *Handler) ListElections(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.ListElections(r.Context(), caller(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	utils.Success(w, http.StatusOK, "Elections", list)
}

// POST /api/v1/cr/elections (developer) body {"batch","title","candidates":[reg...]}
func (h *Handler) OpenElection(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Batch      string   `json:"batch"`
		Title      string   `json:"title"`
		Candidates []string `json:"candidates"`
	}
	if !decode(w, r, &body) {
		return
	}
	if len(body.Candidates) > 30 {
		utils.Error(w, http.StatusUnprocessableEntity, "at most 30 candidates", nil)
		return
	}
	e, err := h.service.OpenElection(r.Context(), caller(r), body.Batch, body.Title, body.Candidates)
	if err != nil {
		writeErr(w, err)
		return
	}
	utils.Success(w, http.StatusCreated, "Election opened; students of this batch can vote now", e)
}

// POST /api/v1/cr/elections/{id}/close (developer)
func (h *Handler) CloseElection(w http.ResponseWriter, r *http.Request) {
	e, err := h.service.CloseElection(r.Context(), caller(r), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	utils.Success(w, http.StatusOK, "Election closed", e)
}

// DELETE /api/v1/cr/elections/{id} (developer)
func (h *Handler) DeleteElection(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteElection(r.Context(), caller(r), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	utils.Success(w, http.StatusOK, "Election deleted", nil)
}

// POST /api/v1/cr/elections/{id}/appoint (developer)
func (h *Handler) AppointWinner(w http.ResponseWriter, r *http.Request) {
	e, err := h.service.AppointWinner(r.Context(), caller(r), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	utils.Success(w, http.StatusOK, "Winner appointed as CR of CSE "+e.Batch[2:], e)
}

// GET /api/v1/cr/my-election (student)
func (h *Handler) MyElection(w http.ResponseWriter, r *http.Request) {
	v, err := h.service.MyElection(r.Context(), caller(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	utils.Success(w, http.StatusOK, "My batch election", v)
}

// POST /api/v1/cr/elections/{id}/vote (student) body {"candidate_reg": "..."}
func (h *Handler) Vote(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CandidateReg string `json:"candidate_reg"`
	}
	if !decode(w, r, &body) {
		return
	}
	if err := h.service.Vote(r.Context(), caller(r), chi.URLParam(r, "id"), body.CandidateReg); err != nil {
		writeErr(w, err)
		return
	}
	utils.Success(w, http.StatusOK, "Your vote is counted", nil)
}
