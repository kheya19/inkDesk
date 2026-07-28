package utils

import (
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func getExpirySeconds(envKey string, fallback int64) int64 {
	val := os.Getenv(envKey)
	seconds, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return fallback
	}
	return seconds
}

func GenerateAccessToken(userID uuid.UUID) (string, error) {
	expiry := getExpirySeconds("JWT_ACCESS_EXPIRY", 900)
	claims := jwt.MapClaims{
		"user_id": userID.String(),
		"type":    "access",
		"exp":     time.Now().Add(time.Duration(expiry) * time.Second).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

func GenerateRefreshToken(userID uuid.UUID) (string, error) {
	expiry := getExpirySeconds("JWT_REFRESH_EXPIRY", 604800)
	claims := jwt.MapClaims{
		"user_id": userID.String(),
		"type":    "refresh",
		"exp":     time.Now().Add(time.Duration(expiry) * time.Second).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}
