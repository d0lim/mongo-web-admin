package mongo

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"mongo-web-admin/models"
)

type ClientManager struct {
	clients map[string]*mongo.Client
	mu      sync.RWMutex
}

func NewClientManager() *ClientManager {
	return &ClientManager{
		clients: make(map[string]*mongo.Client),
	}
}

func (m *ClientManager) Connect(connectionID string, uri string) (*mongo.Client, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if already connected
	if client, exists := m.clients[connectionID]; exists {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Ping(ctx, nil); err == nil {
			return client, nil
		}
		// Connection is stale, disconnect and reconnect
		client.Disconnect(context.Background())
		delete(m.clients, connectionID)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	// Verify connection
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping: %w", err)
	}

	m.clients[connectionID] = client
	return client, nil
}

func (m *ClientManager) GetClient(connectionID string) (*mongo.Client, error) {
	m.mu.RLock()
	client, exists := m.clients[connectionID]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("connection not found")
	}

	return client, nil
}

func (m *ClientManager) Disconnect(connectionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	client, exists := m.clients[connectionID]
	if !exists {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Disconnect(ctx); err != nil {
		return err
	}

	delete(m.clients, connectionID)
	return nil
}

func (m *ClientManager) DisconnectAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id, client := range m.clients {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		client.Disconnect(ctx)
		cancel()
		delete(m.clients, id)
	}
}

func (m *ClientManager) TestConnection(uri string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer client.Disconnect(ctx)

	if err := client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("failed to ping: %w", err)
	}

	return nil
}

// Database operations

func (m *ClientManager) ListDatabases(ctx context.Context, connectionID string) ([]models.Database, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return nil, err
	}

	result, err := client.ListDatabases(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	databases := make([]models.Database, 0, len(result.Databases))
	for _, db := range result.Databases {
		databases = append(databases, models.Database{
			Name:       db.Name,
			SizeOnDisk: db.SizeOnDisk,
			Empty:      db.Empty,
		})
	}

	return databases, nil
}

func (m *ClientManager) GetDatabaseStats(ctx context.Context, connectionID, dbName string) (map[string]interface{}, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return nil, err
	}

	var result bson.M
	err = client.Database(dbName).RunCommand(ctx, bson.D{{Key: "dbStats", Value: 1}}).Decode(&result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// Collection operations

func (m *ClientManager) ListCollections(ctx context.Context, connectionID, dbName string) ([]models.Collection, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return nil, err
	}

	db := client.Database(dbName)
	cursor, err := db.ListCollections(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var collections []models.Collection
	for cursor.Next(ctx) {
		var info struct {
			Name string `bson:"name"`
			Type string `bson:"type"`
		}
		if err := cursor.Decode(&info); err != nil {
			continue
		}

		// Get document count
		count, _ := db.Collection(info.Name).EstimatedDocumentCount(ctx)

		collections = append(collections, models.Collection{
			Name:          info.Name,
			Type:          info.Type,
			DocumentCount: count,
		})
	}

	return collections, nil
}

func (m *ClientManager) GetCollectionStats(ctx context.Context, connectionID, dbName, collName string) (*models.CollectionStats, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return nil, err
	}

	var result bson.M
	err = client.Database(dbName).RunCommand(ctx, bson.D{{Key: "collStats", Value: collName}}).Decode(&result)
	if err != nil {
		return nil, err
	}

	stats := &models.CollectionStats{
		Size:        getInt64(result, "size"),
		StorageSize: getInt64(result, "storageSize"),
		IndexSize:   getInt64(result, "totalIndexSize"),
		TotalSize:   getInt64(result, "size") + getInt64(result, "totalIndexSize"),
		AvgObjSize:  getFloat64(result, "avgObjSize"),
		IndexCount:  getInt(result, "nindexes"),
	}

	return stats, nil
}

func (m *ClientManager) CreateCollection(ctx context.Context, connectionID, dbName, collName string) error {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return err
	}

	return client.Database(dbName).CreateCollection(ctx, collName)
}

func (m *ClientManager) DropCollection(ctx context.Context, connectionID, dbName, collName string) error {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return err
	}

	return client.Database(dbName).Collection(collName).Drop(ctx)
}

// Document operations

