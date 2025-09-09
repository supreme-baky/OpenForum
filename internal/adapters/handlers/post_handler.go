package handlers

import (
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"1337b04rd/internal/domain"
	"1337b04rd/internal/domain/service"
)

// PostHandler отвечает за маршруты, связанные с постами
type PostHandler struct {
	postService  *service.PostService
	templates    *template.Template
	logger       *slog.Logger
	errorHandler *ErrorHandler
}

// NewPostHandler конструктор
func NewPostHandler(postService *service.PostService, tmpl *template.Template, logger *slog.Logger, errorHandler *ErrorHandler) *PostHandler {
	return &PostHandler{
		postService:  postService,
		templates:    tmpl,
		logger:       logger,
		errorHandler: errorHandler,
	}
}

// ==== Handlers ====

// Posts – выводит все посты (catalog.html)
func (h *PostHandler) Catalog(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("catalog page requested")

	posts, err := h.postService.GetAllActivePosts(r.Context())
	if err != nil {
		h.logger.Error("failed to load posts", slog.Any("err", err))
		h.errorHandler.HandleError(w, r, "failed to load posts", http.StatusInternalServerError)
		return
	}

	h.logger.Info("posts loaded for catalog", slog.Int("count", len(posts)))

	if err := h.templates.ExecuteTemplate(w, "catalog.html", posts); err != nil {
		h.logger.Error("template error", slog.Any("err", err))
		h.errorHandler.HandleError(w, r, "template error", http.StatusInternalServerError)
	}
}

// PostByID – выводит один пост по ID (post.html, включая комменты)
func (h *PostHandler) PostByID(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path /post/{id}
	path := r.URL.Path
	if len(path) < 7 { // "/post/" is 6 characters
		h.logger.Warn("invalid post path", slog.String("path", path))
		h.errorHandler.Handle404(w, r)
		return
	}

	idStr := path[6:] // Remove "/post/" prefix
	if idStr == "" {
		h.logger.Warn("empty post id")
		h.errorHandler.Handle404(w, r)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Warn("invalid post id", slog.String("id", idStr))
		h.errorHandler.Handle404(w, r)
		return
	}

	h.logger.Info("loading post", slog.Int64("id", id))

	post, comments, err := h.postService.GetPostWithComments(r.Context(), id)
	if err != nil || post == nil {
		h.logger.Warn("post not found", slog.Int64("id", id))
		h.errorHandler.Handle404(w, r)
		return
	}

	if post.IsArchived {
		http.Redirect(w, r, fmt.Sprintf("/archive/post/%d", post.ID), http.StatusSeeOther)
		return
	}

	h.logger.Info("post loaded", slog.Int64("id", id), slog.Int("comments_count", len(comments)))

	// Get session from context for template data
	session, _ := GetSessionFromContext(r.Context())

	// Ensure all required fields are present with fallbacks
	if post.UserAvatar == "" {
		post.UserAvatar = "/static/default-avatar.png"
	}
	if post.UserName == "" {
		post.UserName = "Anonymous"
	}

	// Ensure comment fields are properly set
	for _, comment := range comments {
		if comment.UserAvatar == "" {
			comment.UserAvatar = "/static/default-avatar.png"
		}
		if comment.UserName == "" {
			comment.UserName = "Anonymous"
		}
	}

	data := struct {
		*domain.Post
		Comments []*domain.Comment
		Session  *domain.Session
	}{
		Post:     post,
		Comments: comments,
		Session:  session,
	}

	if err := h.templates.ExecuteTemplate(w, "post.html", data); err != nil {
		h.logger.Error("template error", slog.Any("err", err))
		h.errorHandler.HandleError(w, r, "template error", http.StatusInternalServerError)
	}
}

