// Package reset - Authored by Usama (2023331088) - Day 6
// HTTP handlers: POST /auth/forgot-password and POST /auth/reset-password
package reset

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"sust-cse-portal/internal/auth"
	"sust-cse-portal/internal/utils"
)

type ForgotRequest struct {
	Login string `json:"login"` // reg no or email
}

type ResetRequest struct {
	Login           string `json:"login"`
	OTP             string `json:"otp"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func decode(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid request body", nil)
		return false
	}
	return true
}

// POST /api/v1/auth/forgot-password (public, auth rate limiter: 5 per minute per IP)
func (h *Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req ForgotRequest
	if !decode(w, r, &req) {
		return
	}
	if len(req.Login) < 3 || len(req.Login) > 255 {
		utils.Error(w, http.StatusUnprocessableEntity, "Enter your registration number or email", nil)
		return
	}

	devOTP, err := h.service.RequestOTP(r.Context(), req.Login)
	switch {
	case err == nil:
		data := map[string]interface{}{"expires_in_minutes": 10}
		if devOTP != "" {
			data["dev_otp"] = devOTP // development only (see Service.devMode)
		}
		utils.Success(w, http.StatusOK,
			"If this account exists, a 6-digit code has been sent to its email. It expires in 10 minutes.", data)
	case errors.Is(err, ErrEmailNotConfigured):
		utils.Error(w, http.StatusServiceUnavailable, err.Error(), nil)
	default:
		log.Printf("forgot-password error: %v", err)
		utils.Error(w, http.StatusInternalServerError, "Could not send the reset code. Please try again.", nil)
	}
}

// POST /api/v1/auth/reset-password (public, auth rate limiter)
func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req ResetRequest
	if !decode(w, r, &req) {
		return
	}

	err := h.service.ResetPassword(r.Context(), req.Login, req.OTP, req.NewPassword, req.ConfirmPassword)
	switch {
	case err == nil:
		utils.Success(w, http.StatusOK, "Password reset successful. Please log in with your new password.", nil)
	case errors.Is(err, ErrInvalidOTP), errors.Is(err, ErrTooManyAttempts):
		utils.Error(w, http.StatusUnauthorized, err.Error(), nil)
	case errors.Is(err, auth.ErrWeakPassword), errors.Is(err, auth.ErrPasswordsDiffer):
		utils.Error(w, http.StatusUnprocessableEntity, err.Error(), nil)
	default:
		log.Printf("reset-password error: %v", err)
		utils.Error(w, http.StatusInternalServerError, "Could not reset the password. Please try again.", nil)
	}
}
