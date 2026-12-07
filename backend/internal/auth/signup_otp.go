// Package auth - signup er email OTP (Afif Zaman Khan, 2023331020)
//
// student account banar age, je address likhse oikhane 6 digit code jay.
// oi code ta abar likhle tobei account bane, tai keu onno karo email
// diye register korte pare na.
//
// database table lage na. server browser ke ekta sign kora
// "email token" dey:   email | expiry . HMAC(secret, email|expiry|otp)
// code ta token er bhitore NAI, shudhu ekta HMAC ja code ar server er
// secret mishay. check korar shomoy user er lekha code diye server abar HMAC
// ber kore. secret chara keu token banate ba offline e guess korte pare na.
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

// Mailer: ekta email pathay. reset.SMTPMailer ar reset.LogMailer duitai mile.
type Mailer interface {
	Send(to, subject, body string) error
}

// SignupCodeRequest: register er prothom dhap.
type SignupCodeRequest struct {
	Email string `json:"email" validate:"omitempty,email,max=255"`
	RegNo string `json:"reg_no" validate:"max=20"`
	Role  string `json:"role" validate:"omitempty,oneof=student teacher"` // "" mane student
}

// EnableSignupOTP: signup e email verify chalu kore.
// devMode (shudhu local, SMTP nai) hole test er jonno response e code o dey.
func (s *Service) EnableSignupOTP(m Mailer, devMode bool) {
	s.mailer = m
	s.devOTP = devMode
}

// SignupOTPEnabled: frontend code chaibe kina.
func (s *Service) SignupOTPEnabled() bool { return s.mailer != nil }

// SendSignupCode: email ar reg no faka kina dekhe, tarpor code mail kore.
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
	// account age thekei thakle ekhoni boli (code lekhar por na).
	if _, err := s.store.FindByEmail(ctx, email); err == nil {
		return "", "", ErrEmailExists
	} else if !errors.Is(err, ErrUserNotFound) {
		return "", "", err
	}

	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000)) // crypto/rand, math/rand na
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

// checkSignupCode: account banar age Signup eta call kore.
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
	if !ok || tokenEmail != email { // code ta onno address e gese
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
