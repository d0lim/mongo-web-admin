package handlers

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/xid"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"mongo-web-admin/models"
	"mongo-web-admin/mongo"
	"mongo-web-admin/storage"
)

type DocumentHandler struct {
	storage *storage.Storage
	mongo   *mongo.ClientManager
}

func NewDocumentHandler(s *storage.Storage, m *mongo.ClientManager) *DocumentHandler {
	return &DocumentHandler{
		storage: s,
		mongo:   m,
	}
}

func (h *DocumentHandler) ensureConnected(connID string) error {
	_, uri, err := h.storage.GetConnection(connID)
	if err != nil {
		return err
	}

	_, err = h.mongo.Connect(connID, uri)
	return err
}

func (h *DocumentHandler) List(c *fiber.Ctx) error {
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

	// Parse query parameters
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("pageSize", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	query := &models.QueryInput{
		Skip:  int64((page - 1) * pageSize),
		Limit: int64(pageSize),
	}

	// Parse filter
	if filterStr := c.Query("filter"); filterStr != "" {
		var filter map[string]interface{}
		if err := json.Unmarshal([]byte(filterStr), &filter); err == nil {
			query.Filter = filter
		}
	}

	// Parse sort
	if sortStr := c.Query("sort"); sortStr != "" {
		var sort map[string]interface{}
		if err := json.Unmarshal([]byte(sortStr), &sort); err == nil {
			query.Sort = sort
		}
	}

	// Parse projection
	if projStr := c.Query("projection"); projStr != "" {
		var proj map[string]interface{}
		if err := json.Unmarshal([]byte(projStr), &proj); err == nil {
			query.Projection = proj
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	documents, total, err := h.mongo.FindDocuments(ctx, connID, dbName, collName, query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "QUERY_ERROR",
				Message: "Failed to query documents",
				Details: err.Error(),
			},
		})
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    documents,
		Meta: &models.MetaInfo{
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	})
}

func (h *DocumentHandler) Get(c *fiber.Ctx) error {
	connID := c.Query("connId")
	dbName := c.Params("db")
	collName := c.Params("coll")
	idStr := c.Params("id")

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

	// Try to parse as ObjectID first
	id := parseID(idStr)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	doc, err := h.mongo.FindOneDocument(ctx, connID, dbName, collName, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "NOT_FOUND",
				Message: "Document not found",
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    doc,
	})
}

func (h *DocumentHandler) Create(c *fiber.Ctx) error {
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

	var doc models.Document
	if err := c.BodyParser(&doc); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Invalid document",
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

	insertedID, err := h.mongo.InsertDocument(ctx, connID, dbName, collName, doc)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INSERT_ERROR",
				Message: "Failed to insert document",
				Details: err.Error(),
			},
		})
	}

	doc["_id"] = insertedID

	return c.Status(fiber.StatusCreated).JSON(models.Response{
		Success: true,
		Data:    doc,
	})
}

func (h *DocumentHandler) Update(c *fiber.Ctx) error {
	connID := c.Query("connId")
	dbName := c.Params("db")
	collName := c.Params("coll")
	idStr := c.Params("id")

	if connID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Connection ID is required",
			},
		})
	}

	var doc models.Document
	if err := c.BodyParser(&doc); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Invalid document",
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

	id := parseID(idStr)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := h.mongo.UpdateDocument(ctx, connID, dbName, collName, id, doc); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "UPDATE_ERROR",
				Message: "Failed to update document",
				Details: err.Error(),
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    map[string]string{"message": "Document updated"},
	})
}

func (h *DocumentHandler) Delete(c *fiber.Ctx) error {
	connID := c.Query("connId")
	dbName := c.Params("db")
	collName := c.Params("coll")
	idStr := c.Params("id")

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

	id := parseID(idStr)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := h.mongo.DeleteDocument(ctx, connID, dbName, collName, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "DELETE_ERROR",
				Message: "Failed to delete document",
				Details: err.Error(),
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    map[string]string{"message": "Document deleted"},
	})
}

func (h *DocumentHandler) BulkDelete(c *fiber.Ctx) error {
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

	var input struct {
		IDs []string `json:"ids"`
	}
	if err := c.BodyParser(&input); err != nil || len(input.IDs) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Document IDs are required",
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

	// Parse IDs
	ids := make([]interface{}, len(input.IDs))
	for i, idStr := range input.IDs {
		ids[i] = parseID(idStr)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	deletedCount, err := h.mongo.BulkDeleteDocuments(ctx, connID, dbName, collName, ids)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "DELETE_ERROR",
				Message: "Failed to delete documents",
				Details: err.Error(),
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    map[string]int64{"deletedCount": deletedCount},
	})
}

