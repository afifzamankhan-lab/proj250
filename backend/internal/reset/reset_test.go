// Package reset - Authored by Usama (2023331088) - Day 6
package reset

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"sust-cse-portal/internal/auth"
)

const testSecret = "test_secret_that_is_at_least_32_characters"

// captureMailer remembers the last email instead of sending it.
type captureMailer struct{ to, body string }

func (c *captureMailer) Send(to, _ string, body string) error {
	c.to, c.body = to, body
	return nil
}

func setup(t *testing.T) (*Service, *auth.MemoryStore, *captureMailer, *time.Time) {
	t.Helper()
	users := auth.NewMemoryStore()
	hash, _ := auth.HashPassword("OldPass123")
	if _, err := users.CreateStudent(context.Background(), "usama@student.sust.edu", hash, "2023331088", "Usama", "local"); err != nil {
		t.Fatal(err)
	}
	mail := &captureMailer{}
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	s := NewService(users, NewMemoryStore(), mail, testSecret, true)
	s.now = func() time.Time { return now }
	return s, users, mail, &now
}

var sixDigits = regexp.MustCompile(`\b\d{6}\b`)

func TestGenerateOTPIsSixDigits(t *testing.T) {
	for i := 0; i < 50; i++ {
		otp, err := generateOTP()
		if err != nil || len(otp) != 6 || !sixDigits.MatchString(otp) {
			t.Fatalf("bad otp %q (%v)", otp, err)
		}
	}
}

func TestHashIsNotPlainOTP(t *testing.T) {
	h := hashOTP(testSecret, "user-1", "123456")
	if h == "123456" || len(h) != 64 {
		t.Fatalf("hash looks wrong: %q", h)
	}
	if hashOTP(testSecret, "user-2", "123456") == h {
		t.Fatal("same OTP for different users must give different hashes")
	}
}

func TestFullResetFlow(t *testing.T) {
	s, users, mail, _ := setup(t)
	ctx := context.Background()

	devOTP, err := s.RequestOTP(ctx, "2023331088")
	if err != nil || devOTP == "" {
		t.Fatalf("request otp: %q %v", devOTP, err)
	}
	if mail.to != "usama@student.sust.edu" || !sixDigits.MatchString(mail.body) {
		t.Fatalf("email not sent correctly: to=%q", mail.to)
	}

	if err := s.ResetPassword(ctx, "2023331088", devOTP, "NewPass456", "NewPass456"); err != nil {
		t.Fatalf("reset failed: %v", err)
	}
	u, _ := users.FindByLogin(ctx, "2023331088")
	if !auth.CheckPassword(u.PasswordHash, "NewPass456") {
		t.Fatal("new password was not saved")
	}
	// The same OTP must not work a second time.
	if err := s.ResetPassword(ctx, "2023331088", devOTP, "Another789", "Another789"); !errors.Is(err, ErrInvalidOTP) {
		t.Fatalf("OTP reuse: want ErrInvalidOTP, got %v", err)
	}
}

func TestUnknownUserGetsSameAnswer(t *testing.T) {
	s, _, mail, _ := setup(t)
	devOTP, err := s.RequestOTP(context.Background(), "2023331999")
	if err != nil || devOTP != "" || mail.to != "" {
		t.Fatalf("unknown user should get silent success, got otp=%q err=%v mail=%q", devOTP, err, mail.to)
	}
}

func TestExpiredOTPRejected(t *testing.T) {
	s, _, _, now := setup(t)
	ctx := context.Background()
	otp, _ := s.RequestOTP(ctx, "2023331088")
	*now = now.Add(11 * time.Minute)
	if err := s.ResetPassword(ctx, "2023331088", otp, "NewPass456", "NewPass456"); !errors.Is(err, ErrInvalidOTP) {
		t.Fatalf("expired otp: want ErrInvalidOTP, got %v", err)
	}
}

func TestFiveWrongGuessesDestroyOTP(t *testing.T) {
	s, _, _, _ := setup(t)
	ctx := context.Background()
	otp, _ := s.RequestOTP(ctx, "2023331088")
	wrong := "000000"
	if otp == wrong {
		wrong = "111111"
	}
	var err error
	for i := 0; i < maxAttempts; i++ {
		err = s.ResetPassword(ctx, "2023331088", wrong, "NewPass456", "NewPass456")
	}
	if !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("5th wrong guess: want ErrTooManyAttempts, got %v", err)
	}
	// Even the correct code is now useless.
	if err := s.ResetPassword(ctx, "2023331088", otp, "NewPass456", "NewPass456"); !errors.Is(err, ErrInvalidOTP) {
		t.Fatalf("after lockout: want ErrInvalidOTP, got %v", err)
	}
}

func TestResendCooldown(t *testing.T) {
	s, _, _, now := setup(t)
	ctx := context.Background()
	first, _ := s.RequestOTP(ctx, "2023331088")
	if second, _ := s.RequestOTP(ctx, "2023331088"); second != "" {
		t.Fatal("a second code within 60s must not be issued")
	}
	*now = now.Add(61 * time.Second)
	third, _ := s.RequestOTP(ctx, "2023331088")
	if third == "" {
		t.Fatal("a new code should be issued after the cooldown")
	}
	if first != third {
		if err := s.ResetPassword(ctx, "2023331088", first, "NewPass456", "NewPass456"); !errors.Is(err, ErrInvalidOTP) {
			t.Fatalf("old code after resend: want ErrInvalidOTP, got %v", err)
		}
	}
}

func TestWeakPasswordRejectedBeforeOTPCheck(t *testing.T) {
	s, _, _, _ := setup(t)
	ctx := context.Background()
	otp, _ := s.RequestOTP(ctx, "2023331088")
	if err := s.ResetPassword(ctx, "2023331088", otp, "short", "short"); !errors.Is(err, auth.ErrWeakPassword) {
		t.Fatalf("weak password: want ErrWeakPassword, got %v", err)
	}
	// The weak attempt did not use up the OTP.
	if err := s.ResetPassword(ctx, "2023331088", otp, "NewPass456", "NewPass456"); err != nil {
		t.Fatalf("valid reset after weak attempt failed: %v", err)
	}
}

func TestNoMailerMeansNotConfigured(t *testing.T) {
	s := NewService(auth.NewMemoryStore(), NewMemoryStore(), nil, testSecret, false)
	if _, err := s.RequestOTP(context.Background(), "2023331088"); !errors.Is(err, ErrEmailNotConfigured) {
		t.Fatalf("want ErrEmailNotConfigured, got %v", err)
	}
}

// Afif: the email carries a one-click link; the code sits after "#".
func TestResetEmailHasLink(t *testing.T) {
	s, _, mail, _ := setup(t)
	s.SetResetLinkBase("https://sust-cse-portal.netlify.app/")
	otp, err := s.RequestOTP(context.Background(), "2023331088")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://sust-cse-portal.netlify.app/?reset=1#login=usama%40student.sust.edu&code=" + otp
	if !regexp.MustCompile(regexp.QuoteMeta(want)).MatchString(mail.body) {
		t.Fatalf("link missing from email:\n%s", mail.body)
	}
}
