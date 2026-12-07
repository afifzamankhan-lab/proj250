// Package reset - Usama (2023331088), Day 6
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
	otpLifetime    = 10 * time.Minute // code 10 minute chole
	resendCooldown = 60 * time.Second // ekta account e minute e sorbochcho ekta notun code
	maxAttempts    = 5                // 5 bar bhul guess korle code batil
)

var (
	ErrInvalidOTP         = errors.New("the OTP is invalid or has expired")
	ErrTooManyAttempts    = errors.New("too many wrong OTP attempts; please request a new code")
	ErrEmailNotConfigured = errors.New("password reset email is not configured on this server yet")
)

// UserStore: auth.Store er je choto ongsho ei package er lage.
// (Go interface nije nije mile jay: auth.MemoryStore ar auth.PostgresStore duitai fit.)
type UserStore interface {
	FindByLogin(ctx context.Context, emailOrRegNo string) (*auth.UserRecord, error)
	UpdatePasswordAndRevokeSessions(ctx context.Context, userID, newHash string) error
	SetLoginFailures(ctx context.Context, userID string, attempts int, lockedUntil *time.Time) error
}

type Service struct {
	users   UserStore
	otps    Store
	mailer  Mailer
	secret  string // OTP hash er HMAC key (server er JWT secret)
	devMode bool   // shudhu SMTP chara development e true: tahole response e OTP ashe
	now     func() time.Time
	// linkBase (Afif): email e ek click er reset link er jonno site er address.
	linkBase string
}

// SetResetLinkBase: email e site er "reset your password" link thakbe.
func (s *Service) SetResetLinkBase(siteURL string) {
	s.linkBase = strings.TrimRight(strings.TrimSpace(siteURL), "/")
}

// resetLink: code "#" er pore thake, browser oi ongsho kokhono kono server e
// pathay na, tai server ba proxy er log e jay na.
func (s *Service) resetLink(email, otp string) string {
	if s.linkBase == "" {
		return ""
	}
	return s.linkBase + "/?reset=1#login=" + url.QueryEscape(email) + "&code=" + otp
}

func NewService(users UserStore, otps Store, mailer Mailer, secret string, devMode bool) *Service {
	return &Service{users: users, otps: otps, mailer: mailer, secret: secret, devMode: devMode, now: time.Now}
}

// RequestOTP: code banay ar mail kore.
// account thakuk ba na thakuk same uttor dey, tai ei endpoint diye bojha jay
// na kon reg no/email register kora.
// devOTP shudhu development mode e (SMTP nai) bhora thake, local test er jonno.
func (s *Service) RequestOTP(ctx context.Context, login string) (devOTP string, err error) {
	if s.mailer == nil {
		return "", ErrEmailNotConfigured
	}
	user, err := s.users.FindByLogin(ctx, strings.TrimSpace(login))
	if errors.Is(err, auth.ErrUserNotFound) {
		return "", nil // success er moto same response: kon account ase bojha jay na
	}
	if err != nil {
		return "", err
	}

	// cooldown: 60s er moddhe code gele chupchap kichu kori na.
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

// ResetPassword: OTP check kore notun password set kore.
// thik hole: sob purono session (refresh token) batil, account lock
// clear, ar OTP muche dey jate duibar use na hoy.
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
