package handlers

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/xid"
	"mongo-web-admin/models"
	"mongo-web-admin/mongo"
	"mongo-web-admin/storage"
)

type ConnectionHandler struct {
	storage *storage.Storage
	mongo   *mongo.ClientManager
}

func NewConnectionHandler(s *storage.Storage, m *mongo.ClientManager) *ConnectionHandler {
	return &ConnectionHandler{
		storage: s,
		mongo:   m,
	}
}

func (h *ConnectionHandler) List(c *fiber.Ctx) error {
	connections, err := h.storage.ListConnections()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "DATABASE_ERROR",
				Message: "Failed to list connections",
			},
		})
	}

	if connections == nil {
		connections = []models.Connection{}
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    connections,
	})
}

func (h *ConnectionHandler) Get(c *fiber.Ctx) error {
	id := c.Params("id")

	conn, _, err := h.storage.GetConnection(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "NOT_FOUND",
				Message: "Connection not found",
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    conn,
	})
}

func (h *ConnectionHandler) Create(c *fiber.Ctx) error {
	var input models.ConnectionInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Invalid request body",
			},
		})
	}

	if input.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Connection name is required",
			},
		})
	}

	// Build URI if not provided
	uri := input.URI
	if uri == "" {
		uri = buildConnectionURI(&input)
	}

	// Parse URI to extract host info
	host, port := parseURI(uri)

	now := time.Now()
	conn := &models.Connection{
		ID:            xid.New().String(),
		Name:          input.Name,
		Host:          host,
		Port:          port,
		Database:      input.Database,
		Username:      input.Username,
		AuthSource:    input.AuthSource,
		TLS:           input.TLS,
		TLSInsecure:   input.TLSInsecure,
		ReplicaSet:    input.ReplicaSet,
		DirectConnect: input.DirectConnect,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := h.storage.CreateConnection(conn, uri); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "DATABASE_ERROR",
				Message: "Failed to create connection",
			},
		})
	}

	return c.Status(fiber.StatusCreated).JSON(models.Response{
		Success: true,
		Data:    conn,
	})
}

func (h *ConnectionHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")

	var input models.ConnectionInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "INVALID_INPUT",
				Message: "Invalid request body",
			},
		})
	}

	// Get existing connection
	existing, _, err := h.storage.GetConnection(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "NOT_FOUND",
				Message: "Connection not found",
			},
		})
	}

	// Build URI if not provided
	uri := input.URI
	if uri == "" {
		uri = buildConnectionURI(&input)
	}

	// Parse URI to extract host info
	host, port := parseURI(uri)

	existing.Name = input.Name
	existing.Host = host
	existing.Port = port
	existing.Database = input.Database
	existing.Username = input.Username
	existing.AuthSource = input.AuthSource
	existing.TLS = input.TLS
	existing.TLSInsecure = input.TLSInsecure
	existing.ReplicaSet = input.ReplicaSet
	existing.DirectConnect = input.DirectConnect
	existing.UpdatedAt = time.Now()

	if err := h.storage.UpdateConnection(existing, uri); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "DATABASE_ERROR",
				Message: "Failed to update connection",
			},
		})
	}

	// Disconnect if connected (force reconnect with new settings)
	h.mongo.Disconnect(id)

	return c.JSON(models.Response{
		Success: true,
		Data:    existing,
	})
}

func (h *ConnectionHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")

	// Disconnect first
	h.mongo.Disconnect(id)

	if err := h.storage.DeleteConnection(id); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "NOT_FOUND",
				Message: "Connection not found",
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    map[string]string{"message": "Connection deleted"},
	})
}

func (h *ConnectionHandler) Test(c *fiber.Ctx) error {
	id := c.Params("id")

	var uri string

	if id != "" && id != "test" {
		// Test existing connection
		_, existingURI, err := h.storage.GetConnection(id)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(models.Response{
				Success: false,
				Error: &models.ErrorInfo{
					Code:    "NOT_FOUND",
					Message: "Connection not found",
				},
			})
		}
		uri = existingURI
	} else {
		// Test new connection from body
		var input models.ConnectionInput
		if err := c.BodyParser(&input); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(models.Response{
				Success: false,
				Error: &models.ErrorInfo{
					Code:    "INVALID_INPUT",
					Message: "Invalid request body",
				},
			})
		}

		uri = input.URI
		if uri == "" {
			uri = buildConnectionURI(&input)
		}
	}

	if err := h.mongo.TestConnection(uri); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "CONNECTION_FAILED",
				Message: fmt.Sprintf("Connection test failed: %v", err),
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    map[string]string{"message": "Connection successful"},
	})
}

func (h *ConnectionHandler) Connect(c *fiber.Ctx) error {
	id := c.Params("id")

	_, uri, err := h.storage.GetConnection(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "NOT_FOUND",
				Message: "Connection not found",
			},
		})
	}

	if _, err := h.mongo.Connect(id, uri); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "CONNECTION_FAILED",
				Message: fmt.Sprintf("Failed to connect: %v", err),
			},
		})
	}

	h.storage.UpdateLastConnected(id)

	return c.JSON(models.Response{
		Success: true,
		Data:    map[string]string{"message": "Connected"},
	})
}

func (h *ConnectionHandler) Disconnect(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.mongo.Disconnect(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Response{
			Success: false,
			Error: &models.ErrorInfo{
				Code:    "DISCONNECT_FAILED",
				Message: fmt.Sprintf("Failed to disconnect: %v", err),
			},
		})
	}

	return c.JSON(models.Response{
		Success: true,
		Data:    map[string]string{"message": "Disconnected"},
	})
}

func buildConnectionURI(input *models.ConnectionInput) string {
	if input.URI != "" {
		return input.URI
	}

	scheme := "mongodb"
	if strings.Contains(input.Host, ".mongodb.net") {
		scheme = "mongodb+srv"
	}

	var auth string
	if input.Username != "" && input.Password != "" {
		auth = url.UserPassword(input.Username, input.Password).String() + "@"
	}

	host := input.Host
	if host == "" {
		host = "localhost"
	}

	port := input.Port
	if port == 0 {
		port = 27017
	}

	hostPort := host
	if scheme != "mongodb+srv" && port != 27017 {
		hostPort = fmt.Sprintf("%s:%d", host, port)
	}

	uri := fmt.Sprintf("%s://%s%s", scheme, auth, hostPort)

	if input.Database != "" {
		uri += "/" + input.Database
	}

	// Build query params
	params := url.Values{}
	if input.AuthSource != "" {
		params.Set("authSource", input.AuthSource)
	}
	if input.TLS {
		params.Set("tls", "true")
		if input.TLSInsecure {
			params.Set("tlsInsecure", "true")
		}
	}
	if input.ReplicaSet != "" {
		params.Set("replicaSet", input.ReplicaSet)
	}
	if input.DirectConnect {
		params.Set("directConnection", "true")
	}

	if len(params) > 0 {
		uri += "?" + params.Encode()
	}

	return uri
}

func parseURI(uri string) (string, int) {
	// Default values
	host := "localhost"
	port := 27017

	parsed, err := url.Parse(uri)
	if err != nil {
		return host, port
	}

	if parsed.Host != "" {
		hostPort := parsed.Host
		if colonIdx := strings.LastIndex(hostPort, ":"); colonIdx != -1 {
			host = hostPort[:colonIdx]
			if p, err := strconv.Atoi(hostPort[colonIdx+1:]); err == nil {
				port = p
			}
		} else {
			host = hostPort
		}
	}

	return host, port
}
