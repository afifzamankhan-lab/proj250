// Package auth - SUST student email rule + teacher self-registration (Afif Zaman Khan, 2023331020)
//
// Students: the only accepted email is the one SUST gives every student,
// <registration number>@student.sust.edu. Sign up, login and password reset
// all use it, so nobody can register a student account with another email.
//
// Teachers: any email. A teacher registers, and the account stays pending
// until the developer approves it and allocates courses in the Developer Panel.
package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
)

const StudentEmailDomain = "student.sust.edu"

var (
	ErrStudentEmail     = errors.New("students must use their SUST student email: <registration number>@student.sust.edu")
	ErrTeacherEmail     = errors.New("teachers should use a personal or official email, not a student.sust.edu address")
	ErrInvalidDesignate = errors.New("designation must be at most 100 characters")
)

// StudentEmail returns the SUST student email of a registration number.
func StudentEmail(regNo string) string {
	return strings.TrimSpace(regNo) + "@" + StudentEmailDomain
}

// checkStudentEmail fills an empty email and refuses any other address.
func checkStudentEmail(regNo string, email *string) error {
	want := StudentEmail(regNo)
	e := strings.ToLower(strings.TrimSpace(*email))
	if e == "" {
		*email = want
		return nil
	}
	if e != want {
		return ErrStudentEmail
	}
	*email = e
	return nil
}

// TeacherSignupRequest: a teacher registers with any email.
type TeacherSignupRequest struct {
	FullName        string `json:"full_name" validate:"required"`
	Email           string `json:"email" validate:"required,email,max=255"`
	Designation     string `json:"designation" validate:"max=100"`
	Password        string `json:"password" validate:"required"`
	ConfirmPassword string `json:"confirm_password" validate:"required"`
	OTP             string `json:"otp" validate:"max=10"`
	EmailToken      string `json:"email_token" validate:"max=512"`
}

// TeacherSignup creates a pending teacher account (no tokens).
func (s *Service) TeacherSignup(ctx context.Context, req TeacherSignupRequest) (*UserResponse, error) {
	name := strings.TrimSpace(req.FullName)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	designation := strings.TrimSpace(req.Designation)
	if designation == "" {
		designation = "Lecturer"
	}
	if len(name) < 3 || len(name) > 100 {
		return nil, ErrInvalidName
	}
	if len(designation) > 100 {
		return nil, ErrInvalidDesignate
	}
	if strings.HasSuffix(email, "@"+StudentEmailDomain) {
		return nil, ErrTeacherEmail
	}
	if req.Password != req.ConfirmPassword {
		return nil, ErrPasswordsDiffer
	}
	if err := ValidatePasswordStrength(req.Password); err != nil {
		return nil, err
	}
	if s.mailer != nil {
		if err := s.checkSignupCode(email, req.EmailToken, req.OTP); err != nil {
			return nil, err
		}
	}
	hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	code, err := newTeacherCode()
	if err != nil {
		return nil, err
	}
	user, err := s.store.CreateTeacher(ctx, email, hash, code, name, designation)
	if err != nil {
		return nil, err
	}
	// Teachers always wait for the developer.
	if err := s.store.SetPending(ctx, user.ID, true); err != nil {
		_ = s.store.DeletePendingUser(ctx, user.ID)
		return nil, err
	}
	user.Pending = true
	res := toUserResponse(user)
	return &res, nil
}

// newTeacherCode makes a unique-enough code like "T-3fa9c1d2".
func newTeacherCode() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "T-" + hex.EncodeToString(b), nil
}
