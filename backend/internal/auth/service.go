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

// dummyHash: user na thakle ei asol bcrypt hash ta use kori.
// tokhono bcrypt chalai jate "user nai" ar "bhul password" e same shomoy lage,
// nahole attacker shomoy mepe bujhe felto kon reg no ase.
var dummyHash, _ = HashPassword("dummy-password-for-timing-1")

type Service struct {
	store          Store
	cfg            *config.Config
	googleVerifier *GoogleVerifier
	mailer         Mailer // EnableSignupOTP set kore: tahole signup e email code lage
	devOTP         bool
	approval       bool            // EnableApproval set kore: notun student CR er jonno opekkha kore
	crs            map[string]bool // CR er reg no (fallback)
	crCheck        func(regNo string) bool
}

func NewService(store Store, cfg *config.Config) *Service {
	return &Service{
		store:          store,
		cfg:            cfg,
		googleVerifier: NewGoogleVerifier(cfg.GoogleClientID),
	}
}

// Signup: CSE 23 (2023331xxx) er student nije register kore.
// thik hole shathe shathe login hoye jay (token ferot dey).
func (s *Service) Signup(ctx context.Context, req SignupRequest) (*LoginResponse, error) {
	normalizeSignup(&req)

	if err := ValidateRegNo(req.RegNo); err != nil {
		return nil, err
	}
	if s.addedByCR(ctx, req.RegNo) {
		return nil, ErrAddedByCR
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
	// email OTP: ei email e pathano code thik holei account bane.
	if s.mailer != nil {
		if err := s.checkSignupCode(req.Email, req.EmailToken, req.OTP); err != nil {
			return nil, err
		}
	}

	// shudhu bcrypt hash save hoy, asol password kokhono na.
	hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.store.CreateStudent(ctx, req.Email, hash, req.RegNo, req.FullName, "local")
	if err != nil {
		return nil, err
	}
	// CR approval: ekhon token nai, CR approve korle student login korbe.
	if s.approval {
		if err := s.store.SetPending(ctx, user.ID, true); err != nil {
			_ = s.store.DeletePendingUser(ctx, user.ID) // jototuku pari; adha banano obosthay rakhi na
			return nil, err
		}
		user.Pending = true
		return &LoginResponse{User: toUserResponse(user)}, nil
	}
	return s.issueTokens(ctx, user)
}

// Login: bcrypt diye password check kore, beshi bhul hole account lock kore.
func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	user, err := s.store.FindByLogin(ctx, req.Login)
	if errors.Is(err, ErrUserNotFound) {
		CheckPassword(dummyHash, req.Password) // asol check er moto same shomoy
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("looking up user: %w", err)
	}

	now := time.Now()

	// 1. account lock (ekta account e brute force atkano)
	if user.LockedUntil != nil && user.LockedUntil.After(now) {
		return nil, ErrAccountLocked
	}

	// 2. password ke save kora bcrypt hash er shathe milai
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
		// "user nai" er moto same message, tai attacker bujhe na kon reg no ase.
		return nil, ErrInvalidCredentials
	}

	// 3. thik hole: bhul er count 0 kore JWT dei
	_ = s.store.SetLoginFailures(ctx, user.ID, 0, nil)
	// thik password er porei check kori, tai kon account ase sheta bojha jay na.
	if user.Pending {
		return nil, ErrAccountPending
	}
	return s.issueTokens(ctx, user)
}

// Refresh: valid refresh token diye notun pair dey (token rotation:
// purono refresh token batil hoy, churi hoileo r use kora jay na).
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

// Logout: refresh token batil kore, r use kora jay na.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	return s.store.RevokeRefreshToken(ctx, HashToken(refreshToken))
}

// Me: login kora user er safe profile dey.
func (s *Service) Me(ctx context.Context, userID string) (*UserResponse, error) {
	user, err := s.store.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	res := toUserResponse(user)
	return &res, nil
}

// UpdateProfile: login kora student nijer profile bodlay.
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

