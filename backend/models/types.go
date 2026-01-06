package models

import "time"

// Connection represents a MongoDB connection configuration
type Connection struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	URI            string    `json:"uri,omitempty"` // Encrypted, omitted in responses
	Host           string    `json:"host"`
	Port           int       `json:"port"`
	Database       string    `json:"database,omitempty"`
	Username       string    `json:"username,omitempty"`
	AuthSource     string    `json:"authSource,omitempty"`
	TLS            bool      `json:"tls"`
	TLSInsecure    bool      `json:"tlsInsecure"`
	ReplicaSet     string    `json:"replicaSet,omitempty"`
	DirectConnect  bool      `json:"directConnect"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
	LastConnectedAt *time.Time `json:"lastConnectedAt,omitempty"`
}

// ConnectionInput for creating/updating connections
type ConnectionInput struct {
	Name          string `json:"name" validate:"required"`
	URI           string `json:"uri,omitempty"`
	Host          string `json:"host,omitempty"`
	Port          int    `json:"port,omitempty"`
	Database      string `json:"database,omitempty"`
	Username      string `json:"username,omitempty"`
	Password      string `json:"password,omitempty"`
	AuthSource    string `json:"authSource,omitempty"`
	TLS           bool   `json:"tls"`
	TLSInsecure   bool   `json:"tlsInsecure"`
	ReplicaSet    string `json:"replicaSet,omitempty"`
	DirectConnect bool   `json:"directConnect"`
}

// Database represents a MongoDB database
type Database struct {
	Name       string `json:"name"`
	SizeOnDisk int64  `json:"sizeOnDisk"`
	Empty      bool   `json:"empty"`
}

// Collection represents a MongoDB collection
type Collection struct {
	Name         string           `json:"name"`
	Type         string           `json:"type"`
	DocumentCount int64           `json:"documentCount"`
	Stats        *CollectionStats `json:"stats,omitempty"`
}

// CollectionStats contains detailed collection statistics
type CollectionStats struct {
	Size         int64   `json:"size"`
	StorageSize  int64   `json:"storageSize"`
	IndexSize    int64   `json:"indexSize"`
	TotalSize    int64   `json:"totalSize"`
	AvgObjSize   float64 `json:"avgObjSize"`
	IndexCount   int     `json:"indexCount"`
}

// Document represents a MongoDB document
type Document map[string]interface{}

// Index represents a MongoDB index
type Index struct {
	Name       string                 `json:"name"`
	Key        map[string]interface{} `json:"key"`
	Unique     bool                   `json:"unique"`
	Sparse     bool                   `json:"sparse"`
	TTL        *int32                 `json:"ttl,omitempty"`
	Background bool                   `json:"background"`
	Size       int64                  `json:"size,omitempty"`
	Accesses   *IndexAccesses         `json:"accesses,omitempty"`
}

// IndexAccesses contains index usage statistics
type IndexAccesses struct {
	Ops   int64     `json:"ops"`
	Since time.Time `json:"since"`
}

// IndexInput for creating indexes
type IndexInput struct {
	Keys       map[string]int `json:"keys" validate:"required"`
	Unique     bool           `json:"unique"`
	Sparse     bool           `json:"sparse"`
	TTL        *int32         `json:"ttl,omitempty"`
	Background bool           `json:"background"`
	Name       string         `json:"name,omitempty"`
}

// QueryInput for custom queries
type QueryInput struct {
	Filter     map[string]interface{} `json:"filter"`
	Projection map[string]interface{} `json:"projection,omitempty"`
	Sort       map[string]interface{} `json:"sort,omitempty"`
	Skip       int64                  `json:"skip"`
	Limit      int64                  `json:"limit"`
}

// AggregateInput for aggregation pipelines
type AggregateInput struct {
	Pipeline []map[string]interface{} `json:"pipeline" validate:"required"`
}

// ExplainResult contains query execution plan
type ExplainResult struct {
	QueryPlanner    map[string]interface{} `json:"queryPlanner"`
	ExecutionStats  map[string]interface{} `json:"executionStats,omitempty"`
	ServerInfo      map[string]interface{} `json:"serverInfo,omitempty"`
}

// ServerStatus contains MongoDB server status
type ServerStatus struct {
	Host        string                 `json:"host"`
	Version     string                 `json:"version"`
	Uptime      int64                  `json:"uptime"`
	Connections map[string]interface{} `json:"connections"`
	Network     map[string]interface{} `json:"network"`
	Opcounters  map[string]interface{} `json:"opcounters"`
	Mem         map[string]interface{} `json:"mem"`
}

// Operation represents a running operation
type Operation struct {
	OpID          interface{}            `json:"opid"`
	Active        bool                   `json:"active"`
	Type          string                 `json:"type"`
	Namespace     string                 `json:"ns"`
	SecsRunning   int                    `json:"secs_running"`
	Query         map[string]interface{} `json:"query,omitempty"`
	Client        string                 `json:"client"`
}

// QueryHistory represents a saved query
type QueryHistory struct {
	ID           string                 `json:"id"`
	ConnectionID string                 `json:"connectionId"`
	Database     string                 `json:"database"`
	Collection   string                 `json:"collection"`
	Query        map[string]interface{} `json:"query"`
	CreatedAt    time.Time              `json:"createdAt"`
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID           string                 `json:"id"`
	Timestamp    time.Time              `json:"timestamp"`
	User         string                 `json:"user"`
	Action       string                 `json:"action"`
	Resource     string                 `json:"resource"`
	ResourceID   string                 `json:"resourceId,omitempty"`
	Details      map[string]interface{} `json:"details,omitempty"`
	IP           string                 `json:"ip"`
}

// API Response types
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
	Meta    *MetaInfo   `json:"meta,omitempty"`
}

type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

type MetaInfo struct {
	Total      int64 `json:"total,omitempty"`
	Page       int   `json:"page,omitempty"`
	PageSize   int   `json:"pageSize,omitempty"`
	TotalPages int   `json:"totalPages,omitempty"`
}

// Auth types
type LoginInput struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int64  `json:"expiresIn"`
}

type User struct {
	Username string `json:"username"`
	Role     string `json:"role"`
}
