// Package auth - Signup email OTP (Afif Zaman Khan, 2023331020)
//
// Before a student account is created, a 6-digit code is emailed to the
// address they typed. The account is created only when they type that code
// back, so nobody can register with someone else's email.
//
// No database table is needed. The server gives the browser a signed
// "email token":   email | expiry . HMAC(secret, email|expiry|otp)
// The code itself is NOT inside the token, only an HMAC that mixes it with the
// server secret. To check, the server recomputes the HMAC with the code the
// user typed. Without the secret nobody can build or brute-force a token offline.
package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
	"strconv"
	"strings"
	"time"
)

const signupCodeLifetime = 10 * time.Minute

var (
	ErrSignupCodeRequired = errors.New("please verify your email: request a code and enter it")
	ErrSignupCodeInvalid  = errors.New("the email code is wrong or has expired; request a new one")
	ErrEmailSendFailed    = errors.New("could not send the email right now; please try again later")
)

// Mailer sends one email. reset.SMTPMailer and reset.LogMailer already fit it.
type Mailer interface {
	Send(to, subject, body string) error
}

// SignupCodeRequest: step 1 of registration.
type SignupCodeRequest struct {
	Email string `json:"email" validate:"omitempty,email,max=255"`
	RegNo string `json:"reg_no" validate:"max=20"`
	Role  string `json:"role" validate:"omitempty,oneof=student teacher"` // "" means student
}

// EnableSignupOTP turns on email verification for signup.
// devMode (local only, no SMTP) also returns the code in the response for testing.
func (s *Service) EnableSignupOTP(m Mailer, devMode bool) {
	s.mailer = m
	s.devOTP = devMode
}

// SignupOTPEnabled tells the frontend whether it must ask for a code.
func (s *Service) SignupOTPEnabled() bool { return s.mailer != nil }

// SendSignupCode checks the email and reg no are free, then emails a code.
func (s *Service) SendSignupCode(ctx context.Context, req SignupCodeRequest) (token, devOTP string, err error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	regNo := strings.TrimSpace(req.RegNo)
	if req.Role == "teacher" {
		if email == "" {
			return "", "", ErrTeacherEmail
		}
		if strings.HasSuffix(email, "@"+StudentEmailDomain) {
			return "", "", ErrTeacherEmail
		}
	} else {
		if err := ValidateRegNo(regNo); err != nil {
			return "", "", err
		}
		if err := checkStudentEmail(regNo, &email); err != nil {
			return "", "", err
		}
		if u, err := s.store.FindByLogin(ctx, regNo); err == nil {
			if u.PasswordHash == UnclaimedPassword {
				return "", "", ErrAddedByCR
			}
			return "", "", ErrRegNoExists
		} else if !errors.Is(err, ErrUserNotFound) {
			return "", "", err
		}
	}
	// Tell the user now (not after typing the code) if the account already exists.
	if _, err := s.store.FindByEmail(ctx, email); err == nil {
		return "", "", ErrEmailExists
	} else if !errors.Is(err, ErrUserNotFound) {
		return "", "", err
	}

	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000)) // crypto/rand, not math/rand
	if err != nil {
		return "", "", err
	}
	otp := fmt.Sprintf("%06d", n.Int64())
	expiry := time.Now().Add(signupCodeLifetime).Unix()

	body := fmt.Sprintf("Your SUST CSE Portal registration code is: %s\n\n"+
		"It expires in 10 minutes. If you did not try to register, you can ignore this email.", otp)
	if err := s.mailer.Send(email, "Your SUST CSE Portal registration code", body); err != nil {
		log.Printf("signup: sending code email failed: %v", err)
		return "", "", ErrEmailSendFailed
	}

	token = makeSignupToken(s.cfg.JWTSecret, email, expiry, otp)
	if s.devOTP {
		return token, otp, nil
	}
	return token, "", nil
}

// checkSignupCode is called by Signup before the account is created.
func (s *Service) checkSignupCode(email, token, otp string) error {
	token, otp = strings.TrimSpace(token), strings.TrimSpace(otp)
	if token == "" || otp == "" {
		return ErrSignupCodeRequired
	}
	payloadB64, sig, ok := strings.Cut(token, ".")
	if !ok {
		return ErrSignupCodeInvalid
	}
	payload, err := base64.RawURLEncoding.DecodeString(payloadB64)
	if err != nil {
		return ErrSignupCodeInvalid
	}
	tokenEmail, expStr, ok := strings.Cut(string(payload), "|")
	if !ok || tokenEmail != email { // the code was sent to a different address
		return ErrSignupCodeInvalid
	}
	expiry, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || time.Now().Unix() > expiry {
		return ErrSignupCodeInvalid
	}
	want := signupMAC(s.cfg.JWTSecret, email, expiry, otp)
	if !hmac.Equal([]byte(sig), []byte(want)) { // constant-time compare
		return ErrSignupCodeInvalid
	}
	return nil
}

func makeSignupToken(secret, email string, expiry int64, otp string) string {
	payload := base64.RawURLEncoding.EncodeToString([]byte(email + "|" + strconv.FormatInt(expiry, 10)))
	return payload + "." + signupMAC(secret, email, expiry, otp)
}

func signupMAC(secret, email string, expiry int64, otp string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("signup:" + email + "|" + strconv.FormatInt(expiry, 10) + "|" + otp))
	return hex.EncodeToString(mac.Sum(nil))
}
