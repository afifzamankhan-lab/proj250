package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"sust-cse-portal/internal/config"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidCredentials  = errors.New("invalid registration number/email or password")
	ErrAccountLocked       = errors.New("account is temporarily locked due to too many failed login attempts")
	ErrEmailExists         = errors.New("this email is already registered")
	ErrRegNoExists         = errors.New("this registration number is already registered")
	ErrInvalidRefreshToken = errors.New("invalid or revoked refresh token")
	ErrWrongOldPassword    = errors.New("current password is incorrect")
)

// dummyHash is a real bcrypt hash used when the user does not exist.
// We still run bcrypt on it so "wrong user" and "wrong password" take the
// same time; otherwise an attacker could time responses to find valid reg numbers.
var dummyHash, _ = HashPassword("dummy-password-for-timing-1")

type Service struct {
	store          Store
	cfg            *config.Config
	googleVerifier *GoogleVerifier
	mailer         Mailer // set by EnableSignupOTP: signup then needs the email code
	devOTP         bool
	approval       bool            // set by EnableApproval: new students wait for their CR
	crs            map[string]bool // CR registration numbers (fallback)
	crCheck        func(regNo string) bool
}

func NewService(store Store, cfg *config.Config) *Service {
	return &Service{
		store:          store,
		cfg:            cfg,
		googleVerifier: NewGoogleVerifier(cfg.GoogleClientID),
	}
}

// Signup: public student self-registration for active SUST CSE batches (2021-2025).
// On success the student is logged in immediately (tokens are returned).
func (s *Service) Signup(ctx context.Context, req SignupRequest) (*LoginResponse, error) {
	normalizeSignup(&req)

	if err := ValidateRegNo(req.RegNo); err != nil {
		return nil, err
	}
	if err := checkStudentEmail(req.RegNo, &req.Email); err != nil {
		return nil, err
	}
	if len(req.FullName) < 3 || len(req.FullName) > 100 {
		return nil, ErrInvalidName
	}
	if req.Password != req.ConfirmPassword {
		return nil, ErrPasswordsDiffer
	}
	if err := ValidatePasswordStrength(req.Password); err != nil {
		return nil, err
	}
	// Email OTP: the account is created only if the code sent to this email is right.
	if s.mailer != nil {
		if err := s.checkSignupCode(req.Email, req.EmailToken, req.OTP); err != nil {
			return nil, err
		}
	}

	// Only the bcrypt hash is stored, never the plain password.
	hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.store.CreateStudent(ctx, req.Email, hash, req.RegNo, req.FullName, "local")
	if err != nil {
		return nil, err
	}
	// CR approval: no tokens yet, the student logs in after the CR approves.
	if s.approval {
		if err := s.store.SetPending(ctx, user.ID, true); err != nil {
			_ = s.store.DeletePendingUser(ctx, user.ID) // best effort; never leave it half-made
			return nil, err
		}
		user.Pending = true
		return &LoginResponse{User: toUserResponse(user)}, nil
	}
	return s.issueTokens(ctx, user)
}

// Login checks the password with bcrypt and locks the account after too many failures.
func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	user, err := s.store.FindByLogin(ctx, req.Login)
	if errors.Is(err, ErrUserNotFound) {
		CheckPassword(dummyHash, req.Password) // same timing as a real check
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("looking up user: %w", err)
	}

	now := time.Now()

	// 1. Account lockout (per-account brute-force protection)
	if user.LockedUntil != nil && user.LockedUntil.After(now) {
		return nil, ErrAccountLocked
	}

	// 2. Compare password with stored bcrypt hash
	if !CheckPassword(user.PasswordHash, req.Password) {
		attempts := user.FailedAttempts + 1
		var lockUntil *time.Time
		if attempts >= s.cfg.MaxLoginAttempts {
			t := now.Add(s.cfg.LockoutDuration)
			lockUntil = &t
		}
		_ = s.store.SetLoginFailures(ctx, user.ID, attempts, lockUntil)
		if lockUntil != nil {
			return nil, ErrAccountLocked
		}
		// Same message as "user not found", so attackers can't tell which reg numbers exist.
		return nil, ErrInvalidCredentials
	}

	// 3. Success: reset the failure counter and issue JWTs
	_ = s.store.SetLoginFailures(ctx, user.ID, 0, nil)
	// Checked only after the right password, so it does not reveal which accounts exist.
	if user.Pending {
		return nil, ErrAccountPending
	}
	return s.issueTokens(ctx, user)
}

