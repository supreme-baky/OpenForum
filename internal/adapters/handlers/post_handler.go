package handlers

import (
	"fmt"
	"html/template"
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
}

// NewPostHandler конструктор
func NewPostHandler(postService *service.PostService, tmpl *template.Template) *PostHandler {
	return &PostHandler{
		postService: postService,
		templates:   tmpl,
	}
}

// ==== Handlers ====

// Posts – выводит все посты (catalog.html)
func (h *PostHandler) Posts(w http.ResponseWriter, r *http.Request) {
	posts, err := h.postService.GetAllActivePosts(r.Context())
	if err != nil {
		http.Error(w, "failed to load posts", http.StatusInternalServerError)
		return
	}

	if err := h.templates.ExecuteTemplate(w, "catalog.html", posts); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// PostByID – выводит один пост по ID (post.html, включая комменты)
func (h *PostHandler) PostByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/posts/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	post, comments, err := h.postService.GetPostWithComments(r.Context(), id)
	if err != nil || post == nil {
		http.NotFound(w, r)
		return
	}

	data := struct {
		Post     *domain.Post
		Comments []*domain.Comment
	}{
		Post:     post,
		Comments: comments,
	}

	if err := h.templates.ExecuteTemplate(w, "post.html", data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// CreatePost – форма + создание нового поста
func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Показать HTML форму
		if err := h.templates.ExecuteTemplate(w, "create_post.html", nil); err != nil {
			http.Error(w, "template error", http.StatusInternalServerError)
		}
	case http.MethodPost:
		// Обработать отправку формы
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}

		title := r.Form.Get("title")
		content := r.Form.Get("content")
		userName := r.Form.Get("user_name")
		userAvatar := r.Form.Get("user_avatar")
		image := r.Form.Get("image")

		if title == "" || content == "" || userName == "" {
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
			http.Error(w, "failed to create post", http.StatusInternalServerError)
			return
		}

		// Редирект на новый пост
		http.Redirect(w, r, fmt.Sprintf("/posts/%d", post.ID), http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// Archive – показать список архивных постов
func (h *PostHandler) Archive(w http.ResponseWriter, r *http.Request) {
	posts, err := h.postService.GetAllArchivedPosts(r.Context())
	if err != nil {
		http.Error(w, "failed to load archive", http.StatusInternalServerError)
		return
	}

	if err := h.templates.ExecuteTemplate(w, "archive.html", posts); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// ArchiveByID – показать конкретный архивный пост
func (h *PostHandler) ArchiveByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/posts/archive/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	post, err := h.postService.GetPostByID(r.Context(), id)
	if err != nil || post == nil {
		http.NotFound(w, r)
		return
	}

	if err := h.templates.ExecuteTemplate(w, "archive_post.html", post); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}
