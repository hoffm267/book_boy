package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"book_boy/api/internal/auth"
	"book_boy/api/internal/catalog"
	"book_boy/api/internal/config"
	"book_boy/api/internal/platform/cache"
	"book_boy/api/internal/platform/db"
	"book_boy/api/internal/platform/events"
	"book_boy/api/internal/platform/httpapi"
	"book_boy/api/internal/platform/sse"
	"book_boy/api/internal/progress"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Config error: %v", err)
	}

	gin.SetMode(cfg.GinMode)

	database, err := db.Open(cfg.DSN())
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer database.Close()

	if err := db.RunMigrations(database); err != nil {
		log.Fatalf("Database migration error: %v", err)
	}

	redisCache := cache.NewRedis(cfg.RedisURL)
	defer redisCache.Close()
	log.Printf("Configured Redis cache at %s", cfg.RedisURL)

	rabbitConn, err := events.Connect(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("RabbitMQ connection error: %v", err)
	}
	defer rabbitConn.Close()
	log.Printf("Connected to RabbitMQ")

	publisher, err := events.NewPublisher(rabbitConn, events.BookEventsExchange)
	if err != nil {
		log.Fatalf("Event publisher setup error: %v", err)
	}
	defer publisher.Close()

	sseHub := sse.NewHub()

	// Auth
	authRepo := auth.NewRepository(database)
	authService := auth.NewService(authRepo, cfg.JWTSecret)
	authHandler := auth.NewHandler(authService, cfg.DemoUserEmail, cfg.DemoUserPassword)

	// Catalog (books + audiobooks + external search + async metadata consumer)
	bookRepo := catalog.NewBookRepository(database)
	audiobookRepo := catalog.NewAudiobookRepository(database)
	openLibrary := catalog.NewOpenLibrarySearcher(redisCache)
	audible := catalog.NewAudibleSearcher(redisCache)
	bookService := catalog.NewBookService(bookRepo, redisCache, publisher, openLibrary)
	audiobookService := catalog.NewAudiobookService(audiobookRepo, redisCache, publisher, audible)
	catalogHandler := catalog.NewHandler(bookService, audiobookService)

	metadataConsumer := catalog.NewMetadataConsumer(rabbitConn, bookService, audiobookService, sseHub)
	if err := metadataConsumer.Start(); err != nil {
		log.Fatalf("Metadata consumer start error: %v", err)
	}
	defer metadataConsumer.Close()

	// Progress
	progressRepo := progress.NewRepository(database)
	progressService := progress.NewService(progressRepo, bookService, audiobookService)
	progressHandler := progress.NewHandler(progressService)

	// HTTP Router
	router := gin.Default()
	router.Use(httpapi.CORS(cfg.AllowedOrigins))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	authHandler.RegisterPublicRoutes(router)

	protected := router.Group("")
	protected.Use(httpapi.AuthMiddleware(authService.GetUserIDFromToken))
	{
		authHandler.RegisterProtectedRoutes(protected)
		catalogHandler.RegisterRoutes(protected)
		progressHandler.RegisterRoutes(protected)
	}

	router.GET("/events", func(c *gin.Context) {
		token := c.Query("token")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token query parameter required"})
			return
		}
		if _, err := authService.GetUserIDFromToken(token); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}
		sseHub.ServeHTTP(c)
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("Book Boy API listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced shutdown: %v", err)
	}
}
