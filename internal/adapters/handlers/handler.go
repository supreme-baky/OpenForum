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

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// ==== Posts ====
	// Show all posts (catalog.html)
	mux.HandleFunc("/posts", h.postHandler.Posts)

	// Show one post by ID (ex: /post?id=123)
	mux.HandleFunc("/post", h.postHandler.PostByID)

	// Create a new post (GET form + POST)
	mux.HandleFunc("/posts/create", h.postHandler.CreatePost)

	// Show archive of posts
	mux.HandleFunc("/posts/archive", h.postHandler.Archive)

	// Show single archived post (ex: /posts/archive/post?id=45)
	mux.HandleFunc("/posts/archive/post", h.postHandler.ArchiveByID)

	// ==== Comments ====
	// Create new comment under specific post (ex: POST /comments/create?post_id=123)
	mux.HandleFunc("/comments/create", h.commentHandler.CreateComment)

	// Get all comments under specific post (ex: GET /comments?post_id=123)
	mux.HandleFunc("/comments", h.commentHandler.GetCommentsByPost)

	// Reply to existing comment (ex: POST /comments/reply?comment_id=456)
	mux.HandleFunc("/comments/reply", h.commentHandler.ReplyToComment)

	// ==== Error page ====
	mux.HandleFunc("/error", h.errorHandler.ErrorPage)
}
