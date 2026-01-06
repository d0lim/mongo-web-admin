package handlers

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"mongo-web-admin/models"
	"mongo-web-admin/mongo"
	"mongo-web-admin/storage"
)

type IndexHandler struct {
	storage *storage.Storage
	mongo   *mongo.ClientManager
}

func NewIndexHandler(s *storage.Storage, m *mongo.ClientManager) *IndexHandler {
	return &IndexHandler{
		storage: s,
		mongo:   m,
	}
}

func (h *IndexHandler) ensureConnected(connID string) error {
	_, uri, err := h.storage.GetConnection(connID)
	if err != nil {
		return err
	}

	_, err = h.mongo.Connect(connID, uri)
	return err
}

func (h *IndexHandler) List(c *fiber.Ctx) error {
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

	indexes, err := h.mongo.ListIndexes(ctx, connID, dbName, collName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "QUERY_ERROR",
				Message: "Failed to list indexes",
				Details: err.Error(),
			},
		})
	}

	if indexes == nil {
		indexes = []models.Index{}
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    indexes,
	})
}

func (h *IndexHandler) Create(c *fiber.Ctx) error {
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

	var input models.IndexInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Invalid index specification",
				Details: err.Error(),
			},
		})
	}

	if len(input.Keys) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Index keys are required",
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

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	indexName, err := h.mongo.CreateIndex(ctx, connID, dbName, collName, &input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "CREATE_ERROR",
				Message: "Failed to create index",
				Details: err.Error(),
			},
		})
	}

	return c.Status(fiber.StatusCreated).JSON(models.Response{
		Success: true,
		Data:    map[string]string{"name": indexName, "message": "Index created"},
	})
}

func (h *IndexHandler) Drop(c *fiber.Ctx) error {
	connID := c.Query("connId")
	dbName := c.Params("db")
	collName := c.Params("coll")
	indexName := c.Params("name")

	if connID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Connection ID is required",
			},
		})
	}

	if indexName == "_id_" {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Cannot drop the _id index",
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

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := h.mongo.DropIndex(ctx, connID, dbName, collName, indexName); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "DROP_ERROR",
				Message: "Failed to drop index",
				Details: err.Error(),
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    map[string]string{"message": "Index dropped"},
	})
}

func (h *IndexHandler) GetStats(c *fiber.Ctx) error {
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

	stats, err := h.mongo.GetIndexStats(ctx, connID, dbName, collName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "QUERY_ERROR",
				Message: "Failed to get index stats",
				Details: err.Error(),
			},
		})
	}

	if stats == nil {
		stats = []map[string]interface{}{}
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    stats,
	})
}

func (h *IndexHandler) Explain(c *fiber.Ctx) error {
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

	var query models.QueryInput
	if err := c.BodyParser(&query); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Invalid query",
				Details: err.Error(),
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

	result, err := h.mongo.Explain(ctx, connID, dbName, collName, &query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "EXPLAIN_ERROR",
				Message: "Failed to get execution plan",
				Details: err.Error(),
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    result,
	})
}
