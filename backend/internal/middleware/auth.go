package middleware

import (
	"strings"

	"tasktodo-backend/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

const (
	ctxUserIDKey   = "actor_id"
	ctxUsernameKey = "actor_username"
)

// JWTProtected validates Bearer JWT tokens and stores actor claims in Fiber Locals.
func JWTProtected(jwtSecret string) fiber.Handler {
	secret := []byte(jwtSecret)
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "missing or invalid authorization header"})
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.ErrUnauthorized
			}
			return secret, nil
		})
		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid or expired token"})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token claims"})
		}

		sub, _ := claims["sub"].(string)
		username, _ := claims["username"].(string)
		c.Locals(ctxUserIDKey, sub)
		c.Locals(ctxUsernameKey, username)
		return c.Next()
	}
}

// ExtractActorMeta builds ActorMeta from Fiber context (authenticated user + client IP/UA).
func ExtractActorMeta(c *fiber.Ctx) service.ActorMeta {
	actorID, _ := c.Locals(ctxUserIDKey).(string)
	actorUsername, _ := c.Locals(ctxUsernameKey).(string)
	return service.ActorMeta{
		ActorID:       actorID,
		ActorUsername: actorUsername,
		IPAddress:     c.IP(),
		UserAgent:     c.Get("User-Agent"),
	}
}
