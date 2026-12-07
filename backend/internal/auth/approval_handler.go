// Package auth - CR approval endpoints (Afif Zaman Khan, 2023331020)
package auth

import (
	"encoding/json"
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

// ─── Afif: the CR adds the students of their batch (students.go) ─────────────

// GET /api/v1/batch-students?batch=2023
func (h *Handler) BatchStudents(w http.ResponseWriter, r *http.Request) {
	list, batch, err := h.service.BatchStudents(r.Context(), approverFromToken(r), r.URL.Query().Get("batch"))
	if err != nil {
		h.studentErr(w, err, "list students")
		return
	}
	utils.Success(w, http.StatusOK, "Students", map[string]any{"batch": batch, "students": list})
}

// POST /api/v1/batch-students  body {"reg_no": "...", "name": "..."}
func (h *Handler) AddStudent(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RegNo string `json:"reg_no"`
		Name  string `json:"name"`
	}
	if err := decodeJSONStrict(r, &body); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	st, err := h.service.AddStudent(r.Context(), approverFromToken(r), body.RegNo, body.Name)
	if err != nil {
		h.studentErr(w, err, "add student")
		return
	}
	utils.Success(w, http.StatusCreated, "Student added. They set their password with \"Forgot password\".", st)
}

// PUT /api/v1/batch-students/{reg}  body {"name": "..."}
func (h *Handler) RenameStudent(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := decodeJSONStrict(r, &body); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if err := h.service.RenameStudent(r.Context(), approverFromToken(r), chi.URLParam(r, "reg"), body.Name); err != nil {
		h.studentErr(w, err, "rename student")
		return
	}
	utils.Success(w, http.StatusOK, "Name updated", nil)
}

func (h *Handler) studentErr(w http.ResponseWriter, err error, what string) {
	switch {
	case errors.Is(err, ErrNotApprover), errors.Is(err, ErrNotYourBatch):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrRegNoExists), errors.Is(err, ErrEmailExists):
		utils.Error(w, http.StatusConflict, "this registration number is already in the list", nil)
	case errors.Is(err, ErrInvalidRegNo), errors.Is(err, ErrInvalidName):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	case errors.Is(err, ErrUserNotFound):
		utils.Error(w, http.StatusNotFound, "no student with this registration number", nil)
	default:
		internalError(w, what, err)
	}
}

// decodeJSONStrict reads a small JSON body and rejects unknown fields.
func decodeJSONStrict(r *http.Request, dst interface{}) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
