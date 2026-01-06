package middleware

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"mongo-web-admin/config"
	"mongo-web-admin/models"
)

type AuthMiddleware struct {
	config *config.Config
}

func NewAuthMiddleware(cfg *config.Config) *AuthMiddleware {
	return &AuthMiddleware{config: cfg}
}

type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func (m *AuthMiddleware) Protected() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(models.Response{
				Success: false,
				Error: &models.ErrorInfo{
					Code:    "UNAUTHORIZED",
					Message: "Missing authorization header",
				},
			})
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			return c.Status(fiber.StatusUnauthorized).JSON(models.Response{
				Success: false,
				Error: &models.ErrorInfo{
					Code:    "UNAUTHORIZED",
					Message: "Invalid authorization header format",
				},
			})
		}

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(m.config.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(models.Response{
				Success: false,
				Error: &models.ErrorInfo{
					Code:    "UNAUTHORIZED",
					Message: "Invalid or expired token",
				},
			})
		}

		c.Locals("user", &models.User{
			Username: claims.Username,
			Role:     claims.Role,
		})

		return c.Next()
	}
}

func (m *AuthMiddleware) ReadOnlyCheck() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if m.config.ReadOnly {
			method := c.Method()
			if method == "POST" || method == "PUT" || method == "PATCH" || method == "DELETE" {
				// Allow auth endpoints
				path := c.Path()
				if strings.HasPrefix(path, "/api/v1/auth") {
					return c.Next()
				}

				return c.Status(fiber.StatusForbidden).JSON(models.Response{
					Success: false,
					Error: &models.ErrorInfo{
						Code:    "READ_ONLY",
						Message: "Server is in read-only mode",
					},
				})
			}
		}
		return c.Next()
	}
}

func (m *AuthMiddleware) GenerateAccessToken(username, role string) (string, error) {
	claims := &Claims{
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.config.JWTSecret))
}

func (m *AuthMiddleware) GenerateRefreshToken(username, role string) (string, error) {
	claims := &Claims{
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.config.JWTSecret))
}

func (m *AuthMiddleware) ValidateRefreshToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(m.config.JWTSecret), nil
	})

	if err != nil || !token.Valid {
		return nil, err
	}

	return claims, nil
}

func (m *AuthMiddleware) ValidatePassword(password string) bool {
	// For single admin mode, compare with hashed admin password
	// First, check if admin password is already hashed
	if strings.HasPrefix(m.config.AdminPassword, "$2") {
		err := bcrypt.CompareHashAndPassword([]byte(m.config.AdminPassword), []byte(password))
		return err == nil
	}
	// Plain text comparison (not recommended for production)
	return password == m.config.AdminPassword
}

func (m *AuthMiddleware) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func GetUser(c *fiber.Ctx) *models.User {
	user, ok := c.Locals("user").(*models.User)
	if !ok {
		return nil
	}
	return user
}
