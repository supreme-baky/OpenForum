package main

import (
	"1337b04rd/config"
	database "1337b04rd/internal/adapters/database/postgres"
	"flag"
	"fmt"
	"log/slog"
	"os"
)

func main() {
	jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	slog.SetDefault(slog.New(jsonHandler))

	port := flag.String("port", ":4000", "HTTP network address")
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

	// Use your wrapper
	db, err := database.NewPostgresConnection(&cfg.Database, logger)
	if err != nil {
		logger.Error("database connection failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	logger.Info("starting 1337b04rd", "port", *port)

	// postRepo := repository.NewPostRepo(db)
	// commentRepo := repository.NewCommentRepo(db)
	// sessionRepo := repository.NewSessionRepo(db)

	// postSvc := service.NewPostService(postRepo, commentRepo)
	// sessionSvc := service.NewSessionService(sessionRepo)

	// postHandler := handlers.NewPostHandler(postSvc	)

	// mux := http.NewServeMux()

	// postRepo := repository.NewPostRepo(db)
	// commentRepo := repository.NewCommentRepo(db)

	// postSvc := service.NewPostService(postRepo, commentRepo)
	// postHandler := handlers.NewPostHandler(postSvc)

	// mux := http.NewServeMux()

	// ==== Posts ====
	// Show all posts (catalog.html)
	// mux.HandleFunc("/posts", postHandler.Posts)

	// // Show one post by ID (post.html, includes comments)
	// mux.HandleFunc("/posts/", postHandler.PostByID)

	// // Create a new post (GET form + POST)
	// mux.HandleFunc("/posts/create", postHandler.CreatePost)

	// // Show archive of posts
	// mux.HandleFunc("/posts/archive", postHandler.Archive)

	// // Show single archived post
	// mux.HandleFunc("/posts/archive/", postHandler.ArchiveByID)

	// // ==== Comments (nested under posts) ====
	// // Create new comment under specific post
	// // Example: POST /posts/123/comments
	// mux.HandleFunc("/posts/", postHandler.CreateComment)

	// // ==== Error page ====
	// mux.HandleFunc("/error", errorHandler.ErrorPage)

	// slog.Info("Listening", "address", *port)
	// err = http.ListenAndServe(*port, mux)
	// if err != nil {
	// 	os.Exit(1)
	// }
}
