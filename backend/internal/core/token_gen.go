package core

import (
	crand "crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"math/big"
)

// linkTokenBytes is the number of random bytes used for a verification link
// token. 32 bytes (256 bits) makes the token infeasible to guess.
const linkTokenBytes = 32

// GenerateLinkToken returns a long, opaque, URL-safe random token suitable for
// embedding in a verification link. Unlike the short, human-typable
// verification code, this token carries no user data: the backend maps it to an
// email address server-side, so the email address never appears in the URL (and
// therefore never in browser history, server logs, or the Referer header).
func GenerateLinkToken() (string, error) {
	b := make([]byte, linkTokenBytes)
	if _, err := crand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate link token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

type TokenGenerator interface {
	GenerateToken() (string, error)
}

type RandomTokenGenerator struct{}

func NewRandomTokenGenerator() *RandomTokenGenerator {
	return &RandomTokenGenerator{}
}

func generateRandomNumber(max int) (int, error) {
	num, err := crand.Int(crand.Reader, big.NewInt(int64(max)))
	if err != nil {
		log.Printf("failed to generate random number (max %v): %v", max, err)
		return 0, fmt.Errorf("failed to generate random number: %w", err)
	}
	return int(num.Int64()), nil
}

// Cryptographically random shuffle
func cryptoShuffle[T any](s []T) error {
	for i := len(s) - 1; i > 0; i-- {
		// random j in [0, i]
		j, err := generateRandomNumber(i + 1)
		if err != nil {
			return err
		}
		s[i], s[j] = s[j], s[i]
	}
	return nil
}

func (tg *RandomTokenGenerator) GenerateToken() (string, error) {
	const (
		// Without 0, O, 1, I and L: users type these codes over and mix those up.
		letters = "ABCDEFGHJKMNPQRSTUVWXYZ"
		digits  = "23456789"
		length  = 6
	)
	token := make([]byte, length)

	// Anywhere between 2 and 6 digits
	numDigits, err := generateRandomNumber(4)
	if err != nil {
		return "", err
	}
	numDigits += 2

	// Add the digits first
	for i := range numDigits {
		r, err := generateRandomNumber(len(digits))
		if err != nil {
			return "", err
		}
		token[i] = digits[r]
	}

	// Fill remaining characters from full charset
	const charset = letters + digits
	for i := numDigits; i < length; i++ {
		r, err := generateRandomNumber(len(charset))
		if err != nil {
			return "", err
		}
		token[i] = charset[r]
	}

	// Shuffle to avoid predictable digit positions
	err = cryptoShuffle(token)
	return string(token), err
}

// for testing purposes it's useful to have a static token
// in production the RandomTokenGenerator should always be used
type StaticTokenGenerator struct {
	Token string
}

func (tg *StaticTokenGenerator) GenerateToken() (string, error) {
	return tg.Token, nil
}