// Refresh exchanges a valid refresh token for a new pair (token rotation:
// the old refresh token is revoked so it can't be reused if stolen).
func (s *Service) Refresh(ctx context.Context, refreshToken string) (*LoginResponse, error) {
	if _, err := ValidateToken(refreshToken, s.cfg.JWTRefreshSecret); err != nil {
		return nil, ErrInvalidRefreshToken
	}

	tokenHash := HashToken(refreshToken)
	rt, err := s.store.FindRefreshToken(ctx, tokenHash)
	if err != nil || rt.Revoked || rt.ExpiresAt.Before(time.Now()) {
		return nil, ErrInvalidRefreshToken
	}

	user, err := s.store.FindByID(ctx, rt.UserID)
	if err != nil || user.Pending {
		return nil, ErrInvalidRefreshToken
	}

	_ = s.store.RevokeRefreshToken(ctx, tokenHash)
	return s.issueTokens(ctx, user)
}

// Logout revokes the refresh token so it can no longer be used.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	return s.store.RevokeRefreshToken(ctx, HashToken(refreshToken))
}

// Me returns the safe profile of the logged-in user.
func (s *Service) Me(ctx context.Context, userID string) (*UserResponse, error) {
	user, err := s.store.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	res := toUserResponse(user)
	return &res, nil
}

// UpdateProfile lets the logged-in student update their own profile fields.
func (s *Service) UpdateProfile(ctx context.Context, userID string, req UpdateProfileRequest) (*UserResponse, error) {
	name := strings.TrimSpace(req.FullName)
	if len(name) < 3 || len(name) > 100 {
		return nil, ErrInvalidName
	}
	user, err := s.store.UpdateStudentProfile(ctx, userID, name, req.Phone, req.HallName)
	if err != nil {
		return nil, err
	}
	res := toUserResponse(user)
	return &res, nil
}

// ListStudents returns the batch directory (safe UserResponse without passwords).
func (s *Service) ListStudents(ctx context.Context, batch string) ([]UserResponse, error) {
	return s.store.ListStudents(ctx, batch)
}

// GoogleConfig reports whether live Google Sign-In is configured or running in local dev sandbox.
func (s *Service) GoogleConfig() map[string]interface{} {
	enabled := strings.TrimSpace(s.cfg.GoogleClientID) != ""
	sandbox := !enabled && s.cfg.Env != "production"
	return map[string]interface{}{
		"enabled":      enabled,
		"client_id":    s.cfg.GoogleClientID,
		"sandbox_mode": sandbox,
	}
}

