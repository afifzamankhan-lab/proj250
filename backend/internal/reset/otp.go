// Package reset - Usama (2023331088), Day 6
// 6 digit email OTP diye password reset, Go te lekha.
package reset

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
)

// generateOTP: "048213" er moto random 6 digit code.
// crypto/rand use kori (math/rand na): math/rand age theke anuman kora jay,
// koyta code dekhlei attacker porer ta guess korte parto.
func generateOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// hashOTP: HMAC-SHA256(secret, userID + ":" + otp), hex e.
// shudhu ei hash save kori. server er secret chara leak hoya row theke 6 digit
// ber kora jay na (shudhu SHA-256 hole 1,000,000 code ek second e
// try kora jeto; secret key sheta atkay).
func hashOTP(secret, userID, otp string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(userID + ":" + otp))
	return hex.EncodeToString(mac.Sum(nil))
}

// otpMatches: constant time e compare (hmac.Equal), tai response er shomoy dekhe
// bojha jay na guess er shurur koyta digit thik chilo.
func otpMatches(secret, userID, otp, storedHash string) bool {
	return hmac.Equal([]byte(hashOTP(secret, userID, otp)), []byte(storedHash))
}
