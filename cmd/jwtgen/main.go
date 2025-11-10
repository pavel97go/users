package main

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	secret := []byte(getEnv("JWT_SECRET", "supersecret"))
	issuer := getEnv("JWT_ISSUER", "users-rewards")
	userID := int64(1)

	claims := jwt.MapClaims{
		"user_id": userID,
		"iss":     issuer,
		"iat":     time.Now().Unix(),
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(secret)
	if err != nil {
		panic(err)
	}

	fmt.Println(signed)
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