// CreatePost – форма + создание нового поста
func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("create post requested", slog.String("method", r.Method))

	switch r.Method {
	case http.MethodGet:
		if err := h.templates.ExecuteTemplate(w, "create-post.html", nil); err != nil {
			h.logger.Error("template error", slog.Any("err", err))
			h.errorHandler.HandleError(w, r, "template error", http.StatusInternalServerError)
		}
	case http.MethodPost:
		if err := r.ParseMultipartForm(10 << 20); err != nil { // 10 MB max
			h.logger.Warn("invalid form submission", slog.Any("err", err))
			h.errorHandler.HandleError(w, r, "invalid form", http.StatusBadRequest)
			return
		}

		title := strings.TrimSpace(r.Form.Get("title"))
		content := strings.TrimSpace(r.Form.Get("content"))
		userName := strings.TrimSpace(r.Form.Get("user_name"))

		if title == "" || content == "" {
			data := map[string]interface{}{
				"Error":    "Заполните все обязательные поля / Please fill all required fields",
				"Title":    title,
				"Content":  content,
				"UserName": userName,
			}

			w.WriteHeader(http.StatusBadRequest)
			if err := h.templates.ExecuteTemplate(w, "create-post.html", data); err != nil {
				h.logger.Error("template error", slog.Any("err", err))
				h.errorHandler.HandleError(w, r, "template error", http.StatusInternalServerError)
			}
			return
		}

		// Default values if not provided
		if userName == "" {
			userName = "Anonymous"
		}

		// Get user session for avatar (from middleware)
		session, ok := GetSessionFromContext(r.Context())
		userAvatar := "/static/default-avatar.png"
		if ok && session != nil {
			userAvatar = session.UserAvatar
			if session.CustomName != "" {
				userName = session.CustomName
			} else if userName == "" || userName == "Anonymous" {
				userName = session.UserName
			}
		}

		// Handle file upload - delegate to service layer
		var imageURL string
		file, header, err := r.FormFile("image")
		if err == nil && file != nil {
			defer file.Close()

			// Read file data
			fileData := make([]byte, header.Size)
			if _, err := file.Read(fileData); err != nil {
				h.logger.Warn("failed to read uploaded file", slog.Any("err", err))
			} else {
				// Let the service layer handle S3 upload
				uploadedURL, uploadErr := h.postService.UploadImage(r.Context(), header.Filename, fileData)
				if uploadErr != nil {
					h.logger.Warn("failed to upload image", slog.Any("err", uploadErr))
				} else {
					imageURL = uploadedURL
				}
			}
		}

		post := &domain.Post{
			Title:        title,
			Text:         content,
			UserName:     userName,
			UserAvatar:   userAvatar,
			ImageURL:     imageURL,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
			LastActivity: time.Now(),
		}

		if err := h.postService.CreatePost(r.Context(), post); err != nil {
			h.logger.Error("failed to create post", slog.Any("err", err))
			h.errorHandler.HandleError(w, r, "failed to create post", http.StatusInternalServerError)
			return
		}

		h.logger.Info("post created", slog.Int64("id", post.ID), slog.String("title", post.Title))

		// Redirect to the new post
		http.Redirect(w, r, fmt.Sprintf("/post/%d", post.ID), http.StatusSeeOther)
	default:
		h.logger.Warn("method not allowed", slog.String("method", r.Method))
		h.errorHandler.HandleError(w, r, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// Archive – показать список архивных постов
func (h *PostHandler) Archive(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("archive page requested")

	posts, err := h.postService.GetAllArchivedPosts(r.Context())
	if err != nil {
		h.logger.Error("failed to load archive", slog.Any("err", err))
		h.errorHandler.HandleError(w, r, "failed to load archive", http.StatusInternalServerError)
		return
	}

	h.logger.Info("archive loaded", slog.Int("count", len(posts)))

	if err := h.templates.ExecuteTemplate(w, "archive.html", posts); err != nil {
		h.logger.Error("template error", slog.Any("err", err))
		h.errorHandler.HandleError(w, r, "template error", http.StatusInternalServerError)
	}
}

// ArchiveByID – показать конкретный архивный пост
func (h *PostHandler) ArchiveByID(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path /archive/post/{id}
	path := r.URL.Path
	if len(path) < 15 { // "/archive/post/" is 14 characters
		h.logger.Warn("invalid archive post path", slog.String("path", path))
		h.errorHandler.Handle404(w, r)
		return
	}

	idStr := path[14:] // Remove "/archive/post/" prefix
	if idStr == "" {
		h.logger.Warn("empty archive post id")
		h.errorHandler.Handle404(w, r)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Warn("invalid archive post id", slog.String("id", idStr))
		h.errorHandler.Handle404(w, r)
		return
	}

	h.logger.Info("loading archive post", slog.Int64("id", id))

	// Get post with comments for archived post
	post, comments, err := h.postService.GetPostWithComments(r.Context(), id)
	if err != nil || post == nil {
		h.logger.Warn("archive post not found", slog.Int64("id", id))
		h.errorHandler.Handle404(w, r)
		return
	}

	h.logger.Info("archive post loaded", slog.Int64("id", id), slog.String("title", post.Title))

	// Prepare data for archive-post template
	data := struct {
		Post     *domain.Post
		Comments []*domain.Comment
	}{
		Post:     post,
		Comments: comments,
	}

	h.logger.Info("archive post loaded", slog.Int64("id", id), slog.String("title", post.Title))

	if err := h.templates.ExecuteTemplate(w, "archive-post.html", data); err != nil {
		h.logger.Error("template error", slog.Any("err", err))
		h.errorHandler.HandleError(w, r, "template error", http.StatusInternalServerError)
	}
}
