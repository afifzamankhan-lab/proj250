// Package attendance - Authored by Afif Zaman Khan (2023331020)
// HTTP Handler for attendance and safe-bunk REST endpoints
package attendance

import (
	"context"
	"net/http"

	"sust-cse-portal/internal/utils"
)

type Handler struct {
	service      *Service
	nameResolver func(ctx context.Context, userID string) string
}

func NewHandler(service *Service, nameResolver ...func(ctx context.Context, userID string) string) *Handler {
	h := &Handler{service: service}
	if len(nameResolver) > 0 {
		h.nameResolver = nameResolver[0]
	}
	return h
}

// regFromToken returns the logged-in student's reg no, which AuthMiddleware put
// into the context from the verified JWT. We do NOT read ?reg= from the URL:
// otherwise student A could change the URL and read student B's attendance (IDOR).
func regFromToken(r *http.Request) string {
	reg, _ := r.Context().Value("reg_no").(string)
	return reg
}

// GET /api/v1/attendance (requires JWT, student only)
func (h *Handler) GetStudentAttendance(w http.ResponseWriter, r *http.Request) {
	reg := regFromToken(r)
	name := ""
	if h.nameResolver != nil {
		if userID, _ := r.Context().Value("user_id").(string); userID != "" {
			name = h.nameResolver(r.Context(), userID)
		}
	}

	profile, _ := h.service.GetAttendanceProfileWithName(reg, name)
	utils.Success(w, http.StatusOK, "Attendance profile retrieved successfully", profile)
}

// GET /api/v1/attendance/safebunk?course=CSE 0541 2257 (requires JWT, student only)
func (h *Handler) AnalyzeSafeBunk(w http.ResponseWriter, r *http.Request) {
	reg := regFromToken(r)

	course := r.URL.Query().Get("course")
	if course == "" {
		course = "CSE 0541 2257"
	}

	analysis, err := h.service.AnalyzeSafeBunks(reg, course)
	if err != nil {
		utils.Error(w, http.StatusNotFound, err.Error(), nil)
		return
	}

	utils.Success(w, http.StatusOK, "Safe bunk analysis computed", analysis)
}
