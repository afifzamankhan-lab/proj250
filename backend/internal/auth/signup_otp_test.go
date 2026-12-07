package auth

import (
	"context"
	"errors"
	"regexp"
	"testing"
)

// fakeMailer: mail pathay na, shesh email ta mone rakhe.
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
	// 1. code chara account bane na.
	if _, err := svc.Signup(ctx, req); !errors.Is(err, ErrSignupCodeRequired) {
		t.Fatalf("want ErrSignupCodeRequired, got %v", err)
	}

	// 2. code chai: (choto haater) email e jay, token er bhitore thake na.
	token, devOTP, err := svc.SendSignupCode(ctx, SignupCodeRequest{Email: req.Email, RegNo: req.RegNo})
	if err != nil {
		t.Fatal(err)
	}
	if devOTP != "" {
		t.Fatal("the code must not be returned outside dev mode")
	}
	if mail.to != "2023331045@student.sust.edu" {
		t.Fatalf("email sent to %q", mail.to)
	}
	otp := regexp.MustCompile(`\d{6}`).FindString(mail.body)
	if otp == "" {
		t.Fatal("no 6-digit code in the email")
	}

	// 3. bhul code, ba onno email er token, reject.
	req.EmailToken = token
	req.OTP = "000000"
	if otp == "000000" {
		req.OTP = "111111"
	}
	if _, err := svc.Signup(ctx, req); !errors.Is(err, ErrSignupCodeInvalid) {
		t.Fatalf("wrong code: want ErrSignupCodeInvalid, got %v", err)
	}
	other := req
	other.Email, other.RegNo, other.OTP = "2023331046@student.sust.edu", "2023331046", otp
	if _, err := svc.Signup(ctx, other); !errors.Is(err, ErrSignupCodeInvalid) {
		t.Fatalf("other email: want ErrSignupCodeInvalid, got %v", err)
	}

	// 4. thik code: account bane.
	req.OTP = otp
	if _, err := svc.Signup(ctx, req); err != nil {
		t.Fatalf("right code should work: %v", err)
	}

	// 5. register kora email ba reg no abar chaile email pathanor agei reject.
	if _, _, err := svc.SendSignupCode(ctx, SignupCodeRequest{Email: "x@gmail.com", RegNo: "2023331047"}); !errors.Is(err, ErrStudentEmail) {
		t.Fatalf("want ErrStudentEmail, got %v", err)
	}
	if _, _, err := svc.SendSignupCode(ctx, SignupCodeRequest{RegNo: req.RegNo}); !errors.Is(err, ErrRegNoExists) {
		t.Fatalf("want ErrRegNoExists, got %v", err)
	}
}
