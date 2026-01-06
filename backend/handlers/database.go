package handlers

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"mongo-web-admin/models"
	"mongo-web-admin/mongo"
	"mongo-web-admin/storage"
)

type DatabaseHandler struct {
	storage *storage.Storage
	mongo   *mongo.ClientManager
}

func NewDatabaseHandler(s *storage.Storage, m *mongo.ClientManager) *DatabaseHandler {
	return &DatabaseHandler{
		storage: s,
		mongo:   m,
	}
}

func (h *DatabaseHandler) ensureConnected(connID string) error {
	_, uri, err := h.storage.GetConnection(connID)
	if err != nil {
		return err
	}

	_, err = h.mongo.Connect(connID, uri)
	return err
}

func (h *DatabaseHandler) ListDatabases(c *fiber.Ctx) error {
	connID := c.Params("connId")

	if err := h.ensureConnected(connID); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "CONNECTION_ERROR",
				Message: "Failed to connect to MongoDB",
				Details: err.Error(),
			},
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	databases, err := h.mongo.ListDatabases(ctx, connID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "QUERY_ERROR",
				Message: "Failed to list databases",
				Details: err.Error(),
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    databases,
	})
}

func (h *DatabaseHandler) GetStats(c *fiber.Ctx) error {
	connID := c.Query("connId")
	dbName := c.Params("db")

	if connID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Connection ID is required",
			},
		})
	}

	if err := h.ensureConnected(connID); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "CONNECTION_ERROR",
				Message: "Failed to connect to MongoDB",
				Details: err.Error(),
			},
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	stats, err := h.mongo.GetDatabaseStats(ctx, connID, dbName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "QUERY_ERROR",
				Message: "Failed to get database stats",
				Details: err.Error(),
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    stats,
	})
}
