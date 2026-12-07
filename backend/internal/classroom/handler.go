// Package classroom - Afif Zaman Khan (2023331020), Day 7
// Teacher Panel ar student er "My Class" er HTTP handler.
package classroom

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"sust-cse-portal/internal/utils"

	"github.com/go-chi/chi/v5"
)

// WhoIsFunc: user ID theke email ar nam khoje (auth store theke).
type WhoIsFunc func(ctx context.Context, userID string) (email, name string)

type Handler struct {
	service *Service
	whoIs   WhoIsFunc
}

func NewHandler(service *Service, whoIs WhoIsFunc) *Handler {
	return &Handler{service: service, whoIs: whoIs}
}

// callerFromToken: user_id, role ar reg_no verified JWT (AuthMiddleware) theke.
// "eta ki tomar course?" check er email database theke pori,
// request body theke kokhono na.
func (h *Handler) callerFromToken(r *http.Request) Caller {
	c := Caller{}
	c.UserID, _ = r.Context().Value("user_id").(string)
	c.Role, _ = r.Context().Value("role").(string)
	c.RegNo, _ = r.Context().Value("reg_no").(string)
	if h.whoIs != nil && c.UserID != "" {
		c.Email, c.Name = h.whoIs(r.Context(), c.UserID)
	}
	if c.Name == "" {
		c.Name = "Course Teacher"
	}
	return c
}

// decodeStrict: ochena JSON field reject kore, jemon {"teacher_email": "..."}.
func decodeStrict(r *http.Request, v interface{}) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// writeErr: service er error ke thik HTTP status e bodlay.
func writeErr(w http.ResponseWriter, err error, what string) {
	switch {
	case errors.Is(err, ErrNoOffering), errors.Is(err, ErrPostNotFound):
		utils.Error(w, http.StatusNotFound, err.Error(), nil)
	case errors.Is(err, ErrNotYourCourse), errors.Is(err, ErrCannotDeletePost), errors.Is(err, ErrNotStudent):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrBadDate), errors.Is(err, ErrFutureDate), errors.Is(err, ErrTooOld),
		errors.Is(err, ErrUnknownStudent), errors.Is(err, ErrDuplicateReg), errors.Is(err, ErrEmptyRoster),
		errors.Is(err, ErrInvalidKind), errors.Is(err, ErrInvalidTitle), errors.Is(err, ErrInvalidDetails),
		errors.Is(err, ErrInvalidDueDate):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	default:
		log.Printf("classroom %s error: %v", what, err)
		utils.Error(w, http.StatusInternalServerError, "Could not "+what, nil)
	}
}

// GET /api/v1/classroom/teacher/offerings (teacher/admin)
func (h *Handler) MyOfferings(w http.ResponseWriter, r *http.Request) {
	c := h.callerFromToken(r)
	utils.Success(w, http.StatusOK, "Your courses", map[string]interface{}{
		"teacher_name": c.Name,
		"offerings":    h.service.TeacherOfferings(c),
		"post_kinds":   PostKinds,
		"edit_window":  EditWindowDays,
	})
}

// GET /api/v1/classroom/teacher/offerings/{id}/roster?date=YYYY-MM-DD
func (h *Handler) Roster(w http.ResponseWriter, r *http.Request) {
	view, err := h.service.Roster(r.Context(), h.callerFromToken(r), chi.URLParam(r, "id"), r.URL.Query().Get("date"))
	if err != nil {
		writeErr(w, err, "load roster")
		return
	}
	utils.Success(w, http.StatusOK, "Class roster", view)
}

// POST /api/v1/classroom/teacher/offerings/{id}/attendance  {"date":"...","present":["2023331020",...]}
func (h *Handler) MarkAttendance(w http.ResponseWriter, r *http.Request) {
	var req MarkRequest
	if err := decodeStrict(r, &req); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	res, err := h.service.MarkAttendance(r.Context(), h.callerFromToken(r), chi.URLParam(r, "id"), req)
	if err != nil {
		writeErr(w, err, "save attendance")
		return
	}
	utils.Success(w, http.StatusOK, "Attendance saved", res)
}

// GET /api/v1/classroom/teacher/offerings/{id}/report
func (h *Handler) Report(w http.ResponseWriter, r *http.Request) {
	rep, err := h.service.Report(r.Context(), h.callerFromToken(r), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err, "build report")
		return
	}
	utils.Success(w, http.StatusOK, "Attendance report", rep)
}

// POST /api/v1/classroom/teacher/offerings/{id}/posts
func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	var req PostRequest
	if err := decodeStrict(r, &req); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	p, err := h.service.CreatePost(r.Context(), h.callerFromToken(r), chi.URLParam(r, "id"), req)
	if err != nil {
		writeErr(w, err, "publish update")
		return
	}
	utils.Success(w, http.StatusCreated, "Update pushed to the class", p)
}

// DELETE /api/v1/classroom/teacher/posts/{postID}
func (h *Handler) DeletePost(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeletePost(r.Context(), h.callerFromToken(r), chi.URLParam(r, "postID")); err != nil {
		writeErr(w, err, "delete update")
		return
	}
	utils.Success(w, http.StatusOK, "Update deleted", nil)
}

// GET /api/v1/classroom/me (student)
func (h *Handler) StudentOverview(w http.ResponseWriter, r *http.Request) {
	ov, err := h.service.StudentOverview(r.Context(), h.callerFromToken(r))
	if err != nil {
		writeErr(w, err, "load your class")
		return
	}
	utils.Success(w, http.StatusOK, "Your attendance and class updates", ov)
}
