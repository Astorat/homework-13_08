package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"blog-api/internal/handler"
	"blog-api/internal/middleware"
	"blog-api/internal/repository"
	"blog-api/internal/service"
	"blog-api/pkg/auth"
	"blog-api/pkg/database"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	cfg := loadConfig()

	if cfg.JWTSecret == defaultJWTSecret {
		log.Printf("WARNING: using default JWT secret — this is insecure, set JWT_SECRET in .env for production")
	}

	db, err := database.NewPostgresDB(database.Config{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
		SSLMode:  cfg.DBSSLMode,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	jwtManager := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiryHours)

	userRepo := repository.NewUserRepo(db)
	postRepo := repository.NewPostRepo(db)
	commentRepo := repository.NewCommentRepo(db)

	userService := service.NewUserService(userRepo, jwtManager)
	postService := service.NewPostService(postRepo, userRepo)
	commentService := service.NewCommentService(commentRepo, postRepo, userRepo)

	authHandler := handler.NewAuthHandler(userService)
	postHandler := handler.NewPostHandler(postService)
	commentHandler := handler.NewCommentHandler(commentService)

	authMW := middleware.NewAuthMiddleware(jwtManager)
	logger := log.New(os.Stdout, "[BLOG-API] ", log.LstdFlags)
	loggingMW := middleware.NewLoggingMiddleware(logger)

	router := chi.NewRouter()

	router.Use(loggingMW.Logger)
	router.Use(loggingMW.Recovery)
	router.Use(loggingMW.CORS)

	router.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"service": "blog-api",
		})
	})

	router.Post("/api/register", authHandler.Register)
	router.Post("/api/login", authHandler.Login)

	router.Get("/api/posts", postHandler.GetAll)
	router.Get("/api/posts/{id}", postHandler.GetByID)
	router.Get("/api/posts/{id}/comments", commentHandler.GetByPost)

	router.Group(func(r chi.Router) {
		r.Use(authMW.RequireAuth)

		r.Post("/api/posts", postHandler.Create)
		r.Put("/api/posts/{id}", postHandler.Update)
		r.Delete("/api/posts/{id}", postHandler.Delete)
		r.Post("/api/posts/{id}/comments", commentHandler.Create)
	})

	addr := fmt.Sprintf("%s:%d", cfg.ServerHost, cfg.ServerPort)
	log.Printf("Starting server on %s", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

const defaultJWTSecret = "your-secret-key-change-in-production"

type Config struct {
	ServerHost string
	ServerPort int

	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret      string
	JWTExpiryHours int
}

func loadConfig() *Config {
	return &Config{
		ServerHost:     getEnv("SERVER_HOST", "localhost"),
		ServerPort:     getEnvAsInt("SERVER_PORT", 8080),
		DBHost:         getEnv("DB_HOST", "localhost"),
		DBPort:         getEnvAsInt("DB_PORT", 5432),
		DBUser:         getEnv("DB_USER", "bloguser"),
		DBPassword:     getEnv("DB_PASSWORD", "blogpassword"),
		DBName:         getEnv("DB_NAME", "blogdb"),
		DBSSLMode:      getEnv("DB_SSLMODE", "disable"),
		JWTSecret:      getEnv("JWT_SECRET", defaultJWTSecret),
		JWTExpiryHours: getEnvAsInt("JWT_EXPIRY_HOURS", 24),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}
