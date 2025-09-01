package handlers

import (
	"net/http"
)

// Handler агрегирует все под-хендлеры
type Handler struct {
	postHandler    *PostHandler
	commentHandler *CommentHandler
	errorHandler   *ErrorHandler
}

// NewHandler конструктор
func NewHandler(
	postHandler *PostHandler,
	commentHandler *CommentHandler,
	errorHandler *ErrorHandler,
) *Handler {
	return &Handler{
		postHandler:    postHandler,
		commentHandler: commentHandler,
		errorHandler:   errorHandler,
	}
}

// RegisterRoutes регистрирует все HTTP маршруты
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// ==== Posts ====
	// Show all posts (catalog.html)
	mux.HandleFunc("/posts", h.postHandler.Posts)

	// Show one post by ID (post.html, includes comments)
	mux.HandleFunc("/posts/", h.postHandler.PostByID)

	// Create a new post (GET form + POST)
	mux.HandleFunc("/posts/create", h.postHandler.CreatePost)

	// Show archive of posts
	mux.HandleFunc("/posts/archive", h.postHandler.Archive)

	// Show single archived post
	mux.HandleFunc("/posts/archive/", h.postHandler.ArchiveByID)

	// ==== Comments ====
	// Create new comment under specific post
	// Example: POST /posts/123/comments
	mux.HandleFunc("/posts/", h.commentHandler.CreateComment)

	// Get all comments under specific post
	// Example: GET /posts/123/comments
	mux.HandleFunc("/posts/", h.commentHandler.GetCommentsByPost)

	// Reply to existing comment
	// Example: POST /comments/456/reply
	mux.HandleFunc("/comments/", h.commentHandler.ReplyToComment)

	// ==== Error page ====
	mux.HandleFunc("/error", h.errorHandler.ErrorPage)
}
