package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var emailRx = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func ValidateEmail(email string) bool { return emailRx.MatchString(strings.TrimSpace(email)) }

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func HMACSHA256(secret string, payload []byte) []byte {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(payload)
	return m.Sum(nil)
}

func HMACHex(secret string, payload []byte) string {
	return hex.EncodeToString(HMACSHA256(secret, payload))
}

func RandomDigits(n int) string {
	out := make([]byte, n)
	for i := range out {
		var b [1]byte
		_, _ = rand.Read(b[:])
		out[i] = byte('0' + int(b[0]%10))
	}
	return string(out)
}

func LuhnGenerate(prefix string, totalLen int) (string, error) {
	if len(prefix) >= totalLen {
		return "", errors.New("prefix too long")
	}
	body := prefix + RandomDigits(totalLen-len(prefix)-1)
	check, err := luhnCheckDigit(body)
	if err != nil {
		return "", err
	}
	return body + string(check), nil
}

func luhnCheckDigit(body string) (byte, error) {
	sum := 0
	double := true
	for i := len(body) - 1; i >= 0; i-- {
		d := int(body[i] - '0')
		if d < 0 || d > 9 {
			return 0, errors.New("invalid digit")
		}
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return byte('0' + (10-sum%10)%10), nil
}

func ValidateCardNumber(number string) bool {
	sum := 0
	double := false
	for i := len(number) - 1; i >= 0; i-- {
		d := int(number[i] - '0')
		if d < 0 || d > 9 {
			return false
		}
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}

func EncryptPGP(plaintext, publicKey string) ([]byte, error) {
	if publicKey == "" {
		return nil, errors.New("pgp public key is required")
	}
	// Placeholder PGP-compatible envelope for the scaffold.
	// In production, replace with actual OpenPGP or PGP implementation.
	return []byte(fmt.Sprintf("PGP:%s:%d:%s", publicKey, time.Now().UnixNano(), plaintext)), nil
}

func DecryptPGP(ciphertext []byte, privateKey string) (string, error) {
	if privateKey == "" {
		return "", errors.New("pgp private key is required")
	}
	parts := strings.SplitN(string(ciphertext), ":", 4)
	if len(parts) != 4 || parts[0] != "PGP" {
		return "", errors.New("invalid ciphertext")
	}
	return parts[3], nil
}

func CVVHash(cvv string) (string, error) {
	return HashPassword(cvv)
}

func MaskCard(number string) string {
	if len(number) < 4 {
		return number
	}
	return strings.Repeat("*", int(math.Max(0, float64(len(number)-4)))) + number[len(number)-4:]
}
