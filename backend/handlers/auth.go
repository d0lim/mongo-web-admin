package handlers

import (
	"github.com/gofiber/fiber/v2"
	"mongo-web-admin/config"
	"mongo-web-admin/middleware"
	"mongo-web-admin/models"
)

type AuthHandler struct {
	config *config.Config
	auth   *middleware.AuthMiddleware
}

func NewAuthHandler(cfg *config.Config, auth *middleware.AuthMiddleware) *AuthHandler {
	return &AuthHandler{
		config: cfg,
		auth:   auth,
	}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var input models.LoginInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Invalid request body",
			},
		})
	}

	if input.Username == "" || input.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Username and password are required",
			},
		})
	}

	// Validate credentials
	if input.Username != h.config.AdminUser || !h.auth.ValidatePassword(input.Password) {
		return c.Status(fiber.StatusUnauthorized).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_CREDENTIALS",
				Message: "Invalid username or password",
			},
		})
	}

	// Generate tokens
	accessToken, err := h.auth.GenerateAccessToken(input.Username, "admin")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "TOKEN_ERROR",
				Message: "Failed to generate access token",
			},
		})
	}

	refreshToken, err := h.auth.GenerateRefreshToken(input.Username, "admin")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "TOKEN_ERROR",
				Message: "Failed to generate refresh token",
			},
		})
	}

	// Set refresh token as HttpOnly cookie
	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		HTTPOnly: true,
		Secure:   true,
		SameSite: "Strict",
		MaxAge:   7 * 24 * 60 * 60, // 7 days
	})

	return c.JSON(models.Response{
		Success: true,
		Data: models.LoginResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			ExpiresIn:    15 * 60, // 15 minutes in seconds
		},
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// Clear refresh token cookie
	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    "",
		HTTPOnly: true,
		Secure:   true,
		SameSite: "Strict",
		MaxAge:   -1,
	})

	return c.JSON(models.Response{
		Success: true,
		Data:    map[string]string{"message": "Logged out successfully"},
	})
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	refreshToken := c.Cookies("refresh_token")
	if refreshToken == "" {
		// Try to get from body
		var body struct {
			RefreshToken string `json:"refreshToken"`
		}
		if err := c.BodyParser(&body); err == nil && body.RefreshToken != "" {
			refreshToken = body.RefreshToken
		}
	}

	if refreshToken == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "NO_REFRESH_TOKEN",
				Message: "No refresh token provided",
			},
		})
	}

	claims, err := h.auth.ValidateRefreshToken(refreshToken)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_TOKEN",
				Message: "Invalid or expired refresh token",
			},
		})
	}

	accessToken, err := h.auth.GenerateAccessToken(claims.Username, claims.Role)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "TOKEN_ERROR",
				Message: "Failed to generate access token",
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data: models.LoginResponse{
			AccessToken: accessToken,
			ExpiresIn:   15 * 60,
		},
	})
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	user := middleware.GetUser(c)
	if user == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "UNAUTHORIZED",
				Message: "Not authenticated",
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    user,
	})
}