// GoogleLogin authenticates a student with Google OAuth 2.0.
// In production or when GOOGLE_CLIENT_ID is set, it verifies the RS256 Google ID token.
// First-time Google users supply their SUST CSE reg no (2021-2025) once via a signed pending_token.
func (s *Service) GoogleLogin(ctx context.Context, req GoogleLoginRequest) (*GoogleAuthResult, error) {
	var identity *GoogleIdentity
	var err error

	if strings.TrimSpace(req.PendingToken) != "" {
		identity, err = verifyPendingToken(req.PendingToken, s.cfg.JWTSecret)
		if err != nil {
			return nil, err
		}
	} else if strings.TrimSpace(req.IDToken) != "" {
		identity, err = s.googleVerifier.VerifyIDToken(ctx, req.IDToken)
		if err != nil {
			return nil, err
		}
	} else if s.cfg.GoogleClientID == "" && s.cfg.Env != "production" && strings.TrimSpace(req.DemoEmail) != "" {
		email := strings.ToLower(strings.TrimSpace(req.DemoEmail))
		if !strings.Contains(email, "@") || len(email) < 5 {
			return nil, ErrGoogleTokenInvalid
		}
		name := strings.TrimSpace(req.DemoName)
		if len(name) < 2 {
			name = strings.Split(email, "@")[0]
		}
		identity = &GoogleIdentity{Email: email, Name: name}
	} else {
		if s.cfg.GoogleClientID == "" {
			return nil, ErrGoogleNotConfigured
		}
		return nil, ErrGoogleTokenInvalid
	}

	// 1. Existing user with this Google email -> log in immediately!
	existing, err := s.store.FindByEmail(ctx, identity.Email)
	if err == nil && existing != nil {
		if existing.LockedUntil != nil && existing.LockedUntil.After(time.Now()) {
			return nil, ErrAccountLocked
		}
		if existing.Pending {
			return nil, ErrAccountPending
		}
		loginRes, err := s.issueTokens(ctx, existing)
		if err != nil {
			return nil, err
		}
		return &GoogleAuthResult{Login: loginRes}, nil
	}
	if err != nil && !errors.Is(err, ErrUserNotFound) {
		return nil, err
	}

	// 2. First-time Google student -> resolve or ask for SUST CSE registration number (2021-2025)
	regNo := strings.TrimSpace(req.RegNo)
	if regNo == "" {
		regNo = extractRegFromEmail(identity.Email)
	}
	if regNo == "" {
		pending, err := issuePendingToken(identity.Email, identity.Name, s.cfg.JWTSecret)
		if err != nil {
			return nil, err
		}
		return &GoogleAuthResult{
			NeedsRegNo:   true,
			PendingToken: pending,
			GoogleEmail:  identity.Email,
			GoogleName:   identity.Name,
		}, nil
	}

	if err := ValidateRegNo(regNo); err != nil {
		return nil, err
	}
	if strings.ToLower(identity.Email) != StudentEmail(regNo) { // only the SUST student email
		return nil, ErrStudentEmail
	}

	opaqueHash, err := randomOpaquePasswordHash()
	if err != nil {
		return nil, err
	}

	fullName := strings.TrimSpace(identity.Name)
	if len(fullName) < 3 {
		fullName = "SUST CSE Student"
	}

	created, err := s.store.CreateStudent(ctx, identity.Email, opaqueHash, regNo, fullName, "google")
	if err != nil {
		return nil, err
	}
	if s.approval { // same rule as normal signup: wait for the CR
		if err := s.store.SetPending(ctx, created.ID, true); err != nil {
			return nil, err
		}
		return nil, ErrAccountPending
	}
	loginRes, err := s.issueTokens(ctx, created)
	if err != nil {
		return nil, err
	}
	return &GoogleAuthResult{Login: loginRes}, nil
}

// ChangePassword updates the password and logs the user out everywhere.
func (s *Service) ChangePassword(ctx context.Context, userID, oldPass, newPass string) error {
	user, err := s.store.FindByID(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}
	if !CheckPassword(user.PasswordHash, oldPass) {
		return ErrWrongOldPassword
	}
	if err := ValidatePasswordStrength(newPass); err != nil {
		return err
	}
	newHash, err := HashPassword(newPass)
	if err != nil {
		return err
	}
	return s.store.UpdatePasswordAndRevokeSessions(ctx, userID, newHash)
}

// issueTokens creates an access + refresh JWT and stores the refresh token's SHA-256 hash.
func (s *Service) issueTokens(ctx context.Context, user *UserRecord) (*LoginResponse, error) {
	regNo := ""
	if user.Student != nil {
		regNo = user.Student.RegNo
	}

	pair, refreshHash, err := GenerateTokenPair(user.ID, user.Role, regNo,
		s.cfg.JWTSecret, s.cfg.JWTRefreshSecret, s.cfg.JWTAccessExpiry, s.cfg.JWTRefreshExpiry)
	if err != nil {
		return nil, err
	}

	if err := s.store.SaveRefreshToken(ctx, user.ID, refreshHash, time.Now().Add(s.cfg.JWTRefreshExpiry)); err != nil {
		return nil, fmt.Errorf("saving refresh token: %w", err)
	}

	return &LoginResponse{
		User:         toUserResponse(user),
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresAt:    pair.ExpiresAt,
	}, nil
}

