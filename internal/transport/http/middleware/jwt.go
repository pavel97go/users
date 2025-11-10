package middleware

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"github.com/pavel97go/users/internal/apperr"
	"github.com/pavel97go/users/internal/config"
)

const userIDContextKey = "user_id"

type Claims struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}

func NewJWTMiddleware(jwtCfg config.JWTConfig) fiber.Handler {
	secret := []byte(jwtCfg.Secret)
	issuer := jwtCfg.Issuer

	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(apperr.ErrUnauthorized)
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 {
			return c.Status(fiber.StatusUnauthorized).JSON(apperr.ErrUnauthorized)
		}

		scheme := parts[0]
		if !strings.EqualFold(scheme, "Bearer") {
			return c.Status(fiber.StatusUnauthorized).JSON(apperr.ErrUnauthorized)
		}

		tokenStr := parts[1]
		if tokenStr == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(apperr.ErrUnauthorized)
		}

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenUnverifiable
			}
			return secret, nil
		})
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(apperr.ErrUnauthorized)
		}
		if !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(apperr.ErrUnauthorized)
		}
		if issuer != "" {
			tokenIssuer := claims.Issuer
			if tokenIssuer != "" && tokenIssuer != issuer {
				return c.Status(fiber.StatusUnauthorized).JSON(apperr.ErrUnauthorized)
			}
		}
		if claims.ExpiresAt != nil {
			expTime := claims.ExpiresAt.Time
			if time.Now().After(expTime) {
				return c.Status(fiber.StatusUnauthorized).JSON(apperr.ErrUnauthorized)
			}
		}

		if claims.UserID == 0 {
			return c.Status(fiber.StatusUnauthorized).JSON(apperr.ErrUnauthorized)
		}
		c.Locals(userIDContextKey, claims.UserID)

		return c.Next()
	}
}

func GetUserID(c *fiber.Ctx) (int64, bool) {
	v := c.Locals(userIDContextKey)
	if v == nil {
		return 0, false
	}

	id, ok := v.(int64)
	if !ok {
		return 0, false
	}

	return id, true
}

func RequireSameUser(c *fiber.Ctx) error {
	authUserID, ok := GetUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(apperr.ErrUnauthorized)
	}
	if authUserID == 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(apperr.ErrUnauthorized)
	}

	idStr := c.Params("id")
	if idStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(apperr.ErrInvalidInput)
	}

	pathID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperr.ErrInvalidInput)
	}
	if pathID <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(apperr.ErrInvalidInput)
	}

	if authUserID != pathID {
		return c.Status(fiber.StatusForbidden).JSON(apperr.ErrForbidden)
	}

	return nil
}
