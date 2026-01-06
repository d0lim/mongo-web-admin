package storage

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"mongo-web-admin/models"
)

type Storage struct {
	db            *sql.DB
	encryptionKey []byte
}

func New(dataDir string, encryptionKey string) (*Storage, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	dbPath := filepath.Join(dataDir, "mongo-admin.db")
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	s := &Storage{
		db:            db,
		encryptionKey: []byte(encryptionKey),
	}

	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return s, nil
}

func (s *Storage) migrate() error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS connections (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			encrypted_uri TEXT NOT NULL,
			host TEXT,
			port INTEGER,
			database_name TEXT,
			username TEXT,
			auth_source TEXT,
			tls INTEGER DEFAULT 0,
			tls_insecure INTEGER DEFAULT 0,
			replica_set TEXT,
			direct_connect INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			last_connected_at DATETIME
		)`,
		`CREATE TABLE IF NOT EXISTS query_history (
			id TEXT PRIMARY KEY,
			connection_id TEXT NOT NULL,
			database_name TEXT NOT NULL,
			collection_name TEXT NOT NULL,
			query_json TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (connection_id) REFERENCES connections(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id TEXT PRIMARY KEY,
			timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
			user TEXT NOT NULL,
			action TEXT NOT NULL,
			resource TEXT NOT NULL,
			resource_id TEXT,
			details_json TEXT,
			ip TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_query_history_connection ON query_history(connection_id)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_timestamp ON audit_logs(timestamp)`,
	}

	for _, migration := range migrations {
		if _, err := s.db.Exec(migration); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	return nil
}

func (s *Storage) Close() error {
	return s.db.Close()
}

// Connection CRUD operations

func (s *Storage) CreateConnection(conn *models.Connection, uri string) error {
	encryptedURI, err := s.encrypt(uri)
	if err != nil {
		return fmt.Errorf("failed to encrypt URI: %w", err)
	}

	_, err = s.db.Exec(`
		INSERT INTO connections (id, name, encrypted_uri, host, port, database_name, username, auth_source, tls, tls_insecure, replica_set, direct_connect, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		conn.ID, conn.Name, encryptedURI, conn.Host, conn.Port, conn.Database,
		conn.Username, conn.AuthSource, boolToInt(conn.TLS), boolToInt(conn.TLSInsecure),
		conn.ReplicaSet, boolToInt(conn.DirectConnect), conn.CreatedAt, conn.UpdatedAt,
	)
	return err
}

func (s *Storage) GetConnection(id string) (*models.Connection, string, error) {
	var conn models.Connection
	var encryptedURI string
	var tls, tlsInsecure, directConnect int
	var lastConnectedAt sql.NullTime

	err := s.db.QueryRow(`
		SELECT id, name, encrypted_uri, host, port, database_name, username, auth_source, tls, tls_insecure, replica_set, direct_connect, created_at, updated_at, last_connected_at
		FROM connections WHERE id = ?
	`, id).Scan(
		&conn.ID, &conn.Name, &encryptedURI, &conn.Host, &conn.Port, &conn.Database,
		&conn.Username, &conn.AuthSource, &tls, &tlsInsecure, &conn.ReplicaSet,
		&directConnect, &conn.CreatedAt, &conn.UpdatedAt, &lastConnectedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", fmt.Errorf("connection not found")
		}
		return nil, "", err
	}

	conn.TLS = tls == 1
	conn.TLSInsecure = tlsInsecure == 1
	conn.DirectConnect = directConnect == 1
	if lastConnectedAt.Valid {
		conn.LastConnectedAt = &lastConnectedAt.Time
	}

	uri, err := s.decrypt(encryptedURI)
	if err != nil {
		return nil, "", fmt.Errorf("failed to decrypt URI: %w", err)
	}

	return &conn, uri, nil
}