func (m *ClientManager) FindDocuments(ctx context.Context, connectionID, dbName, collName string, query *models.QueryInput) ([]models.Document, int64, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return nil, 0, err
	}

	coll := client.Database(dbName).Collection(collName)

	filter := bson.M{}
	if query.Filter != nil {
		filter = query.Filter
	}

	// Get total count
	total, err := coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Build find options
	opts := options.Find()
	if query.Projection != nil {
		opts.SetProjection(query.Projection)
	}
	if query.Sort != nil {
		opts.SetSort(query.Sort)
	}
	if query.Skip > 0 {
		opts.SetSkip(query.Skip)
	}
	limit := query.Limit
	if limit <= 0 {
		limit = 20
	}
	opts.SetLimit(limit)

	cursor, err := coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var documents []models.Document
	for cursor.Next(ctx) {
		var doc models.Document
		if err := cursor.Decode(&doc); err != nil {
			continue
		}
		documents = append(documents, doc)
	}

	if documents == nil {
		documents = []models.Document{}
	}

	return documents, total, nil
}

func (m *ClientManager) FindOneDocument(ctx context.Context, connectionID, dbName, collName string, id interface{}) (models.Document, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return nil, err
	}

	var doc models.Document
	err = client.Database(dbName).Collection(collName).FindOne(ctx, bson.M{"_id": id}).Decode(&doc)
	if err != nil {
		return nil, err
	}

	return doc, nil
}

func (m *ClientManager) InsertDocument(ctx context.Context, connectionID, dbName, collName string, doc models.Document) (interface{}, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return nil, err
	}

	result, err := client.Database(dbName).Collection(collName).InsertOne(ctx, doc)
	if err != nil {
		return nil, err
	}

	return result.InsertedID, nil
}

func (m *ClientManager) UpdateDocument(ctx context.Context, connectionID, dbName, collName string, id interface{}, doc models.Document) error {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return err
	}

	// Remove _id from update document
	delete(doc, "_id")

	result, err := client.Database(dbName).Collection(collName).ReplaceOne(ctx, bson.M{"_id": id}, doc)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("document not found")
	}

	return nil
}

func (m *ClientManager) DeleteDocument(ctx context.Context, connectionID, dbName, collName string, id interface{}) error {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return err
	}

	result, err := client.Database(dbName).Collection(collName).DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return fmt.Errorf("document not found")
	}

	return nil
}

func (m *ClientManager) BulkDeleteDocuments(ctx context.Context, connectionID, dbName, collName string, ids []interface{}) (int64, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return 0, err
	}

	result, err := client.Database(dbName).Collection(collName).DeleteMany(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		return 0, err
	}

	return result.DeletedCount, nil
}

// Aggregation

func (m *ClientManager) Aggregate(ctx context.Context, connectionID, dbName, collName string, pipeline []map[string]interface{}) ([]models.Document, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return nil, err
	}

	// Convert to bson.A
	bsonPipeline := make([]bson.M, len(pipeline))
	for i, stage := range pipeline {
		bsonPipeline[i] = stage
	}

	cursor, err := client.Database(dbName).Collection(collName).Aggregate(ctx, bsonPipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []models.Document
	for cursor.Next(ctx) {
		var doc models.Document
		if err := cursor.Decode(&doc); err != nil {
			continue
		}
		results = append(results, doc)
	}

	if results == nil {
		results = []models.Document{}
	}

	return results, nil
}

// Index operations

func (m *ClientManager) ListIndexes(ctx context.Context, connectionID, dbName, collName string) ([]models.Index, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return nil, err
	}

	cursor, err := client.Database(dbName).Collection(collName).Indexes().List(ctx)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var indexes []models.Index
	for cursor.Next(ctx) {
		var idx struct {
			Name       string                 `bson:"name"`
			Key        map[string]interface{} `bson:"key"`
			Unique     bool                   `bson:"unique"`
			Sparse     bool                   `bson:"sparse"`
			Background bool                   `bson:"background"`
			ExpireAfterSeconds *int32         `bson:"expireAfterSeconds"`
		}
		if err := cursor.Decode(&idx); err != nil {
			continue
		}

		indexes = append(indexes, models.Index{
			Name:       idx.Name,
			Key:        idx.Key,
			Unique:     idx.Unique,
			Sparse:     idx.Sparse,
			Background: idx.Background,
			TTL:        idx.ExpireAfterSeconds,
		})
	}

	return indexes, nil
}

func (m *ClientManager) CreateIndex(ctx context.Context, connectionID, dbName, collName string, input *models.IndexInput) (string, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return "", err
	}

	keys := bson.D{}
	for k, v := range input.Keys {
		keys = append(keys, bson.E{Key: k, Value: v})
	}

	opts := options.Index()
	if input.Unique {
		opts.SetUnique(true)
	}
	if input.Sparse {
		opts.SetSparse(true)
	}
	if input.Background {
		opts.SetBackground(true)
	}
	if input.TTL != nil {
		opts.SetExpireAfterSeconds(*input.TTL)
	}
	if input.Name != "" {
		opts.SetName(input.Name)
	}

	indexModel := mongo.IndexModel{
		Keys:    keys,
		Options: opts,
	}

	name, err := client.Database(dbName).Collection(collName).Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		return "", err
	}

	return name, nil
}

