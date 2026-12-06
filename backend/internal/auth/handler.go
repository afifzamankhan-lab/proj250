package auth

import (
	"encoding/json"
<<<<<<< HEAD
<<<<<<< HEAD
	"net/http"
	"strings"
=======
	"errors"
	"log"
	"net/http"
>>>>>>> old/main
=======
	"errors"
	"log"
	"net/http"
>>>>>>> upstream/main

	"sust-cse-portal/internal/utils"

	"github.com/go-playground/validator/v10"
)

type Handler struct {
	service  *Service
	validate *validator.Validate
}

func NewHandler(service *Service) *Handler {
<<<<<<< HEAD
<<<<<<< HEAD
	return &Handler{
		service:  service,
		validate: validator.New(),
	}
=======
	return &Handler{service: service, validate: validator.New()}
>>>>>>> upstream/main
}

// decodeAndValidate reads the JSON body into dst and runs the `validate:"..."` struct tags.
// DisallowUnknownFields rejects payloads with extra fields such as {"role":"admin"}.
func (h *Handler) decodeAndValidate(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return false
	}
	if err := h.validate.Struct(dst); err != nil {
		utils.Error(w, http.StatusUnprocessableEntity, "Validation error", formatValidationErrors(err))
		return false
	}
	return true
}

// POST /api/v1/auth/signup (public, rate limited)
func (h *Handler) Signup(w http.ResponseWriter, r *http.Request) {
	var req SignupRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}

	res, err := h.service.Signup(r.Context(), req)
	switch {
	case err == nil:
		utils.Success(w, http.StatusCreated, "Account created successfully", res)
	case errors.Is(err, ErrRegNoExists), errors.Is(err, ErrEmailExists):
		utils.Error(w, http.StatusConflict, err.Error(), nil)
	case errors.Is(err, ErrInvalidRegNo), errors.Is(err, ErrWeakPassword),
		errors.Is(err, ErrInvalidName), errors.Is(err, ErrPasswordsDiffer):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	default:
		internalError(w, "signup", err)
	}
}

// POST /api/v1/auth/login (public, rate limited)
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
<<<<<<< HEAD
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		utils.Error(w, http.StatusUnprocessableEntity, "Validation error", formatValidationErrors(err))
=======
	return &Handler{service: service, validate: validator.New()}
}

// decodeAndValidate reads the JSON body into dst and runs the `validate:"..."` struct tags.
// DisallowUnknownFields rejects payloads with extra fields such as {"role":"admin"}.
func (h *Handler) decodeAndValidate(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return false
	}
	if err := h.validate.Struct(dst); err != nil {
		utils.Error(w, http.StatusUnprocessableEntity, "Validation error", formatValidationErrors(err))
		return false
	}
	return true
}

// POST /api/v1/auth/signup (public, rate limited)
func (h *Handler) Signup(w http.ResponseWriter, r *http.Request) {
	var req SignupRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}

	res, err := h.service.Signup(r.Context(), req)
	switch {
	case err == nil:
		utils.Success(w, http.StatusCreated, "Account created successfully", res)
	case errors.Is(err, ErrRegNoExists), errors.Is(err, ErrEmailExists):
		utils.Error(w, http.StatusConflict, err.Error(), nil)
	case errors.Is(err, ErrInvalidRegNo), errors.Is(err, ErrWeakPassword),
		errors.Is(err, ErrInvalidName), errors.Is(err, ErrPasswordsDiffer):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	default:
		internalError(w, "signup", err)
	}
}

// POST /api/v1/auth/login (public, rate limited)
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if !h.decodeAndValidate(w, r, &req) {
>>>>>>> old/main
=======
	if !h.decodeAndValidate(w, r, &req) {
>>>>>>> upstream/main
		return
	}

	res, err := h.service.Login(r.Context(), req)
<<<<<<< HEAD
<<<<<<< HEAD
	if err != nil {
		if strings.Contains(err.Error(), "locked") {
			utils.Error(w, http.StatusForbidden, err.Error(), nil)
			return
		}
=======
	switch {
	case err == nil:
		utils.Success(w, http.StatusOK, "Login successful", res)
	case errors.Is(err, ErrAccountLocked):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrInvalidCredentials):
>>>>>>> upstream/main
		utils.Error(w, http.StatusUnauthorized, err.Error(), nil)
	default:
		internalError(w, "login", err)
	}
}

// POST /api/v1/auth/refresh
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}
	res, err := h.service.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		utils.Error(w, http.StatusUnauthorized, ErrInvalidRefreshToken.Error(), nil)
		return
	}
	utils.Success(w, http.StatusOK, "Token refreshed successfully", res)
}

// POST /api/v1/auth/logout
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var req LogoutRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}
<<<<<<< HEAD

=======
	switch {
	case err == nil:
		utils.Success(w, http.StatusOK, "Login successful", res)
	case errors.Is(err, ErrAccountLocked):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrInvalidCredentials):
		utils.Error(w, http.StatusUnauthorized, err.Error(), nil)
	default:
		internalError(w, "login", err)
	}
}

// POST /api/v1/auth/refresh
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}
	res, err := h.service.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		utils.Error(w, http.StatusUnauthorized, ErrInvalidRefreshToken.Error(), nil)
		return
	}
	utils.Success(w, http.StatusOK, "Token refreshed successfully", res)
}

// POST /api/v1/auth/logout
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var req LogoutRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}
>>>>>>> old/main
=======
>>>>>>> upstream/main
	_ = h.service.Logout(r.Context(), req.RefreshToken)
	utils.Success(w, http.StatusOK, "Logged out successfully", nil)
}

