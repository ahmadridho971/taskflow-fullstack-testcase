package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tasktodo-backend/config"
	"tasktodo-backend/internal/dao"
	"tasktodo-backend/internal/database"
	"tasktodo-backend/internal/handler"
	"tasktodo-backend/internal/middleware"
	"tasktodo-backend/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Connect PostgreSQL
	pgPool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("failed to connect to PostgreSQL: %v", err)
	}
	defer pgPool.Close()

	if err := pgPool.Ping(ctx); err != nil {
		log.Fatalf("failed to ping PostgreSQL: %v", err)
	}
	if err := database.EnsureSchema(ctx, pgPool); err != nil {
		log.Fatalf("failed to ensure PostgreSQL schema: %v", err)
	}

	// Connect MongoDB
	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		log.Fatalf("failed to connect to MongoDB: %v", err)
	}
	defer func() {
		_ = mongoClient.Disconnect(context.Background())
	}()

	if err := mongoClient.Ping(ctx, nil); err != nil {
		log.Fatalf("failed to ping MongoDB: %v", err)
	}
	mongoDB := mongoClient.Database(cfg.MongoDB)

	// Initialize DAOs
	userDAO := dao.NewPostgresUserDAO(pgPool)
	positionDAO := dao.NewPostgresPositionDAO(pgPool)
	userPositionDAO := dao.NewPostgresUserPositionDAO(pgPool)
	taskDAO := dao.NewPostgresTaskDAO(pgPool)
	auditLogDAO := dao.NewMongoAuditLogDAO(mongoDB)

	// Seed demo data if empty
	database.SeedInitialData(ctx, userDAO, positionDAO, userPositionDAO, taskDAO)

	// Initialize Services
	auditRecorder := service.NewAuditRecorder(auditLogDAO)
	authService := service.NewAuthService(userDAO, auditRecorder, cfg.JWTSecret, cfg.JWTExpiresHours)
	userService := service.NewUserService(userDAO, auditRecorder)
	positionService := service.NewPositionService(positionDAO, auditRecorder)
	userPositionService := service.NewUserPositionService(userPositionDAO, auditRecorder)
	taskService := service.NewTaskService(taskDAO, auditRecorder)
	dashboardService := service.NewDashboardService(userDAO, positionDAO, taskDAO, auditLogDAO)

	// Initialize Handlers
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	positionHandler := handler.NewPositionHandler(positionService)
	upHandler := handler.NewUserPositionHandler(userPositionService)
	taskHandler := handler.NewTaskHandler(taskService)
	auditHandler := handler.NewAuditHandler(auditLogDAO)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)

	// Setup GoFiber
	app := fiber.New(fiber.Config{
		AppName: "Task-Todo Fullstack API (GoFiber + PostgreSQL + MongoDB)",
	})
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := app.Group("/api")

	// Public Auth routes
	auth := api.Group("/auth")
	auth.Post("/login", authHandler.Login)

	// Protected routes
	protected := api.Group("", middleware.JWTProtected(cfg.JWTSecret))
	protected.Post("/auth/logout", authHandler.Logout)
	protected.Get("/auth/me", authHandler.Me)

	protected.Get("/dashboard", dashboardHandler.Summary)

	protected.Get("/users", userHandler.List)
	protected.Get("/users/:uuid", userHandler.GetByID)
	protected.Post("/users", userHandler.Create)
	protected.Put("/users/:uuid", userHandler.Update)
	protected.Delete("/users/:uuid", userHandler.Delete)

	protected.Get("/positions", positionHandler.List)
	protected.Get("/positions/:uuid", positionHandler.GetByID)
	protected.Post("/positions", positionHandler.Create)
	protected.Put("/positions/:uuid", positionHandler.Update)
	protected.Delete("/positions/:uuid", positionHandler.Delete)

	protected.Get("/user-positions", upHandler.List)
	protected.Get("/user-positions/:uuid", upHandler.GetByID)
	protected.Post("/user-positions", upHandler.Create)
	protected.Put("/user-positions/:uuid", upHandler.Update)
	protected.Delete("/user-positions/:uuid", upHandler.Delete)

	protected.Get("/tasks", taskHandler.List)
	protected.Get("/tasks/:uuid", taskHandler.GetByID)
	protected.Post("/tasks", taskHandler.Create)
	protected.Put("/tasks/:uuid", taskHandler.Update)
	protected.Delete("/tasks/:uuid", taskHandler.Delete)

	protected.Get("/audit-logs", auditHandler.List)

	// Graceful shutdown
	go func() {
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Printf("server stopped: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")
	_ = app.Shutdown()
}
