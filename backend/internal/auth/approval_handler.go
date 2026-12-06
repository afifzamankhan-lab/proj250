// Package auth - CR approval endpoints (Afif Zaman Khan, 2023331020)
package auth

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"sust-cse-portal/internal/utils"
)

// approverFromToken: who is asking comes only from the verified JWT, never the body.
func approverFromToken(r *http.Request) Approver {
	a := Approver{}
	a.Role, _ = r.Context().Value("role").(string)
	a.RegNo, _ = r.Context().Value("reg_no").(string)
	return a
}

// GET /api/v1/approvals - pending sign-ups this CR/admin may approve
func (h *Handler) PendingStudents(w http.ResponseWriter, r *http.Request) {
	a := approverFromToken(r)
	if !h.service.CanApprove(a) {
		utils.Success(w, http.StatusOK, "Not an approver", map[string]any{"can_approve": false, "students": []UserResponse{}})
		return
	}
	list, err := h.service.PendingStudents(r.Context(), a)
	if err != nil {
		internalError(w, "pending students", err)
		return
	}
	utils.Success(w, http.StatusOK, "Pending students", map[string]any{"can_approve": true, "students": list})
}

// POST /api/v1/approvals/{id}/approve
func (h *Handler) ApproveStudent(w http.ResponseWriter, r *http.Request) {
	h.decide(w, r, true)
}

// POST /api/v1/approvals/{id}/reject
func (h *Handler) RejectStudent(w http.ResponseWriter, r *http.Request) {
	h.decide(w, r, false)
}

func (h *Handler) decide(w http.ResponseWriter, r *http.Request, approve bool) {
	a := approverFromToken(r)
	id := chi.URLParam(r, "id")
	var err error
	if approve {
		err = h.service.ApproveStudent(r.Context(), a, id)
	} else {
		err = h.service.RejectStudent(r.Context(), a, id)
	}
	switch {
	case err == nil && approve:
		utils.Success(w, http.StatusOK, "Account approved; they can log in now", nil)
	case err == nil:
		utils.Success(w, http.StatusOK, "Request rejected and removed", nil)
	case errors.Is(err, ErrNotApprover):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrUserNotFound):
		utils.Error(w, http.StatusNotFound, "No pending request with this id", nil)
	default:
		internalError(w, "approve student", err)
	}
}
