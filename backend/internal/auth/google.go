package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const googleCertsURL = "https://www.googleapis.com/oauth2/v3/certs"

var (
	ErrGoogleNotConfigured = errors.New("Google Sign-In is not configured on this server (missing GOOGLE_CLIENT_ID)")
	ErrGoogleTokenInvalid  = errors.New("invalid or expired Google ID token")
	ErrGoogleUnverified    = errors.New("Google account email is not verified")
	ErrGooglePendingBad    = errors.New("Google registration session expired; please sign in with Google again")
)

// GoogleIdentity holds the verified identity extracted from a Google ID token.
type GoogleIdentity struct {
	Email string
	Name  string
}

// GoogleAuthResult is returned by POST /api/v1/auth/google.
// Either Login is populated (when signed in) OR NeedsRegNo is true (first-time Google
// user must provide their SUST CSE 2021-2025 registration number once).
type GoogleAuthResult struct {
	NeedsRegNo   bool           `json:"needs_registration_number,omitempty"`
	PendingToken string         `json:"pending_token,omitempty"`
	GoogleEmail  string         `json:"google_email,omitempty"`
	GoogleName   string         `json:"google_name,omitempty"`
	Login        *LoginResponse `json:"login,omitempty"`
}

type googleClaims struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	jwt.RegisteredClaims
}

type googlePendingClaims struct {
	Purpose string `json:"purpose"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	jwt.RegisteredClaims
}

type jwkKey struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
}

type jwkSet struct {
	Keys []jwkKey `json:"keys"`
}

// GoogleVerifier verifies Google Sign-In RS256 ID tokens using Google's public JWKS.
type GoogleVerifier struct {
	clientID   string
	httpClient *http.Client
	mu         sync.RWMutex
	keys       map[string]*rsa.PublicKey
	expiresAt  time.Time
}

func NewGoogleVerifier(clientID string) *GoogleVerifier {
	return &GoogleVerifier{
		clientID:   strings.TrimSpace(clientID),
		httpClient: &http.Client{Timeout: 8 * time.Second},
		keys:       make(map[string]*rsa.PublicKey),
	}
}

// VerifyIDToken verifies signature (RS256), issuer, audience, expiry, and email_verified.
func (v *GoogleVerifier) VerifyIDToken(ctx context.Context, rawToken string) (*GoogleIdentity, error) {
	if v.clientID == "" {
		return nil, ErrGoogleNotConfigured
	}
	if strings.TrimSpace(rawToken) == "" {
		return nil, ErrGoogleTokenInvalid
	}

	token, err := jwt.ParseWithClaims(rawToken, &googleClaims{}, func(t *jwt.Token) (interface{}, error) {
		if t.Method.Alg() != jwt.SigningMethodRS256.Alg() {
			return nil, fmt.Errorf("%w: %v", ErrInvalidAlg, t.Header["alg"])
		}
		kid, _ := t.Header["kid"].(string)
		if kid == "" {
			return nil, ErrGoogleTokenInvalid
		}
		return v.getPublicKey(ctx, kid)
	})
	if err != nil || !token.Valid {
		return nil, ErrGoogleTokenInvalid
	}

	claims, ok := token.Claims.(*googleClaims)
	if !ok {
		return nil, ErrGoogleTokenInvalid
	}
	if !claims.EmailVerified || strings.TrimSpace(claims.Email) == "" {
		return nil, ErrGoogleUnverified
	}
	if claims.Issuer != "https://accounts.google.com" && claims.Issuer != "accounts.google.com" {
		return nil, ErrGoogleTokenInvalid
	}

	audMatch := false
	for _, a := range claims.Audience {
		if a == v.clientID {
			audMatch = true
			break
		}
	}
	if !audMatch {
		return nil, ErrGoogleTokenInvalid
	}

	name := strings.TrimSpace(claims.Name)
	if name == "" {
		name = strings.Split(claims.Email, "@")[0]
	}

	return &GoogleIdentity{
		Email: strings.ToLower(strings.TrimSpace(claims.Email)),
		Name:  name,
	}, nil
}

func (v *GoogleVerifier) getPublicKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	v.mu.RLock()
	if time.Now().Before(v.expiresAt) {
		if key, ok := v.keys[kid]; ok {
			v.mu.RUnlock()
			return key, nil
		}
	}
	v.mu.RUnlock()

	if err := v.refreshKeys(ctx); err != nil {
		return nil, err
	}

	v.mu.RLock()
	defer v.mu.RUnlock()
	key, ok := v.keys[kid]
	if !ok {
		return nil, ErrGoogleTokenInvalid
	}
	return key, nil
}

func (v *GoogleVerifier) refreshKeys(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, googleCertsURL, nil)
	if err != nil {
		return err
	}
	resp, err := v.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("google certs returned HTTP %d", resp.StatusCode)
	}

	var set jwkSet
	if err := json.NewDecoder(resp.Body).Decode(&set); err != nil {
		return err
	}

	parsed := make(map[string]*rsa.PublicKey)
	for _, k := range set.Keys {
		if k.Kty != "RSA" || k.Kid == "" {
			continue
		}
		pub, err := parseRSAPublicKey(k.N, k.E)
		if err == nil {
			parsed[k.Kid] = pub
		}
	}

	v.mu.Lock()
	v.keys = parsed
	v.expiresAt = time.Now().Add(30 * time.Minute)
	v.mu.Unlock()
	return nil
}

func parseRSAPublicKey(nStr, eStr string) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(nStr)
	if err != nil {
		return nil, err
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(eStr)
	if err != nil {
		return nil, err
	}
	n := new(big.Int).SetBytes(nBytes)
	e := 0
	for _, b := range eBytes {
		e = e<<8 + int(b)
	}
	if e == 0 {
		return nil, errors.New("invalid RSA exponent")
	}
	return &rsa.PublicKey{N: n, E: e}, nil
}

// issuePendingToken signs a 5-minute token proving Google email verification while
// the student types their SUST CSE registration number.
func issuePendingToken(email, name, secret string) (string, error) {
	now := time.Now()
	claims := googlePendingClaims{
		Purpose: "google_link",
		Email:   email,
		Name:    name,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(5 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString([]byte(secret))
}

func verifyPendingToken(rawToken, secret string) (*GoogleIdentity, error) {
	tok, err := jwt.ParseWithClaims(rawToken, &googlePendingClaims{}, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, ErrInvalidAlg
		}
		return []byte(secret), nil
	})
	if err != nil || !tok.Valid {
		return nil, ErrGooglePendingBad
	}
	claims, ok := tok.Claims.(*googlePendingClaims)
	if !ok || claims.Purpose != "google_link" || claims.Email == "" {
		return nil, ErrGooglePendingBad
	}
	return &GoogleIdentity{Email: claims.Email, Name: claims.Name}, nil
}

var emailRegNoExtractor = regexp.MustCompile(`^((?:2021|2022|2023|2024|2025)331\d{3})@`)

// extractRegFromEmail auto-detects a SUST student email like 2023331020@student.sust.edu.
func extractRegFromEmail(email string) string {
	m := emailRegNoExtractor.FindStringSubmatch(strings.ToLower(strings.TrimSpace(email)))
	if len(m) == 2 {
		return m[1]
	}
	return ""
}

// randomOpaquePasswordHash generates a cryptographically random bcrypt hash for OAuth-only users
// so their password_hash column is non-empty and cannot be guessed with password login.
func randomOpaquePasswordHash() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return HashPassword(hex.EncodeToString(buf))
}
