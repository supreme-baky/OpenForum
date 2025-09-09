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
	// ==== Root redirect ====
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/catalog", http.StatusSeeOther)
			return
		}
		// Handle 404 for any unmatched routes
		h.errorHandler.Handle404(w, r)
	})

	// ==== Main Pages ====
	// Show all posts (catalog.html)
	mux.HandleFunc("/catalog", h.postHandler.Catalog)

	// Show archive of posts - matches template link
	mux.HandleFunc("/archive", h.postHandler.Archive)

	// Create post form and submission - matches template link
	mux.HandleFunc("/create-post", h.postHandler.CreatePost)

	// ==== Posts ====
	// Show one post by ID (pattern: /post/{id})
	mux.HandleFunc("/post/", h.postHandler.PostByID)

	// Show single archived post
	mux.HandleFunc("/archive/post/", h.postHandler.ArchiveByID)

	// ==== Comments ====
	// Create new comment under specific post (ex: POST /comments/create?post_id=123)
	mux.HandleFunc("/comments/create", h.commentHandler.CreateComment)

	// Reply to existing comment (ex: POST /comments/reply?comment_id=456)
	mux.HandleFunc("/comments/reply", h.commentHandler.ReplyToComment)

	// ==== Error page ====
	mux.HandleFunc("/error", h.errorHandler.ErrorPage)

	// ==== Static files ====
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static/"))))
}
