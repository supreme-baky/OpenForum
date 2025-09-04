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
	postService *service.PostService
	templates   *template.Template
	logger      *slog.Logger
}

// NewPostHandler конструктор
func NewPostHandler(postService *service.PostService, tmpl *template.Template, logger *slog.Logger) *PostHandler {
	return &PostHandler{
		postService: postService,
		templates:   tmpl,
		logger:      logger,
	}
}

// ==== Handlers ====

// Posts – выводит все посты (catalog.html)
func (h *PostHandler) Posts(w http.ResponseWriter, r *http.Request) {
	posts, err := h.postService.GetAllActivePosts(r.Context())
	if err != nil {
		h.logger.Error("failed to load posts", slog.Any("err", err))
		http.Error(w, "failed to load posts", http.StatusInternalServerError)
		return
	}

	if err := h.templates.ExecuteTemplate(w, "catalog.html", posts); err != nil {
		h.logger.Error("template error", slog.Any("err", err))
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// PostByID – выводит один пост по ID (post.html, включая комменты)
func (h *PostHandler) PostByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/posts/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Warn("invalid post id", slog.String("id", idStr))
		http.NotFound(w, r)
		return
	}

	post, comments, err := h.postService.GetPostWithComments(r.Context(), id)
	if err != nil || post == nil {
		h.logger.Warn("post not found", slog.Int64("id", id))
		http.NotFound(w, r)
		return
	}

	h.logger.Info("post loaded", slog.Int64("id", id), slog.Int("comments_count", len(comments)))

	data := struct {
		Post     *domain.Post
		Comments []*domain.Comment
	}{
		Post:     post,
		Comments: comments,
	}

	if err := h.templates.ExecuteTemplate(w, "post.html", data); err != nil {
		h.logger.Error("template error", slog.Any("err", err))
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// CreatePost – форма + создание нового поста
func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if err := h.templates.ExecuteTemplate(w, "create-post.html", nil); err != nil {
			h.logger.Error("template error", slog.Any("err", err))
			http.Error(w, "template error", http.StatusInternalServerError)
		}
	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			h.logger.Warn("invalid form submission", slog.Any("err", err))
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}

		title := r.Form.Get("title")
		content := r.Form.Get("content")
		userName := r.Form.Get("user_name")
		userAvatar := r.Form.Get("user_avatar")
		image := r.Form.Get("image")

		if title == "" || content == "" || userName == "" {
			h.logger.Warn("missing fields in post creation",
				slog.String("title", title),
				slog.String("user_name", userName),
			)
			http.Error(w, "missing fields", http.StatusBadRequest)
			return
		}

		post := &domain.Post{
			Title:        title,
			Text:         content,
			UserName:     userName,
			UserAvatar:   userAvatar,
			ImageURL:     image,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
			LastActivity: time.Now(),
		}

		if err := h.postService.CreatePost(r.Context(), post); err != nil {
			h.logger.Error("failed to create post", slog.Any("err", err))
			http.Error(w, "failed to create post", http.StatusInternalServerError)
			return
		}

		h.logger.Info("post created", slog.Int64("id", post.ID), slog.String("title", post.Title))

		http.Redirect(w, r, fmt.Sprintf("/posts/%d", post.ID), http.StatusSeeOther)
	default:
		h.logger.Warn("method not allowed", slog.String("method", r.Method))
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// Archive – показать список архивных постов
func (h *PostHandler) Archive(w http.ResponseWriter, r *http.Request) {
	posts, err := h.postService.GetAllArchivedPosts(r.Context())
	if err != nil {
		h.logger.Error("failed to load archive", slog.Any("err", err))
		http.Error(w, "failed to load archive", http.StatusInternalServerError)
		return
	}

	h.logger.Info("archive loaded", slog.Int("count", len(posts)))

	if err := h.templates.ExecuteTemplate(w, "archive.html", posts); err != nil {
		h.logger.Error("template error", slog.Any("err", err))
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// ArchiveByID – показать конкретный архивный пост
func (h *PostHandler) ArchiveByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/posts/archive/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Warn("invalid archive post id", slog.String("id", idStr))
		http.NotFound(w, r)
		return
	}

	post, err := h.postService.GetPostByID(r.Context(), id)
	if err != nil || post == nil {
		h.logger.Warn("archive post not found", slog.Int64("id", id))
		http.NotFound(w, r)
		return
	}

	h.logger.Info("archive post loaded", slog.Int64("id", id), slog.String("title", post.Title))

	if err := h.templates.ExecuteTemplate(w, "archive-post.html", post); err != nil {
		h.logger.Error("template error", slog.Any("err", err))
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}