// toUserResponse copies only the safe fields. PasswordHash is intentionally dropped here.
func toUserResponse(u *UserRecord) UserResponse {
	return UserResponse{
		ID:        u.ID,
		Email:     u.Email,
		Role:      u.Role,
		Student:   u.Student,
		Teacher:   u.Teacher,
		Pending:   u.Pending,
		CreatedAt: u.CreatedAt,
	}
}

// SeedDemoStudents adds representative students across all running SUST CSE batches
// (2021, 2022, 2023, 2024, 2025) so demo login works out of the box without PostgreSQL.
// Passwords are bcrypt-hashed here on the server; existing accounts are skipped safely.
func SeedDemoStudents(ctx context.Context, store Store) {
	demo := []struct{ reg, name, email string }{
		{"2021331020", "Tahmid Hasan", "2021331020@student.sust.edu"},
		{"2021331015", "Nusrat Jahan", "2021331015@student.sust.edu"},
		{"2022331020", "Sadia Rahman", "2022331020@student.sust.edu"},
		{"2022331033", "Rafiqul Islam", "2022331033@student.sust.edu"},
		{"2023331020", "Afif Zaman Khan", "2023331020@student.sust.edu"},
		{"2023331088", "Usama", "2023331088@student.sust.edu"},
		{"2023331019", "Tanvir Ahmed", "2023331019@student.sust.edu"},
		// Day 7: a few more CSE 23 classmates so the teacher's attendance sheet looks real
		{"2023331004", "Maliha Chowdhury", "2023331004@student.sust.edu"},
		{"2023331012", "Rakib Hasan", "2023331012@student.sust.edu"},
		{"2023331027", "Sumaiya Akter", "2023331027@student.sust.edu"},
		{"2023331041", "Arif Mahmud", "2023331041@student.sust.edu"},
		{"2023331056", "Nafisa Islam", "2023331056@student.sust.edu"},
		{"2024331020", "Farhan Sadik", "2024331020@student.sust.edu"},
		{"2024331045", "Mehedi Hasan", "2024331045@student.sust.edu"},
		{"2025331020", "Zarin Tasnim", "2025331020@student.sust.edu"},
		{"2025331011", "Nabil Chowdhury", "2025331011@student.sust.edu"},
	}
	hash, err := HashPassword("Password@123")
	if err != nil {
		return
	}
	for _, d := range demo {
		_, _ = store.CreateStudent(ctx, d.email, hash, d.reg, d.name, "local")
	}
}

// DemoTeacher is one seeded teacher account (Day 7). Teachers cannot sign up
// themselves: only the server creates them, so the "teacher" role can't be faked.
type DemoTeacher struct {
	Email, Code, Name, Designation string
}

// DemoTeachers are the fictional demo teachers. classroom.DefaultOfferings
// assigns each of them to courses by Email. Password for all: Teacher@123
var DemoTeachers = []DemoTeacher{
	{"rahman.dsa@sust.edu", "T-DSA", "Dr. Mahmudur Rahman", "Professor"},
	{"nasrin.db@sust.edu", "T-DBS", "Nasrin Akter", "Associate Professor"},
	{"kabir.web@sust.edu", "T-WEB", "Kabir Hossain", "Lecturer"},
}

// SeedDemoTeachers creates the demo teacher accounts if they don't exist yet.
// DemoAdminEmail is the one admin account the server creates (Day 8).
const DemoAdminEmail = "admin@sust.edu"

// SeedDemoAdmin creates admin@sust.edu if it does not exist yet.
// The password comes from ADMIN_PASSWORD (see config), default Admin@123.
func SeedDemoAdmin(ctx context.Context, store Store, password string) {
	if _, err := store.FindByEmail(ctx, DemoAdminEmail); err == nil {
		return
	}
	hash, err := HashPassword(password)
	if err != nil {
		return
	}
	_, _ = store.CreateAdmin(ctx, DemoAdminEmail, hash)
}

func SeedDemoTeachers(ctx context.Context, store Store) {
	hash, err := HashPassword("Teacher@123")
	if err != nil {
		return
	}
	for _, t := range DemoTeachers {
		if _, err := store.FindByEmail(ctx, t.Email); err == nil {
			continue
		}
		_, _ = store.CreateTeacher(ctx, t.Email, hash, t.Code, t.Name, t.Designation)
	}
}
