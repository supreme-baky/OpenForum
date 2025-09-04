package main

import (
	"flag"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"os"

	"1337b04rd/config"
	"1337b04rd/internal/adapters/handlers"
	storage "1337b04rd/internal/adapters/storage"
	"1337b04rd/internal/domain/service"

	database "1337b04rd/internal/adapters/database/postgres"
)

func main() {
	jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	slog.SetDefault(slog.New(jsonHandler))

	port := flag.String("port", ":8080", "HTTP network address")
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

	// Load templates
	tmpl, err := template.ParseGlob("templates/*.html")
	if err != nil {
		logger.Error("failed to parse templates", "err", err)
		os.Exit(1)
	}

	postRepo := database.NewPostRepository(db)
	commentRepo := database.NewCommentRepo(db)

	// S3/MinIO connection
	s3Storage, err := storage.NewS3Storage(&cfg.S3, logger)
	if err != nil {
		logger.Error("S3 storage connection failed", "err", err)
		os.Exit(1)
	}

	postService := service.NewPostService(postRepo, commentRepo, s3Storage)

	// Construct sub-handlers
	errorHandler := handlers.NewErrorHandler(tmpl, logger)
	postHandler := handlers.NewPostHandler(postService, tmpl, logger)
	commentHandler := handlers.NewCommentHandler(postService, tmpl, logger)

	// Aggregate handler
	handler := handlers.NewHandler(postHandler, commentHandler, errorHandler)

	// Register routes
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// Start server
	logger.Info("starting 1337b04rd", "port", *port)
	if err := http.ListenAndServe(*port, mux); err != nil {
		logger.Error("server failed", "err", err)
		os.Exit(1)
	}
}
