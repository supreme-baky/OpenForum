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

type CommentHandler struct {
	postService *service.PostService
	templates   *template.Template
}

func NewCommentHandler(postService *service.PostService, tmpl *template.Template) *CommentHandler {
	return &CommentHandler{
		postService: postService,
		templates:   tmpl,
	}
}

// ==== Handlers ====

// AllComments – показать все комментарии под постом
func (h *CommentHandler) AllComments(w http.ResponseWriter, r *http.Request) {
	// /posts/{id}/comments
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.NotFound(w, r)
		return
	}
	postID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	post, comments, err := h.postService.GetPostWithComments(r.Context(), postID)
	if err != nil {
		http.Error(w, "failed to load comments", http.StatusInternalServerError)
		return
	}

	data := struct {
		Post     *domain.Post
		Comments []*domain.Comment
	}{
		Post:     post,
		Comments: comments,
	}

	if err := h.templates.ExecuteTemplate(w, "comments.html", data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// CreateComment – форма + создание комментария
func (h *CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	// /posts/{id}/comments/create
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.NotFound(w, r)
		return
	}

	postID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		// Форма для добавления комментария
		if err := h.templates.ExecuteTemplate(w, "create_comment.html", postID); err != nil {
			http.Error(w, "template error", http.StatusInternalServerError)
		}
	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}

		text := r.Form.Get("text")
		userName := r.Form.Get("user_name")
		userAvatar := r.Form.Get("user_avatar")
		parentIDStr := r.Form.Get("parent_comment_id") // если это ответ на другой коммент

		if text == "" || userName == "" {
			http.Error(w, "missing fields", http.StatusBadRequest)
			return
		}

		var parentID *int64
		if parentIDStr != "" {
			if pid, err := strconv.ParseInt(parentIDStr, 10, 64); err == nil {
				parentID = &pid
			}
		}

		comment := &domain.Comment{
			PostID:          postID,
			ParentCommentID: parentID,
			Text:            text,
			UserName:        userName,
			UserAvatar:      userAvatar,
			CreatedAt:       time.Now(),
		}

		if err := h.postService.CreateComment(r.Context(), comment); err != nil {
			http.Error(w, "failed to create comment", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, fmt.Sprintf("/posts/%d/comments", postID), http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// GetCommentsByPost – алиас для AllComments
func (h *CommentHandler) GetCommentsByPost(w http.ResponseWriter, r *http.Request) {
	h.AllComments(w, r)
}

// ReplyToComment – форма для ответа на коммент
func (h *CommentHandler) ReplyToComment(w http.ResponseWriter, r *http.Request) {
	// /comments/{id}/reply
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.NotFound(w, r)
		return
	}
	parentID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		// форма ответа
		if err := h.templates.ExecuteTemplate(w, "reply_comment.html", parentID); err != nil {
			http.Error(w, "template error", http.StatusInternalServerError)
		}
	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}

		text := r.Form.Get("text")
		userName := r.Form.Get("user_name")
		userAvatar := r.Form.Get("user_avatar")
		postIDStr := r.Form.Get("post_id")

		postID, err := strconv.ParseInt(postIDStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid post id", http.StatusBadRequest)
			return
		}

		if text == "" || userName == "" {
			http.Error(w, "missing fields", http.StatusBadRequest)
			return
		}

		comment := &domain.Comment{
			PostID:          postID,
			ParentCommentID: &parentID,
			Text:            text,
			UserName:        userName,
			UserAvatar:      userAvatar,
			CreatedAt:       time.Now(),
		}

		if err := h.postService.CreateComment(r.Context(), comment); err != nil {
			http.Error(w, "failed to create reply", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, fmt.Sprintf("/posts/%d/comments", postID), http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
