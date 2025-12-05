package utils

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrNoSecret = errors.New("SECRETE_KEY not set")

func GenerateToken(userID string, role string) (string, error) {
	secret := os.Getenv("SECRETE_KEY")
	if secret == "" {
		return "", ErrNoSecret
	}

	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp": time.Now().Add(60 * 24 * time.Hour).Unix(),

		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// IMPORTANT: pass secret as []byte
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}
	return signed, nil
}