func (s *Storage) ListConnections() ([]models.Connection, error) {
	rows, err := s.db.Query(`
		SELECT id, name, host, port, database_name, username, auth_source, tls, tls_insecure, replica_set, direct_connect, created_at, updated_at, last_connected_at
		FROM connections ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var connections []models.Connection
	for rows.Next() {
		var conn models.Connection
		var tls, tlsInsecure, directConnect int
		var lastConnectedAt sql.NullTime

		if err := rows.Scan(
			&conn.ID, &conn.Name, &conn.Host, &conn.Port, &conn.Database,
			&conn.Username, &conn.AuthSource, &tls, &tlsInsecure, &conn.ReplicaSet,
			&directConnect, &conn.CreatedAt, &conn.UpdatedAt, &lastConnectedAt,
		); err != nil {
			return nil, err
		}

		conn.TLS = tls == 1
		conn.TLSInsecure = tlsInsecure == 1
		conn.DirectConnect = directConnect == 1
		if lastConnectedAt.Valid {
			conn.LastConnectedAt = &lastConnectedAt.Time
		}

		connections = append(connections, conn)
	}

	return connections, rows.Err()
}

func (s *Storage) UpdateConnection(conn *models.Connection, uri string) error {
	encryptedURI, err := s.encrypt(uri)
	if err != nil {
		return fmt.Errorf("failed to encrypt URI: %w", err)
	}

	result, err := s.db.Exec(`
		UPDATE connections SET name = ?, encrypted_uri = ?, host = ?, port = ?, database_name = ?, username = ?, auth_source = ?, tls = ?, tls_insecure = ?, replica_set = ?, direct_connect = ?, updated_at = ?
		WHERE id = ?
	`,
		conn.Name, encryptedURI, conn.Host, conn.Port, conn.Database,
		conn.Username, conn.AuthSource, boolToInt(conn.TLS), boolToInt(conn.TLSInsecure),
		conn.ReplicaSet, boolToInt(conn.DirectConnect), conn.UpdatedAt, conn.ID,
	)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("connection not found")
	}

	return nil
}

func (s *Storage) DeleteConnection(id string) error {
	result, err := s.db.Exec("DELETE FROM connections WHERE id = ?", id)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("connection not found")
	}

	return nil
}

func (s *Storage) UpdateLastConnected(id string) error {
	_, err := s.db.Exec("UPDATE connections SET last_connected_at = ? WHERE id = ?", time.Now(), id)
	return err
}

// Query History operations

func (s *Storage) AddQueryHistory(history *models.QueryHistory) error {
	queryJSON, err := json.Marshal(history.Query)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(`
		INSERT INTO query_history (id, connection_id, database_name, collection_name, query_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, history.ID, history.ConnectionID, history.Database, history.Collection, string(queryJSON), history.CreatedAt)

	return err
}

func (s *Storage) GetQueryHistory(connectionID string, limit int) ([]models.QueryHistory, error) {
	rows, err := s.db.Query(`
		SELECT id, connection_id, database_name, collection_name, query_json, created_at
		FROM query_history
		WHERE connection_id = ?
		ORDER BY created_at DESC
		LIMIT ?
	`, connectionID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var histories []models.QueryHistory
	for rows.Next() {
		var h models.QueryHistory
		var queryJSON string

		if err := rows.Scan(&h.ID, &h.ConnectionID, &h.Database, &h.Collection, &queryJSON, &h.CreatedAt); err != nil {
			return nil, err
		}

		if err := json.Unmarshal([]byte(queryJSON), &h.Query); err != nil {
			return nil, err
		}

		histories = append(histories, h)
	}

	return histories, rows.Err()
}

// Audit Log operations

func (s *Storage) AddAuditLog(log *models.AuditLog) error {
	detailsJSON, err := json.Marshal(log.Details)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(`
		INSERT INTO audit_logs (id, timestamp, user, action, resource, resource_id, details_json, ip)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, log.ID, log.Timestamp, log.User, log.Action, log.Resource, log.ResourceID, string(detailsJSON), log.IP)

	return err
}

func (s *Storage) GetAuditLogs(limit int, offset int) ([]models.AuditLog, int64, error) {
	var total int64
	err := s.db.QueryRow("SELECT COUNT(*) FROM audit_logs").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Query(`
		SELECT id, timestamp, user, action, resource, resource_id, details_json, ip
		FROM audit_logs
		ORDER BY timestamp DESC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []models.AuditLog
	for rows.Next() {
		var log models.AuditLog
		var detailsJSON sql.NullString
		var resourceID sql.NullString

		if err := rows.Scan(&log.ID, &log.Timestamp, &log.User, &log.Action, &log.Resource, &resourceID, &detailsJSON, &log.IP); err != nil {
			return nil, 0, err
		}

		if resourceID.Valid {
			log.ResourceID = resourceID.String
		}

		if detailsJSON.Valid && detailsJSON.String != "" {
			if err := json.Unmarshal([]byte(detailsJSON.String), &log.Details); err != nil {
				return nil, 0, err
			}
		}

		logs = append(logs, log)
	}

	return logs, total, rows.Err()
}

// Encryption helpers

func (s *Storage) encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (s *Storage) decrypt(ciphertext string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
