package handlers

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"mongo-web-admin/models"
	"mongo-web-admin/mongo"
	"mongo-web-admin/storage"
)

type CollectionHandler struct {
	storage *storage.Storage
	mongo   *mongo.ClientManager
}

func NewCollectionHandler(s *storage.Storage, m *mongo.ClientManager) *CollectionHandler {
	return &CollectionHandler{
		storage: s,
		mongo:   m,
	}
}

func (h *CollectionHandler) ensureConnected(connID string) error {
	_, uri, err := h.storage.GetConnection(connID)
	if err != nil {
		return err
	}

	_, err = h.mongo.Connect(connID, uri)
	return err
}

func (h *CollectionHandler) List(c *fiber.Ctx) error {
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

	collections, err := h.mongo.ListCollections(ctx, connID, dbName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "QUERY_ERROR",
				Message: "Failed to list collections",
				Details: err.Error(),
			},
		})
	}

	if collections == nil {
		collections = []models.Collection{}
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    collections,
	})
}

func (h *CollectionHandler) GetStats(c *fiber.Ctx) error {
	connID := c.Query("connId")
	dbName := c.Params("db")
	collName := c.Params("coll")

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

	stats, err := h.mongo.GetCollectionStats(ctx, connID, dbName, collName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "QUERY_ERROR",
				Message: "Failed to get collection stats",
				Details: err.Error(),
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    stats,
	})
}

func (h *CollectionHandler) Create(c *fiber.Ctx) error {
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

	var input struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&input); err != nil || input.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Collection name is required",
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

	if err := h.mongo.CreateCollection(ctx, connID, dbName, input.Name); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "CREATE_ERROR",
				Message: "Failed to create collection",
				Details: err.Error(),
			},
		})
	}

	return c.Status(fiber.StatusCreated).JSON(models.Response{
		Success: true,
		Data:    map[string]string{"message": "Collection created", "name": input.Name},
	})
}

func (h *CollectionHandler) Drop(c *fiber.Ctx) error {
	connID := c.Query("connId")
	dbName := c.Params("db")
	collName := c.Params("coll")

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

	if err := h.mongo.DropCollection(ctx, connID, dbName, collName); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "DROP_ERROR",
				Message: "Failed to drop collection",
				Details: err.Error(),
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    map[string]string{"message": "Collection dropped"},
	})
}
