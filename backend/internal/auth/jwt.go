package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrInvalidToken = errors.New("invalid or expired token")
	ErrInvalidAlg   = errors.New("unexpected signing method")
)

// CustomClaims: JWT er bhitore ja rakhi.
// JWT payload shudhu base64 (jwt.io te jekeu khulte pare), encrypt na,
// tai ekhane shudhu gopon na emon id rakhi: password ba email kokhono na.
type CustomClaims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	RegNo  string `json:"reg_no,omitempty"` // handler jante pare "kon student", request ke bishwas na kore
	jwt.RegisteredClaims
}

// TokenPair: access ar refresh token duita
type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// GenerateTokenPair: 15 minute er access token ar 7 diner refresh token banay
func GenerateTokenPair(userID, role, regNo, accessSecret, refreshSecret string, accessExpiry, refreshExpiry time.Duration) (*TokenPair, string, error) {
	now := time.Now()
	accessExp := now.Add(accessExpiry)
	refreshExp := now.Add(refreshExpiry)

	// 1. access token (default 15m)
	accessClaims := CustomClaims{
		UserID: userID,
		Role:   role,
		RegNo:  regNo,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(accessExp),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ID:        uuid.New().String(),
		},
	}

	accessTokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenStr, err := accessTokenObj.SignedString([]byte(accessSecret))
	if err != nil {
		return nil, "", fmt.Errorf("failed to sign access token: %w", err)
	}

	// 2. refresh token (default 7d)
	refreshClaims := CustomClaims{
		UserID: userID,
		Role:   role,
		RegNo:  regNo,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(refreshExp),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ID:        uuid.New().String(),
		},
	}

	refreshTokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenStr, err := refreshTokenObj.SignedString([]byte(refreshSecret))
	if err != nil {
		return nil, "", fmt.Errorf("failed to sign refresh token: %w", err)
	}

	// refresh token er SHA-256 hash, database e eta i rakhi
	refreshTokenHash := HashToken(refreshTokenStr)

	return &TokenPair{
		AccessToken:  accessTokenStr,
		RefreshToken: refreshTokenStr,
		ExpiresAt:    accessExp,
	}, refreshTokenHash, nil
}

// ValidateToken: JWT parse kore check kore, signing method kora kori bhabe dekhe
func ValidateToken(tokenStr, secret string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &CustomClaims{}, func(t *jwt.Token) (interface{}, error) {
		// kora check: keyfunc er bhitore signing method dekhi
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok || t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("%w: %v", ErrInvalidAlg, t.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// HashToken: refresh token rakhar jonno SHA-256 hash banay
func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