func (h *DocumentHandler) Query(c *fiber.Ctx) error {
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

	// Save to query history
	history := &models.QueryHistory{
		ID:           xid.New().String(),
		ConnectionID: connID,
		Database:     dbName,
		Collection:   collName,
		Query:        query.Filter,
		CreatedAt:    time.Now(),
	}
	h.storage.AddQueryHistory(history)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	documents, total, err := h.mongo.FindDocuments(ctx, connID, dbName, collName, &query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "QUERY_ERROR",
				Message: "Failed to execute query",
				Details: err.Error(),
			},
		})
	}

	limit := query.Limit
	if limit <= 0 {
		limit = 20
	}
	totalPages := int(total) / int(limit)
	if int(total)%int(limit) > 0 {
		totalPages++
	}

	page := 1
	if query.Skip > 0 && limit > 0 {
		page = int(query.Skip/limit) + 1
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    documents,
		Meta: &models.MetaInfo{
			Total:      total,
			Page:       page,
			PageSize:   int(limit),
			TotalPages: totalPages,
		},
	})
}

func (h *DocumentHandler) Aggregate(c *fiber.Ctx) error {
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

	var input models.AggregateInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Invalid aggregation pipeline",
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

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	results, err := h.mongo.Aggregate(ctx, connID, dbName, collName, input.Pipeline)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "AGGREGATE_ERROR",
				Message: "Failed to execute aggregation",
				Details: err.Error(),
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    results,
	})
}

func (h *DocumentHandler) Export(c *fiber.Ctx) error {
	connID := c.Query("connId")
	dbName := c.Params("db")
	collName := c.Params("coll")
	format := c.Query("format", "json")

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

	query := &models.QueryInput{
		Limit: 10000, // Max export limit
	}

	// Parse filter
	if filterStr := c.Query("filter"); filterStr != "" {
		var filter map[string]interface{}
		if err := json.Unmarshal([]byte(filterStr), &filter); err == nil {
			query.Filter = filter
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	documents, _, err := h.mongo.FindDocuments(ctx, connID, dbName, collName, query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "EXPORT_ERROR",
				Message: "Failed to export documents",
				Details: err.Error(),
			},
		})
	}

	filename := fmt.Sprintf("%s_%s_%d", dbName, collName, time.Now().Unix())

	switch format {
	case "csv":
		c.Set("Content-Type", "text/csv")
		c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.csv", filename))
		return exportCSV(c, documents)
	default:
		c.Set("Content-Type", "application/json")
		c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.json", filename))
		return c.JSON(documents)
	}
}

func (h *DocumentHandler) GetQueryHistory(c *fiber.Ctx) error {
	connID := c.Query("connId")

	if connID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Connection ID is required",
			},
		})
	}

	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	if limit < 1 || limit > 100 {
		limit = 50
	}

	history, err := h.storage.GetQueryHistory(connID, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "DATABASE_ERROR",
				Message: "Failed to get query history",
			},
		})
	}

	if history == nil {
		history = []models.QueryHistory{}
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    history,
	})
}

func parseID(idStr string) interface{} {
	if oid, err := primitive.ObjectIDFromHex(idStr); err == nil {
		return oid
	}
	return idStr
}

func exportCSV(c *fiber.Ctx, documents []models.Document) error {
	if len(documents) == 0 {
		return c.SendString("")
	}

	// Collect all keys
	keys := make(map[string]bool)
	for _, doc := range documents {
		for k := range doc {
			keys[k] = true
		}
	}

	// Convert to ordered slice
	headers := make([]string, 0, len(keys))
	for k := range keys {
		headers = append(headers, k)
	}

	writer := csv.NewWriter(c.Response().BodyWriter())

	// Write header
	if err := writer.Write(headers); err != nil {
		return err
	}

	// Write rows
	for _, doc := range documents {
		row := make([]string, len(headers))
		for i, h := range headers {
			if v, ok := doc[h]; ok {
				row[i] = fmt.Sprintf("%v", v)
			}
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	writer.Flush()
	return writer.Error()
}