<<<<<<< HEAD
<<<<<<< HEAD
// ChangePassword allows authenticated users to update their password
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(string)
	if !ok || userID == "" {
		utils.Error(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	var req ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		utils.Error(w, http.StatusUnprocessableEntity, "Validation error", formatValidationErrors(err))
		return
	}

	if err := h.service.ChangePassword(r.Context(), userID, req.OldPassword, req.NewPassword); err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.Success(w, http.StatusOK, "Password updated successfully. Please login again.", nil)
}

// Me returns the currently authenticated user's ID and Role
=======
// GET /api/v1/auth/me (requires JWT)
>>>>>>> upstream/main
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value("user_id").(string)
	user, err := h.service.Me(r.Context(), userID)
	if err != nil {
		utils.Error(w, http.StatusUnauthorized, "User no longer exists", nil)
		return
	}
	utils.Success(w, http.StatusOK, "Authenticated profile retrieved", user)
}

<<<<<<< HEAD
	utils.Success(w, http.StatusOK, "Authenticated profile retrieved", map[string]interface{}{
		"user_id": userID,
		"role":    role,
	})
=======
// GET /api/v1/auth/me (requires JWT)
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value("user_id").(string)
	user, err := h.service.Me(r.Context(), userID)
	if err != nil {
		utils.Error(w, http.StatusUnauthorized, "User no longer exists", nil)
		return
	}
	utils.Success(w, http.StatusOK, "Authenticated profile retrieved", user)
}

=======
>>>>>>> upstream/main
// GET /api/v1/auth/google/config (public)
func (h *Handler) GoogleConfig(w http.ResponseWriter, r *http.Request) {
	utils.Success(w, http.StatusOK, "Google OAuth configuration", h.service.GoogleConfig())
}

// POST /api/v1/auth/google (public, rate limited)
func (h *Handler) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	var req GoogleLoginRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}

	res, err := h.service.GoogleLogin(r.Context(), req)
	switch {
	case err == nil:
		if res.NeedsRegNo {
			utils.Success(w, http.StatusOK, "Google verified; please enter your SUST CSE registration number", res)
			return
		}
		utils.Success(w, http.StatusOK, "Google login successful", res)
	case errors.Is(err, ErrGoogleNotConfigured):
		utils.Error(w, http.StatusServiceUnavailable, err.Error(), nil)
	case errors.Is(err, ErrAccountLocked):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrRegNoExists), errors.Is(err, ErrEmailExists):
		utils.Error(w, http.StatusConflict, err.Error(), nil)
	case errors.Is(err, ErrInvalidRegNo):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	case errors.Is(err, ErrGoogleTokenInvalid), errors.Is(err, ErrGoogleUnverified), errors.Is(err, ErrGooglePendingBad):
		utils.Error(w, http.StatusUnauthorized, err.Error(), nil)
	default:
		internalError(w, "google-login", err)
	}
}

// PUT /api/v1/auth/profile (requires JWT)
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value("user_id").(string)

	var req UpdateProfileRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}

	user, err := h.service.UpdateProfile(r.Context(), userID, req)
	switch {
	case err == nil:
		utils.Success(w, http.StatusOK, "Profile updated successfully", user)
	case errors.Is(err, ErrInvalidName):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	case errors.Is(err, ErrUserNotFound):
		utils.Error(w, http.StatusNotFound, "Student profile not found", nil)
	default:
		internalError(w, "update-profile", err)
	}
}

// GET /api/v1/auth/students (requires JWT) — safe directory of students across batches 21-25
func (h *Handler) ListStudents(w http.ResponseWriter, r *http.Request) {
	batch := r.URL.Query().Get("batch")
	students, err := h.service.ListStudents(r.Context(), batch)
	if err != nil {
		internalError(w, "list-students", err)
		return
	}
	utils.Success(w, http.StatusOK, "Student directory retrieved", students)
}

// POST /api/v1/auth/change-password (requires JWT)
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value("user_id").(string)

	var req ChangePasswordRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}

	err := h.service.ChangePassword(r.Context(), userID, req.OldPassword, req.NewPassword)
	switch {
	case err == nil:
		utils.Success(w, http.StatusOK, "Password updated successfully. Please login again.", nil)
	case errors.Is(err, ErrWrongOldPassword), errors.Is(err, ErrWeakPassword):
		utils.Error(w, http.StatusBadRequest, err.Error(), nil)
	default:
		internalError(w, "change-password", err)
	}
}

// internalError logs the real error on the server but sends only a generic
// message to the client, so database details never leak to the browser.
func internalError(w http.ResponseWriter, action string, err error) {
	log.Printf("auth %s error: %v", action, err)
	utils.Error(w, http.StatusInternalServerError, "Something went wrong. Please try again.", nil)
<<<<<<< HEAD
>>>>>>> old/main
=======
>>>>>>> upstream/main
}

func formatValidationErrors(err error) []string {
	var errs []string
<<<<<<< HEAD
<<<<<<< HEAD
	if valErr, ok := err.(validator.ValidationErrors); ok {
=======
	var valErr validator.ValidationErrors
	if errors.As(err, &valErr) {
>>>>>>> old/main
=======
	var valErr validator.ValidationErrors
	if errors.As(err, &valErr) {
>>>>>>> upstream/main
		for _, e := range valErr {
			errs = append(errs, e.Field()+": failed on '"+e.Tag()+"' condition")
		}
	} else {
		errs = append(errs, err.Error())
	}
	return errs
}
