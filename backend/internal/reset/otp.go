// Package reset - Authored by Usama (2023331088) - Day 6
// Password reset with a 6-digit email OTP, written in Go.
package reset

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
)

// generateOTP returns a random 6-digit code such as "048213".
// crypto/rand (not math/rand) is used: math/rand is predictable, so an attacker
// who sees a few codes could guess the next one.
func generateOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// hashOTP returns HMAC-SHA256(secret, userID + ":" + otp) as hex.
// We store only this hash. Without the server secret, a leaked database row
// cannot be turned back into the 6 digits (a plain SHA-256 of 1,000,000
// possible codes could be brute-forced in a second; the secret key prevents that).
func hashOTP(secret, userID, otp string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(userID + ":" + otp))
	return hex.EncodeToString(mac.Sum(nil))
}

// otpMatches compares in constant time (hmac.Equal), so the response time does not
// reveal how many leading characters of a guess were correct.
func otpMatches(secret, userID, otp, storedHash string) bool {
	return hmac.Equal([]byte(hashOTP(secret, userID, otp)), []byte(storedHash))
}
