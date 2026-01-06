package handlers

import (
	"context"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"mongo-web-admin/models"
	"mongo-web-admin/mongo"
	"mongo-web-admin/storage"
)

type MonitoringHandler struct {
	storage *storage.Storage
	mongo   *mongo.ClientManager
}

func NewMonitoringHandler(s *storage.Storage, m *mongo.ClientManager) *MonitoringHandler {
	return &MonitoringHandler{
		storage: s,
		mongo:   m,
	}
}

func (h *MonitoringHandler) ensureConnected(connID string) error {
	_, uri, err := h.storage.GetConnection(connID)
	if err != nil {
		return err
	}

	_, err = h.mongo.Connect(connID, uri)
	return err
}

func (h *MonitoringHandler) GetServerStatus(c *fiber.Ctx) error {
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

	status, err := h.mongo.GetServerStatus(ctx, connID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "QUERY_ERROR",
				Message: "Failed to get server status",
				Details: err.Error(),
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    status,
	})
}

func (h *MonitoringHandler) GetCurrentOperations(c *fiber.Ctx) error {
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

	operations, err := h.mongo.GetCurrentOperations(ctx, connID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "QUERY_ERROR",
				Message: "Failed to get current operations",
				Details: err.Error(),
			},
		})
	}

	if operations == nil {
		operations = []models.Operation{}
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    operations,
	})
}

func (h *MonitoringHandler) GetAuditLogs(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("pageSize", "50"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}

	offset := (page - 1) * pageSize

	logs, total, err := h.storage.GetAuditLogs(pageSize, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "DATABASE_ERROR",
				Message: "Failed to get audit logs",
			},
		})
	}

	if logs == nil {
		logs = []models.AuditLog{}
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    logs,
		Meta: &models.MetaInfo{
			Total:      total,
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	})
}
