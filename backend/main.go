package main

import (
	"embed"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"mongo-web-admin/config"
	"mongo-web-admin/handlers"
	"mongo-web-admin/middleware"
	"mongo-web-admin/mongo"
	"mongo-web-admin/storage"
)

//go:embed static/*
var staticFiles embed.FS

func main() {
	// Setup logging
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339})

	// Load .env file if exists
	godotenv.Load()

	// Load configuration
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatal().Err(err).Msg("Invalid configuration")
	}

	// Initialize storage
	store, err := storage.New(cfg.DataDir, cfg.EncryptionKey)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize storage")
	}
	defer store.Close()

	// Initialize MongoDB client manager
	mongoMgr := mongo.NewClientManager()
	defer mongoMgr.DisconnectAll()

	// Initialize Fiber
	app := fiber.New(fiber.Config{
		AppName:               "MongoDB Web Admin",
		DisableStartupMessage: false,
		ErrorHandler:          errorHandler,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(middleware.Logger())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
	}))

	// Auth middleware
	authMiddleware := middleware.NewAuthMiddleware(cfg)

	// Rate limiting for auth endpoints
	authLimiter := limiter.New(limiter.Config{
		Max:        5,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "RATE_LIMITED",
					"message": "Too many requests, please try again later",
				},
			})
		},
	})

	// API rate limiting
	apiLimiter := limiter.New(limiter.Config{
		Max:        100,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
	})

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(cfg, authMiddleware)
	connHandler := handlers.NewConnectionHandler(store, mongoMgr)
	dbHandler := handlers.NewDatabaseHandler(store, mongoMgr)
	collHandler := handlers.NewCollectionHandler(store, mongoMgr)
	docHandler := handlers.NewDocumentHandler(store, mongoMgr)
	indexHandler := handlers.NewIndexHandler(store, mongoMgr)
	monitorHandler := handlers.NewMonitoringHandler(store, mongoMgr)

	// API routes
	api := app.Group("/api/v1", apiLimiter)

	// Auth routes (no auth required)
	auth := api.Group("/auth")
	auth.Post("/login", authLimiter, authHandler.Login)
	auth.Post("/logout", authHandler.Logout)
	auth.Post("/refresh", authHandler.Refresh)
	auth.Get("/me", authMiddleware.Protected(), authHandler.Me)

	// Protected routes
	protected := api.Group("", authMiddleware.Protected(), authMiddleware.ReadOnlyCheck())

	// Connections
	connections := protected.Group("/connections")
	connections.Get("/", connHandler.List)
	connections.Post("/", connHandler.Create)
	connections.Get("/:id", connHandler.Get)
	connections.Put("/:id", connHandler.Update)
	connections.Delete("/:id", connHandler.Delete)
	connections.Post("/test", connHandler.Test) // Test new connection
	connections.Post("/:id/test", connHandler.Test)
	connections.Post("/:id/connect", connHandler.Connect)
	connections.Post("/:id/disconnect", connHandler.Disconnect)

	// Databases
	connections.Get("/:connId/databases", dbHandler.ListDatabases)
	protected.Get("/databases/:db/stats", dbHandler.GetStats)

	// Server status and monitoring
	connections.Get("/:connId/server-status", monitorHandler.GetServerStatus)
	connections.Get("/:connId/operations", monitorHandler.GetCurrentOperations)

	// Collections
	databases := protected.Group("/databases/:db")
	databases.Get("/collections", collHandler.List)
	databases.Post("/collections", collHandler.Create)
	databases.Get("/collections/:coll/stats", collHandler.GetStats)
	databases.Delete("/collections/:coll", collHandler.Drop)

	// Documents
	collections := databases.Group("/collections/:coll")
	collections.Get("/documents", docHandler.List)
	collections.Post("/documents", docHandler.Create)
	collections.Get("/documents/:id", docHandler.Get)
	collections.Put("/documents/:id", docHandler.Update)
	collections.Delete("/documents/:id", docHandler.Delete)
	collections.Post("/documents/bulk-delete", docHandler.BulkDelete)
	collections.Post("/query", docHandler.Query)
	collections.Post("/aggregate", docHandler.Aggregate)
	collections.Get("/export", docHandler.Export)
	collections.Get("/query-history", docHandler.GetQueryHistory)

	// Indexes
	collections.Get("/indexes", indexHandler.List)
	collections.Post("/indexes", indexHandler.Create)
	collections.Delete("/indexes/:name", indexHandler.Drop)
	collections.Get("/indexes/stats", indexHandler.GetStats)
	collections.Post("/explain", indexHandler.Explain)

	// Audit logs
	protected.Get("/audit-logs", monitorHandler.GetAuditLogs)

	// Serve static files (React frontend)
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Warn().Msg("Static files not embedded, serving API only")
	} else {
		app.Use("/", filesystem.New(filesystem.Config{
			Root:         http.FS(staticFS),
			Index:        "index.html",
			NotFoundFile: "index.html", // SPA fallback
		}))
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Info().Msg("Shutting down server...")
		app.Shutdown()
	}()

	// Start server
	log.Info().Str("port", cfg.Port).Bool("readOnly", cfg.ReadOnly).Msg("Starting server")
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}

func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":    "SERVER_ERROR",
			"message": message,
		},
	})
}
