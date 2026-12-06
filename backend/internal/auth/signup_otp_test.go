package auth

import (
	"context"
	"errors"
	"regexp"
	"testing"
)

// fakeMailer remembers the last email instead of sending it.
type fakeMailer struct{ to, body string }

func (f *fakeMailer) Send(to, subject, body string) error {
	f.to, f.body = to, body
	return nil
}

func TestSignupNeedsEmailCode(t *testing.T) {
	ctx := context.Background()
	svc := newTestService()
	mail := &fakeMailer{}
	svc.EnableSignupOTP(mail, false)

	req := validSignup()
	// 1. Without a code the account is not created.
	if _, err := svc.Signup(ctx, req); !errors.Is(err, ErrSignupCodeRequired) {
		t.Fatalf("want ErrSignupCodeRequired, got %v", err)
	}

	// 2. Ask for a code: it goes to the (lower-cased) email, and is not in the token.
	token, devOTP, err := svc.SendSignupCode(ctx, SignupCodeRequest{Email: req.Email, RegNo: req.RegNo})
	if err != nil {
		t.Fatal(err)
	}
	if devOTP != "" {
		t.Fatal("the code must not be returned outside dev mode")
	}
	if mail.to != "test@student.sust.edu" {
		t.Fatalf("email sent to %q", mail.to)
	}
	otp := regexp.MustCompile(`\d{6}`).FindString(mail.body)
	if otp == "" {
		t.Fatal("no 6-digit code in the email")
	}

	// 3. Wrong code, or the token used for a different email, is refused.
	req.EmailToken = token
	req.OTP = "000000"
	if otp == "000000" {
		req.OTP = "111111"
	}
	if _, err := svc.Signup(ctx, req); !errors.Is(err, ErrSignupCodeInvalid) {
		t.Fatalf("wrong code: want ErrSignupCodeInvalid, got %v", err)
	}
	other := req
	other.Email, other.RegNo, other.OTP = "someone.else@student.sust.edu", "2023331046", otp
	if _, err := svc.Signup(ctx, other); !errors.Is(err, ErrSignupCodeInvalid) {
		t.Fatalf("other email: want ErrSignupCodeInvalid, got %v", err)
	}

	// 4. Right code: account created.
	req.OTP = otp
	if _, err := svc.Signup(ctx, req); err != nil {
		t.Fatalf("right code should work: %v", err)
	}

	// 5. Asking again for a registered email or reg no is refused before any email.
	if _, _, err := svc.SendSignupCode(ctx, SignupCodeRequest{Email: req.Email, RegNo: "2023331047"}); !errors.Is(err, ErrEmailExists) {
		t.Fatalf("want ErrEmailExists, got %v", err)
	}
	if _, _, err := svc.SendSignupCode(ctx, SignupCodeRequest{Email: "new@student.sust.edu", RegNo: req.RegNo}); !errors.Is(err, ErrRegNoExists) {
		t.Fatalf("want ErrRegNoExists, got %v", err)
	}
}
