// Package auth - SUST student email er rule + teacher register (Afif Zaman Khan, 2023331020)
//
// student: shudhu SUST je email protyek student ke dey sheta cholbe,
// <registration number>@student.sust.edu. sign up, login, password reset
// sob eta diye, tai keu onno email diye student account khulte pare na.
//
// teacher: je kono email. teacher register kore, developer Developer Panel e
// approve kore course na deya porjonto account pending thake.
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

// StudentEmail: reg no theke SUST student email.
func StudentEmail(regNo string) string {
	return strings.TrimSpace(regNo) + "@" + StudentEmailDomain
}

// checkStudentEmail: khali email bhore dey, onno address hole reject.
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

// TeacherSignupRequest: teacher je kono email diye register kore.
type TeacherSignupRequest struct {
	FullName        string `json:"full_name" validate:"required"`
	Email           string `json:"email" validate:"required,email,max=255"`
	Designation     string `json:"designation" validate:"max=100"`
	Password        string `json:"password" validate:"required"`
	ConfirmPassword string `json:"confirm_password" validate:"required"`
	OTP             string `json:"otp" validate:"max=10"`
	EmailToken      string `json:"email_token" validate:"max=512"`
}

// TeacherSignup: pending teacher account banay (token nai).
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
	// teacher sob shomoy developer er jonno opekkha kore.
	if err := s.store.SetPending(ctx, user.ID, true); err != nil {
		_ = s.store.DeletePendingUser(ctx, user.ID)
		return nil, err
	}
	user.Pending = true
	res := toUserResponse(user)
	return &res, nil
}

// newTeacherCode: "T-3fa9c1d2" er moto unique code banay.
func newTeacherCode() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "T-" + hex.EncodeToString(b), nil
}