func (m *ClientManager) DropIndex(ctx context.Context, connectionID, dbName, collName, indexName string) error {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return err
	}

	_, err = client.Database(dbName).Collection(collName).Indexes().DropOne(ctx, indexName)
	return err
}

func (m *ClientManager) GetIndexStats(ctx context.Context, connectionID, dbName, collName string) ([]map[string]interface{}, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return nil, err
	}

	pipeline := mongo.Pipeline{
		{{Key: "$indexStats", Value: bson.M{}}},
	}

	cursor, err := client.Database(dbName).Collection(collName).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var stats []map[string]interface{}
	if err := cursor.All(ctx, &stats); err != nil {
		return nil, err
	}

	return stats, nil
}

// Explain

func (m *ClientManager) Explain(ctx context.Context, connectionID, dbName, collName string, query *models.QueryInput) (*models.ExplainResult, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return nil, err
	}

	filter := bson.M{}
	if query.Filter != nil {
		filter = query.Filter
	}

	explainCmd := bson.D{
		{Key: "explain", Value: bson.D{
			{Key: "find", Value: collName},
			{Key: "filter", Value: filter},
		}},
		{Key: "verbosity", Value: "executionStats"},
	}

	var result bson.M
	err = client.Database(dbName).RunCommand(ctx, explainCmd).Decode(&result)
	if err != nil {
		return nil, err
	}

	return &models.ExplainResult{
		QueryPlanner:   getMap(result, "queryPlanner"),
		ExecutionStats: getMap(result, "executionStats"),
		ServerInfo:     getMap(result, "serverInfo"),
	}, nil
}

// Server operations

func (m *ClientManager) GetServerStatus(ctx context.Context, connectionID string) (*models.ServerStatus, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return nil, err
	}

	var result bson.M
	err = client.Database("admin").RunCommand(ctx, bson.D{{Key: "serverStatus", Value: 1}}).Decode(&result)
	if err != nil {
		return nil, err
	}

	return &models.ServerStatus{
		Host:        getString(result, "host"),
		Version:     getString(result, "version"),
		Uptime:      getInt64(result, "uptime"),
		Connections: getMap(result, "connections"),
		Network:     getMap(result, "network"),
		Opcounters:  getMap(result, "opcounters"),
		Mem:         getMap(result, "mem"),
	}, nil
}

func (m *ClientManager) GetCurrentOperations(ctx context.Context, connectionID string) ([]models.Operation, error) {
	client, err := m.GetClient(connectionID)
	if err != nil {
		return nil, err
	}

	var result bson.M
	err = client.Database("admin").RunCommand(ctx, bson.D{{Key: "currentOp", Value: 1}}).Decode(&result)
	if err != nil {
		return nil, err
	}

	inprog, ok := result["inprog"].(bson.A)
	if !ok {
		return []models.Operation{}, nil
	}

	var operations []models.Operation
	for _, op := range inprog {
		opMap, ok := op.(bson.M)
		if !ok {
			continue
		}

		operations = append(operations, models.Operation{
			OpID:        opMap["opid"],
			Active:      getBool(opMap, "active"),
			Type:        getString(opMap, "op"),
			Namespace:   getString(opMap, "ns"),
			SecsRunning: getInt(opMap, "secs_running"),
			Query:       getMap(opMap, "command"),
			Client:      getString(opMap, "client"),
		})
	}

	return operations, nil
}

// Helper functions

func getString(m bson.M, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getInt(m bson.M, key string) int {
	if v, ok := m[key].(int32); ok {
		return int(v)
	}
	if v, ok := m[key].(int64); ok {
		return int(v)
	}
	if v, ok := m[key].(int); ok {
		return v
	}
	return 0
}

func getInt64(m bson.M, key string) int64 {
	if v, ok := m[key].(int64); ok {
		return v
	}
	if v, ok := m[key].(int32); ok {
		return int64(v)
	}
	if v, ok := m[key].(int); ok {
		return int64(v)
	}
	return 0
}

func getFloat64(m bson.M, key string) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	return 0
}

func getBool(m bson.M, key string) bool {
	if v, ok := m[key].(bool); ok {
		return v
	}
	return false
}

func getMap(m bson.M, key string) map[string]interface{} {
	if v, ok := m[key].(bson.M); ok {
		return v
	}
	return nil
}
