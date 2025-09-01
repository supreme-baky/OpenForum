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

type CommentHandler struct {
	postService *service.PostService
	templates   *template.Template
	logger      *slog.Logger
}

func NewCommentHandler(postService *service.PostService, tmpl *template.Template, logger *slog.Logger) *CommentHandler {
	return &CommentHandler{
		postService: postService,
		templates:   tmpl,
		logger:      logger,
	}
}

// ==== Handlers ====

// AllComments – показать все комментарии под постом
func (h *CommentHandler) AllComments(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		h.logger.Warn("invalid comments path", slog.String("path", r.URL.Path))
		http.NotFound(w, r)
		return
	}

	postID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		h.logger.Warn("invalid post id for comments", slog.String("id", parts[2]))
		http.NotFound(w, r)
		return
	}

	post, comments, err := h.postService.GetPostWithComments(r.Context(), postID)
	if err != nil {
		h.logger.Error("failed to load comments", slog.Any("err", err), slog.Int64("post_id", postID))
		http.Error(w, "failed to load comments", http.StatusInternalServerError)
		return
	}

	h.logger.Info("comments loaded", slog.Int64("post_id", postID), slog.Int("count", len(comments)))

	data := struct {
		Post     *domain.Post
		Comments []*domain.Comment
	}{
		Post:     post,
		Comments: comments,
	}

	if err := h.templates.ExecuteTemplate(w, "comments.html", data); err != nil {
		h.logger.Error("template error", slog.Any("err", err))
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// CreateComment – форма + создание комментария
func (h *CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		h.logger.Warn("invalid create comment path", slog.String("path", r.URL.Path))
		http.NotFound(w, r)
		return
	}

	postID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		h.logger.Warn("invalid post id", slog.String("id", parts[2]))
		http.NotFound(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		if err := h.templates.ExecuteTemplate(w, "create_comment.html", postID); err != nil {
			h.logger.Error("template error", slog.Any("err", err))
			http.Error(w, "template error", http.StatusInternalServerError)
		}
	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			h.logger.Warn("invalid form submission", slog.Any("err", err))
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}

		text := r.Form.Get("text")
		userName := r.Form.Get("user_name")
		userAvatar := r.Form.Get("user_avatar")
		parentIDStr := r.Form.Get("parent_comment_id")

		if text == "" || userName == "" {
			h.logger.Warn("missing fields in comment creation",
				slog.String("user_name", userName),
				slog.String("text", text),
			)
			http.Error(w, "missing fields", http.StatusBadRequest)
			return
		}

		var parentID *int64
		if parentIDStr != "" {
			if pid, err := strconv.ParseInt(parentIDStr, 10, 64); err == nil {
				parentID = &pid
			} else {
				h.logger.Warn("invalid parent_comment_id", slog.String("id", parentIDStr))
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
			h.logger.Error("failed to create comment", slog.Any("err", err))
			http.Error(w, "failed to create comment", http.StatusInternalServerError)
			return
		}

		h.logger.Info("comment created",
			slog.Int64("post_id", postID),
			slog.String("user_name", userName),
			slog.String("text", text),
		)

		http.Redirect(w, r, fmt.Sprintf("/posts/%d/comments", postID), http.StatusSeeOther)
	default:
		h.logger.Warn("method not allowed", slog.String("method", r.Method))
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// GetCommentsByPost – алиас для AllComments
func (h *CommentHandler) GetCommentsByPost(w http.ResponseWriter, r *http.Request) {
	h.AllComments(w, r)
}

// ReplyToComment – форма для ответа на коммент
func (h *CommentHandler) ReplyToComment(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		h.logger.Warn("invalid reply path", slog.String("path", r.URL.Path))
		http.NotFound(w, r)
		return
	}
	parentID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		h.logger.Warn("invalid parent comment id", slog.String("id", parts[2]))
		http.NotFound(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		if err := h.templates.ExecuteTemplate(w, "reply_comment.html", parentID); err != nil {
			h.logger.Error("template error", slog.Any("err", err))
			http.Error(w, "template error", http.StatusInternalServerError)
		}
	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			h.logger.Warn("invalid form submission", slog.Any("err", err))
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}

		text := r.Form.Get("text")
		userName := r.Form.Get("user_name")
		userAvatar := r.Form.Get("user_avatar")
		postIDStr := r.Form.Get("post_id")

		postID, err := strconv.ParseInt(postIDStr, 10, 64)
		if err != nil {
			h.logger.Warn("invalid post id in reply", slog.String("id", postIDStr))
			http.Error(w, "invalid post id", http.StatusBadRequest)
			return
		}

		if text == "" || userName == "" {
			h.logger.Warn("missing fields in reply creation",
				slog.String("user_name", userName),
				slog.String("text", text),
			)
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
			h.logger.Error("failed to create reply", slog.Any("err", err))
			http.Error(w, "failed to create reply", http.StatusInternalServerError)
			return
		}

		h.logger.Info("reply created",
			slog.Int64("post_id", postID),
			slog.Int64("parent_id", parentID),
			slog.String("user_name", userName),
		)

		http.Redirect(w, r, fmt.Sprintf("/posts/%d/comments", postID), http.StatusSeeOther)
	default:
		h.logger.Warn("method not allowed", slog.String("method", r.Method))
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
