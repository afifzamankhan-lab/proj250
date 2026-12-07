package auth

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"sust-cse-portal/internal/utils"

	"github.com/go-playground/validator/v10"
)

type Handler struct {
	service  *Service
	validate *validator.Validate
}

func NewHandler(service *Service) *Handler {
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
	case err == nil && res.User.Pending:
		utils.Success(w, http.StatusCreated, "Account created. Your CR will approve it, then you can log in.",
			map[string]any{"pending": true, "user": res.User})
	case err == nil:
		utils.Success(w, http.StatusCreated, "Account created successfully", res)
	case errors.Is(err, ErrRegNoExists), errors.Is(err, ErrEmailExists):
		utils.Error(w, http.StatusConflict, err.Error(), nil)
	case errors.Is(err, ErrInvalidRegNo), errors.Is(err, ErrWeakPassword),
		errors.Is(err, ErrInvalidName), errors.Is(err, ErrPasswordsDiffer),
		errors.Is(err, ErrSignupCodeRequired), errors.Is(err, ErrSignupCodeInvalid),
		errors.Is(err, ErrStudentEmail):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	default:
		internalError(w, "signup", err)
	}
}

// POST /api/v1/auth/teacher-signup (public, rate limited) - waits for the developer
func (h *Handler) TeacherSignup(w http.ResponseWriter, r *http.Request) {
	var req TeacherSignupRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}
	user, err := h.service.TeacherSignup(r.Context(), req)
	switch {
	case err == nil:
		utils.Success(w, http.StatusCreated, "Teacher account created. The developer will approve it and allocate your courses.",
			map[string]any{"pending": true, "user": user})
	case errors.Is(err, ErrEmailExists), errors.Is(err, ErrRegNoExists):
		utils.Error(w, http.StatusConflict, "this email is already registered", nil)
	case errors.Is(err, ErrWeakPassword), errors.Is(err, ErrInvalidName), errors.Is(err, ErrPasswordsDiffer),
		errors.Is(err, ErrSignupCodeRequired), errors.Is(err, ErrSignupCodeInvalid),
		errors.Is(err, ErrTeacherEmail), errors.Is(err, ErrInvalidDesignate):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	default:
		internalError(w, "teacher signup", err)
	}
}

// POST /api/v1/auth/signup/send-code (public, rate limited) - emails a 6-digit code
func (h *Handler) SendSignupCode(w http.ResponseWriter, r *http.Request) {
	if !h.service.SignupOTPEnabled() {
		utils.Error(w, http.StatusServiceUnavailable, "Email verification is not configured on this server", nil)
		return
	}
	var req SignupCodeRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}
	token, devOTP, err := h.service.SendSignupCode(r.Context(), req)
	switch {
	case err == nil:
		data := map[string]any{"email_token": token, "expires_in_minutes": 10}
		if devOTP != "" {
			data["dev_otp"] = devOTP // local development only
		}
		utils.Success(w, http.StatusOK, "A 6-digit code has been sent to your email", data)
	case errors.Is(err, ErrRegNoExists), errors.Is(err, ErrEmailExists):
		utils.Error(w, http.StatusConflict, err.Error(), nil)
	case errors.Is(err, ErrInvalidRegNo), errors.Is(err, ErrStudentEmail), errors.Is(err, ErrTeacherEmail):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	case errors.Is(err, ErrEmailSendFailed):
		utils.Error(w, http.StatusBadGateway, err.Error(), nil)
	default:
		internalError(w, "signup code", err)
	}
}

// GET /api/v1/auth/signup/config - does signup need an email code?
func (h *Handler) SignupConfig(w http.ResponseWriter, r *http.Request) {
	utils.Success(w, http.StatusOK, "Signup config", map[string]bool{"email_otp": h.service.SignupOTPEnabled()})
}

// POST /api/v1/auth/login (public, rate limited)
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if !h.decodeAndValidate(w, r, &req) {
		return
	}

	res, err := h.service.Login(r.Context(), req)
	switch {
	case err == nil:
		utils.Success(w, http.StatusOK, "Login successful", res)
	case errors.Is(err, ErrAccountLocked), errors.Is(err, ErrAccountPending):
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
	_ = h.service.Logout(r.Context(), req.RefreshToken)
	utils.Success(w, http.StatusOK, "Logged out successfully", nil)
}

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
	case errors.Is(err, ErrAccountLocked), errors.Is(err, ErrAccountPending):
		utils.Error(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrRegNoExists), errors.Is(err, ErrEmailExists):
		utils.Error(w, http.StatusConflict, err.Error(), nil)
	case errors.Is(err, ErrInvalidRegNo), errors.Is(err, ErrStudentEmail):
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

// GET /api/v1/auth/students (requires JWT) — classmates directory.
// A student sees only their own batch (taken from the JWT); staff may pass ?batch=.
func (h *Handler) ListStudents(w http.ResponseWriter, r *http.Request) {
	batch := r.URL.Query().Get("batch")
	if role, _ := r.Context().Value("role").(string); role == "student" {
		regNo, _ := r.Context().Value("reg_no").(string)
		if len(regNo) < 4 {
			utils.Error(w, http.StatusForbidden, "no batch", nil)
			return
		}
		batch = regNo[:4]
	}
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
}

func formatValidationErrors(err error) []string {
	var errs []string
	var valErr validator.ValidationErrors
	if errors.As(err, &valErr) {
		for _, e := range valErr {
			errs = append(errs, e.Field()+": failed on '"+e.Tag()+"' condition")
		}
	} else {
		errs = append(errs, err.Error())
	}
	return errs
}