// ListStudents: batch er list (password chara safe UserResponse).
func (s *Service) ListStudents(ctx context.Context, batch string) ([]UserResponse, error) {
	return s.store.ListStudents(ctx, batch)
}

// GoogleConfig: live Google Sign-In set ase naki local sandbox e cholche.
func (s *Service) GoogleConfig() map[string]interface{} {
	enabled := strings.TrimSpace(s.cfg.GoogleClientID) != ""
	sandbox := !enabled && s.cfg.Env != "production"
	return map[string]interface{}{
		"enabled":      enabled,
		"client_id":    s.cfg.GoogleClientID,
		"sandbox_mode": sandbox,
	}
}

// GoogleLogin: Google OAuth 2.0 diye student login.
// production e ba GOOGLE_CLIENT_ID thakle RS256 Google ID token verify kore.
// prothombar Google user sign kora pending_token diye ekbar CSE 23 er reg no dey.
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

	// 1. ei Google email er user age thekei ase -> shoja login!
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

	// 2. prothombar Google student -> CSE 23 er reg no ber kori ba chai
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
	if strings.ToLower(identity.Email) != StudentEmail(regNo) { // shudhu SUST student email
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
	if s.approval { // normal signup er moto i: CR er jonno opekkha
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

// ChangePassword: password bodlay ar sob jaygay logout kore dey.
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

// issueTokens: access + refresh JWT banay, refresh token er SHA-256 hash save kore.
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

// toUserResponse: shudhu safe field copy kore. PasswordHash iccha kore bad.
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

// SeedDemoStudents: amra duijon (CSE 23), jate notun install e login kora jay.
// baki sob CSE 23 student asol: CR tader CR Panel e add kore
// (students.go) ar protyeke nijer password set kore. age theke thakle skip.
func SeedDemoStudents(ctx context.Context, store Store) {
	demo := []struct{ reg, name, email string }{
		{"2023331020", "Afif Zaman Khan", "2023331020@student.sust.edu"},
		{"2023331088", "Usama Khan", "2023331088@student.sust.edu"},
	}
	hash, err := HashPassword("Password@123")
	if err != nil {
		return
	}
	for _, d := range demo {
		_, _ = store.CreateStudent(ctx, d.email, hash, d.reg, d.name, "local")
	}
}

// CourseTeacher: server je teacher account banay tar ekta.
type CourseTeacher struct {
	Email, Code, Name, Designation string
}

// CourseTeachers: 3/1 e CSE 23 er teacher (department er course list theke).
// code holo routine er initial. classroom.DefaultOfferings Email diye protyek ke
// tar course dey. password ashe TEACHER_PASSWORD theke.
var CourseTeachers = []CourseTeacher{
	{"hac.cse23@sust.edu", "HAC", "Dr. Husne Ara Chowdhury", "Teacher, CSE"},
	{"mm.cse23@sust.edu", "MM", "Md. Masum", "Teacher, CSE"},
	{"aat.cse23@sust.edu", "AAT", "Abdullah Al Thaki", "Teacher, CSE"},
	{"msi.cse23@sust.edu", "MSI", "Md. Shymon Islam", "Teacher, CSE"},
	{"fif.cse23@sust.edu", "FIF", "MD Fahimul Islam Fahim", "Teacher, CSE"},
}

// SeedDemoTeachers: demo teacher account na thakle banay.
// DemoAdminEmail: server je ekta admin account banay (Day 8).
const DemoAdminEmail = "admin@sust.edu"

// SeedDemoAdmin: admin@sust.edu na thakle banay.
// password ashe ADMIN_PASSWORD theke (config dekh), default Admin@123.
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

// SeedTeachers: course teacher na thakle banay.
func SeedTeachers(ctx context.Context, store Store, password string) {
	hash, err := HashPassword(password)
	if err != nil {
		return
	}
	for _, t := range CourseTeachers {
		if _, err := store.FindByEmail(ctx, t.Email); err == nil {
			continue
		}
		_, _ = store.CreateTeacher(ctx, t.Email, hash, t.Code, t.Name, t.Designation)
	}
}
