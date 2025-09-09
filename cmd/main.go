package main

import (
	"context"
	"flag"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"1337b04rd/config"
	"1337b04rd/internal/adapters/api"
	"1337b04rd/internal/adapters/handlers"
	"1337b04rd/internal/adapters/storage"
	"1337b04rd/internal/domain/service"

	database "1337b04rd/internal/adapters/database/postgres"
)

func main() {
	jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	slog.SetDefault(slog.New(jsonHandler))

	port := flag.String("port", ":8080", "HTTP port number")
	help := flag.Bool("help", false, "Print usage information")
	flag.Parse()

	if *help {
		fmt.Println(`hacker board

Usage:
  1337b04rd [--port <N>]  
  1337b04rd --help

Options:
  --help       Show this screen.
  --port N     Port number.`)
		return
	}

	if (*port)[0] != ':' {
		*port = ":" + *port
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	logger := slog.Default()

	// Database connection
	db, err := database.NewPostgresConnection(&cfg.Database, logger)
	if err != nil {
		logger.Error("database connection failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	postRepo := database.NewPostRepo(db)
	commentRepo := database.NewCommentRepo(db)
	sessionRepo := database.NewSessionRepo(db.DB)

	// S3/MinIO connection
	s3Storage, err := storage.NewS3Storage(&cfg.S3, logger)
	if err != nil {
		logger.Error("S3 storage connection failed", "err", err)
		os.Exit(1)
	}

	// Rick and Morty API client
	avatarProvider := api.NewRickMortyClient(logger)

	postService := service.NewPostService(postRepo, commentRepo, s3Storage)

	// Load templates
	tmpl, err := template.ParseGlob("web/templates/*.html")
	if err != nil {
		logger.Error("failed to parse templates", "err", err)
		os.Exit(1)
	}
	// Construct sub-handlers
	errorHandler := handlers.NewErrorHandler(tmpl, logger)
	postHandler := handlers.NewPostHandler(postService, tmpl, logger, errorHandler)
	commentHandler := handlers.NewCommentHandler(postService, tmpl, logger, errorHandler)

	// Aggregate handler
	handler := handlers.NewHandler(postHandler, commentHandler, errorHandler)

	// Initialize session middleware
	sessionMiddleware := handlers.NewSessionMiddleware(
		sessionRepo,
		avatarProvider,
		&cfg.Session,
		logger,
	)

	// Register routes
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// Apply middleware chain
	var httpHandler http.Handler = mux
	httpHandler = sessionMiddleware.Middleware(httpHandler)
	httpHandler = handlers.LoggingMiddleware(logger)(httpHandler)
	httpHandler = handlers.RecoveryMiddleware(logger)(httpHandler)

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start cleanup goroutine
	go func() {
		ticker := time.NewTicker(cfg.Cleanup.Interval)
		defer ticker.Stop()

		logger.Info("cleanup goroutine started",
			"interval", cfg.Cleanup.Interval.String(),
			"no_comments_lifetime", cfg.Cleanup.PostNoCommentsLifetime.String(),
			"with_comments_lifetime", cfg.Cleanup.PostWithCommentsLifetime.String())

		for {
			select {
			case <-ctx.Done():
				logger.Info("cleanup goroutine stopping")
				return
			case <-ticker.C:
				logger.Debug("running cleanup task")

				// Use the service method directly - it handles all the logic
				if err := postService.CleanupExpiredPosts(
					ctx,
					cfg.Cleanup.PostNoCommentsLifetime,
					cfg.Cleanup.PostWithCommentsLifetime,
				); err != nil {
					logger.Error("cleanup failed", "err", err)
				}
			}
		}
	}()

	// Setup graceful shutdown
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)

	// Start server in goroutine
	server := &http.Server{
		Addr:    *port,
		Handler: httpHandler,
	}

	go func() {
		logger.Info("starting 1337b04rd", "port", *port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	// Wait for shutdown signal
	<-signalChan
	logger.Info("received shutdown signal")

	// Cancel context to stop cleanup goroutine
	cancel()

	// Shutdown server gracefully
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown failed", "err", err)
	} else {
		logger.Info("server shutdown complete")
	}
}
