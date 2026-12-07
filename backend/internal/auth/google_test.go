package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"sust-cse-portal/internal/config"

	"github.com/golang-jwt/jwt/v5"
)

func TestGoogleRS256VerificationAndFirstTimeLinking(t *testing.T) {
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed generating RSA key: %v", err)
	}

	cfg := &config.Config{
		Env:              "production",
		GoogleClientID:   "test-google-client-id.apps.googleusercontent.com",
		JWTSecret:        "test_access_secret_key_that_is_long_enough",
		JWTRefreshSecret: "test_refresh_secret_key_that_is_long_enough",
		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 24 * time.Hour,
		MaxLoginAttempts: 5,
		LockoutDuration:  15 * time.Minute,
	}

	svc := NewService(NewMemoryStore(), cfg)
	// amader test RSA public key verifier er cache e boshai (network lage na)
	svc.googleVerifier.keys["test-kid"] = &privKey.PublicKey
	svc.googleVerifier.expiresAt = time.Now().Add(1 * time.Hour)

	signGoogleJWT := func(email string, verified bool, aud string) string {
		claims := googleClaims{
			Email:         email,
			EmailVerified: verified,
			Name:          "Rafiul Islam",
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer:    "https://accounts.google.com",
				Audience:  jwt.ClaimStrings{aud},
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(5 * time.Minute)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		}
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		tok.Header["kid"] = "test-kid"
		s, err := tok.SignedString(privKey)
		if err != nil {
			t.Fatalf("signing mock google jwt: %v", err)
		}
		return s
	}

	ctx := context.Background()

	// 1. production e sandbox demo email reject hotei hobe
	if _, err := svc.GoogleLogin(ctx, GoogleLoginRequest{DemoEmail: "attacker@gmail.com"}); !errors.Is(err, ErrGoogleTokenInvalid) {
		t.Fatalf("production mode must reject sandbox demo email, got %v", err)
	}

	// 2. bhul audience reject hotei hobe
	badAudTok := signGoogleJWT("rafiul@gmail.com", true, "wrong-client-id")
	if _, err := svc.GoogleLogin(ctx, GoogleLoginRequest{IDToken: badAudTok}); !errors.Is(err, ErrGoogleTokenInvalid) {
		t.Fatalf("wrong audience must fail, got %v", err)
	}

	// 3. prothombar Google user ekta pending_token pay, SUST reg no chay
	goodTok := signGoogleJWT("rafiul@gmail.com", true, cfg.GoogleClientID)
	step1, err := svc.GoogleLogin(ctx, GoogleLoginRequest{IDToken: goodTok})
	if err != nil || !step1.NeedsRegNo || step1.PendingToken == "" {
		t.Fatalf("expected NeedsRegNo with pending token, got %+v (%v)", step1, err)
	}

	// 4. gmail account student account hote parbe na (shudhu SUST student email)
	if _, err := svc.GoogleLogin(ctx, GoogleLoginRequest{PendingToken: step1.PendingToken, RegNo: "2023331044"}); !errors.Is(err, ErrStudentEmail) {
		t.Fatalf("gmail student signup must be refused, got %v", err)
	}
	// SUST student email cholbe, reg no address theke pora hoy.
	goodTok = signGoogleJWT("2023331044@student.sust.edu", true, cfg.GoogleClientID)
	step2, err := svc.GoogleLogin(ctx, GoogleLoginRequest{IDToken: goodTok})
	if err != nil || step2.Login == nil || step2.Login.User.Student.Batch != "2023" {
		t.Fatalf("expected successful batch 23 Google registration, got %+v (%v)", step2, err)
	}
	if step2.Login.User.Student.AuthProvider != "google" || step2.Login.User.Student.Section != "B" {
		t.Fatalf("expected google provider & section B, got %+v", step2.Login.User.Student)
	}

	// 5. porer bar Google login e r reg no chay na, shoja dhukay
	step3, err := svc.GoogleLogin(ctx, GoogleLoginRequest{IDToken: goodTok})
	if err != nil || step3.NeedsRegNo || step3.Login == nil || step3.Login.AccessToken == "" {
		t.Fatalf("repeat Google sign-in should succeed immediately, got %+v (%v)", step3, err)
	}
}

func TestPersistentStoreAndProfileUpdate(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "auth_store.json")
	cfg := &config.Config{
		JWTSecret:        "test_access_secret_key_that_is_long_enough",
		JWTRefreshSecret: "test_refresh_secret_key_that_is_long_enough",
		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 24 * time.Hour,
		MaxLoginAttempts: 5,
		LockoutDuration:  15 * time.Minute,
	}

	ctx := context.Background()
	store1 := NewPersistentMemoryStore(storePath)
	svc1 := NewService(store1, cfg)

	signupRes, err := svc1.Signup(ctx, SignupRequest{
		RegNo: "2023331055", FullName: "Tahmid Batch 23", Email: "2023331055@student.sust.edu",
		Password: "Password1", ConfirmPassword: "Password1",
	})
	if err != nil {
		t.Fatalf("signup failed: %v", err)
	}

	// profile update
	updated, err := svc1.UpdateProfile(ctx, signupRes.User.ID, UpdateProfileRequest{
		FullName: "Tahmid Hasan", Phone: "01711000000", HallName: "Bangabandhu Hall",
	})
	if err != nil || updated.Student.HallName != "Bangabandhu Hall" || updated.Student.Batch != "2023" {
		t.Fatalf("profile update failed: %+v (%v)", updated, err)
	}

	// server restart er moto: same JSON file theke notun store load kori
	store2 := NewPersistentMemoryStore(storePath)
	svc2 := NewService(store2, cfg)
	loginRes, err := svc2.Login(ctx, LoginRequest{Login: "2023331055", Password: "Password1"})
	if err != nil || loginRes.User.Student.FullName != "Tahmid Hasan" || loginRes.User.Student.HallName != "Bangabandhu Hall" {
		t.Fatalf("persisted user login after restart failed: %+v (%v)", loginRes, err)
	}
}
