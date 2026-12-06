// Package reset - Authored by Usama (2023331088) - Day 6
package reset

import (
	"context"
	"errors"
	"log"
	"net/url"
	"strings"
	"time"

	"sust-cse-portal/internal/auth"
)

const (
	otpLifetime    = 10 * time.Minute // a code works for 10 minutes
	resendCooldown = 60 * time.Second // at most one new code per minute per account
	maxAttempts    = 5                // 5 wrong guesses and the code is destroyed
)

var (
	ErrInvalidOTP         = errors.New("the OTP is invalid or has expired")
	ErrTooManyAttempts    = errors.New("too many wrong OTP attempts; please request a new code")
	ErrEmailNotConfigured = errors.New("password reset email is not configured on this server yet")
)

// UserStore is the small part of auth.Store this package needs.
// (Go interfaces are satisfied automatically: auth.MemoryStore and auth.PostgresStore both fit.)
type UserStore interface {
	FindByLogin(ctx context.Context, emailOrRegNo string) (*auth.UserRecord, error)
	UpdatePasswordAndRevokeSessions(ctx context.Context, userID, newHash string) error
	SetLoginFailures(ctx context.Context, userID string, attempts int, lockedUntil *time.Time) error
}

type Service struct {
	users   UserStore
	otps    Store
	mailer  Mailer
	secret  string // HMAC key for OTP hashes (the server's JWT secret)
	devMode bool   // true only in development without SMTP: OTP is returned in the response
	now     func() time.Time
	// linkBase (Afif): site address used to put a one-click reset link in the email.
	linkBase string
}

// SetResetLinkBase makes the email contain a "reset your password" link to the site.
func (s *Service) SetResetLinkBase(siteURL string) {
	s.linkBase = strings.TrimRight(strings.TrimSpace(siteURL), "/")
}

// resetLink: the code is after "#", and browsers never send that part to any
// server, so it does not end up in server or proxy logs.
func (s *Service) resetLink(email, otp string) string {
	if s.linkBase == "" {
		return ""
	}
	return s.linkBase + "/?reset=1#login=" + url.QueryEscape(email) + "&code=" + otp
}

func NewService(users UserStore, otps Store, mailer Mailer, secret string, devMode bool) *Service {
	return &Service{users: users, otps: otps, mailer: mailer, secret: secret, devMode: devMode, now: time.Now}
}

// RequestOTP creates a code and emails it.
// It returns the same generic answer whether or not the account exists, so this
// endpoint cannot be used to discover which reg numbers/emails are registered.
// devOTP is filled only in development mode (no SMTP), for local testing.
func (s *Service) RequestOTP(ctx context.Context, login string) (devOTP string, err error) {
	if s.mailer == nil {
		return "", ErrEmailNotConfigured
	}
	user, err := s.users.FindByLogin(ctx, strings.TrimSpace(login))
	if errors.Is(err, auth.ErrUserNotFound) {
		return "", nil // same response as success: no account enumeration
	}
	if err != nil {
		return "", err
	}

	// Cooldown: if a code was sent less than 60s ago, silently do nothing.
	if prev, err := s.otps.Find(ctx, user.ID); err == nil && s.now().Sub(prev.CreatedAt) < resendCooldown {
		return "", nil
	}

	otp, err := generateOTP()
	if err != nil {
		return "", err
	}
	now := s.now()
	if err := s.otps.Save(ctx, OTPRecord{
		UserID:    user.ID,
		OTPHash:   hashOTP(s.secret, user.ID, otp),
		ExpiresAt: now.Add(otpLifetime),
		CreatedAt: now,
	}); err != nil {
		return "", err
	}

	body := "Hello,\n\nSomeone (hopefully you) asked to reset the password of your SUST CSE Portal account.\n\n"
	if link := s.resetLink(user.Email, otp); link != "" {
		body += "Click this link to choose a new password:\n" + link + "\n\n" +
			"Or type this code on the reset page: " + otp + "\n\n"
	} else {
		body += "Your password reset code is: " + otp + "\n\n"
	}
	body += "The link and code work for 10 minutes. If you did not ask for this, ignore this email; your password has not changed."
	if err := s.mailer.Send(user.Email, "SUST CSE Portal password reset code", body); err != nil {
		log.Printf("reset: sending OTP email failed: %v", err)
		_ = s.otps.Delete(ctx, user.ID)
		return "", err
	}

	if s.devMode {
		return otp, nil
	}
	return "", nil
}

// ResetPassword checks the OTP and sets the new password.
// On success: every existing session (refresh token) is revoked, the account lock
// is cleared, and the OTP is deleted so it can never be used twice.
func (s *Service) ResetPassword(ctx context.Context, login, otp, newPassword, confirmPassword string) error {
	if newPassword != confirmPassword {
		return auth.ErrPasswordsDiffer
	}
	if err := auth.ValidatePasswordStrength(newPassword); err != nil {
		return err
	}

	user, err := s.users.FindByLogin(ctx, strings.TrimSpace(login))
	if errors.Is(err, auth.ErrUserNotFound) {
		return ErrInvalidOTP
	}
	if err != nil {
		return err
	}

	rec, err := s.otps.Find(ctx, user.ID)
	if errors.Is(err, errNoOTP) {
		return ErrInvalidOTP
	}
	if err != nil {
		return err
	}
	if s.now().After(rec.ExpiresAt) {
		_ = s.otps.Delete(ctx, user.ID)
		return ErrInvalidOTP
	}
	if rec.Attempts >= maxAttempts {
		_ = s.otps.Delete(ctx, user.ID)
		return ErrTooManyAttempts
	}
	if !otpMatches(s.secret, user.ID, strings.TrimSpace(otp), rec.OTPHash) {
		_ = s.otps.IncrementAttempts(ctx, user.ID)
		if rec.Attempts+1 >= maxAttempts {
			_ = s.otps.Delete(ctx, user.ID)
			return ErrTooManyAttempts
		}
		return ErrInvalidOTP
	}

	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.users.UpdatePasswordAndRevokeSessions(ctx, user.ID, hash); err != nil {
		return err
	}
	_ = s.users.SetLoginFailures(ctx, user.ID, 0, nil)
	return s.otps.Delete(ctx, user.ID)
}
