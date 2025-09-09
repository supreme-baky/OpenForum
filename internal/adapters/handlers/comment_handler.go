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
	postService  *service.PostService
	templates    *template.Template
	logger       *slog.Logger
	errorHandler *ErrorHandler
}

func NewCommentHandler(postService *service.PostService, tmpl *template.Template, logger *slog.Logger, errorHandler *ErrorHandler) *CommentHandler {
	return &CommentHandler{
		postService:  postService,
		templates:    tmpl,
		logger:       logger,
		errorHandler: errorHandler,
	}
}

// ==== Handlers ====

// CreateComment – форма + создание комментария
func (h *CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("create comment requested", slog.String("method", r.Method))

	if r.Method != http.MethodPost {
		h.logger.Warn("method not allowed for create comment", slog.String("method", r.Method))
		h.errorHandler.HandleError(w, r, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Get session from context
	session, hasSession := GetSessionFromContext(r.Context())
	if !hasSession || session == nil {
		h.logger.Error("no session found in context for comment creation")
		h.errorHandler.HandleError(w, r, "session required", http.StatusUnauthorized)
		return
	}

	h.logger.Info("session found for comment creation",
		slog.String("user", session.UserName),
		slog.String("token", session.Token[:8]+"..."))

	if err := r.ParseForm(); err != nil {
		h.logger.Warn("invalid form submission", slog.Any("err", err))
		h.errorHandler.HandleError(w, r, "invalid form", http.StatusBadRequest)
		return
	}

	// Get form fields
	text := strings.TrimSpace(r.Form.Get("content"))
	customName := strings.TrimSpace(r.Form.Get("user_name"))
	postIDStr := r.Form.Get("post_id")
	parentIDStr := r.Form.Get("parent_comment_id")

	h.logger.Info("comment form data",
		slog.String("content", text),
		slog.String("custom_name", customName),
		slog.String("post_id", postIDStr),
		slog.String("parent_id", parentIDStr))

	// Validate required fields
	if text == "" {
		h.logger.Warn("missing text in comment creation")
		h.errorHandler.HandleError(w, r, "comment text is required", http.StatusBadRequest)
		return
	}

	postID, err := strconv.ParseInt(postIDStr, 10, 64)
	if err != nil {
		h.logger.Warn("invalid post id in comment creation", slog.String("post_id", postIDStr))
		h.errorHandler.HandleError(w, r, "invalid post id", http.StatusBadRequest)
		return
	}

	// Check if post is archived before allowing comments
	post, err := h.postService.GetPostByID(r.Context(), postID)
	if err != nil {
		h.logger.Error("failed to get post for comment validation", slog.Any("err", err))
		h.errorHandler.HandleError(w, r, "Post not found", http.StatusNotFound)
		return
	}

	if post == nil {
		h.logger.Warn("post not found for comment", slog.Int64("post_id", postID))
		h.errorHandler.HandleError(w, r, "Post not found", http.StatusNotFound)
		return
	}

	if post.IsArchived {
		h.logger.Warn("attempt to comment on archived post", slog.Int64("post_id", postID))
		h.errorHandler.HandleError(w, r, "Cannot comment on archived posts", http.StatusForbidden)
		return
	}

	// Determine final username
	finalUserName := session.UserName
	if customName != "" && customName != "Anonymous" {
		finalUserName = customName
		// Update session with custom name
		session.CustomName = customName
	} else if session.CustomName != "" {
		finalUserName = session.CustomName
	}

	// Use session avatar
	userAvatar := session.UserAvatar
	if userAvatar == "" {
		userAvatar = "/static/default-avatar.png"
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
		UserName:        finalUserName,
		UserAvatar:      userAvatar,
		CreatedAt:       time.Now(),
	}

	if err := h.postService.CreateComment(r.Context(), comment); err != nil {
		h.logger.Error("failed to create comment", slog.Any("err", err))
		h.errorHandler.HandleError(w, r, "failed to create comment", http.StatusInternalServerError)
		return
	}

	h.logger.Info("comment created",
		slog.Int64("comment_id", comment.ID),
		slog.Int64("post_id", postID),
		slog.String("user_name", finalUserName),
		slog.String("text", text),
	)

	// Redirect back to the post
	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}

// GetCommentsByPost – алиас для AllComments
func (h *CommentHandler) GetCommentsByPost(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("get comments requested")
	postIDStr := r.URL.Query().Get("post_id")
	if postIDStr == "" {
		h.logger.Warn("missing post_id parameter")
		h.errorHandler.HandleError(w, r, "post_id parameter is required", http.StatusBadRequest)
		return
	}

	postID, err := strconv.ParseInt(postIDStr, 10, 64)
	if err != nil {
		h.logger.Warn("invalid post_id parameter", slog.String("post_id", postIDStr))
		h.errorHandler.HandleError(w, r, "invalid post_id", http.StatusBadRequest)
		return
	}

	_, comments, err := h.postService.GetPostWithComments(r.Context(), postID)
	if err != nil {
		h.logger.Error("failed to load comments", slog.Any("err", err), slog.Int64("post_id", postID))
		h.errorHandler.HandleError(w, r, "failed to load comments", http.StatusInternalServerError)
		return
	}

	h.logger.Info("comments loaded", slog.Int64("post_id", postID), slog.Int("count", len(comments)))

	// For JSON API response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}

// ReplyToComment – форма для ответа на коммент
func (h *CommentHandler) ReplyToComment(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("reply to comment requested", slog.String("method", r.Method))

	if r.Method != http.MethodPost {
		h.logger.Warn("method not allowed for reply", slog.String("method", r.Method))
		h.errorHandler.HandleError(w, r, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get session from context
	session, hasSession := GetSessionFromContext(r.Context())
	if !hasSession || session == nil {
		h.logger.Error("no session found in context")
		h.errorHandler.HandleError(w, r, "session required", http.StatusUnauthorized)
		return
	}

	if err := r.ParseForm(); err != nil {
		h.logger.Warn("invalid form submission", slog.Any("err", err))
		h.errorHandler.HandleError(w, r, "invalid form", http.StatusBadRequest)
		return
	}

	text := strings.TrimSpace(r.Form.Get("content"))
	customName := strings.TrimSpace(r.Form.Get("user_name"))
	postIDStr := r.Form.Get("post_id")
	parentIDStr := r.Form.Get("parent_comment_id")

	// Validate required fields
	if text == "" {
		h.logger.Warn("missing text in reply creation")
		h.errorHandler.HandleError(w, r, "reply text is required", http.StatusBadRequest)
		return
	}

	postID, err := strconv.ParseInt(postIDStr, 10, 64)
	if err != nil {
		h.logger.Warn("invalid post id in reply", slog.String("id", postIDStr))
		h.errorHandler.HandleError(w, r, "invalid post id", http.StatusBadRequest)
		return
	}

	parentID, err := strconv.ParseInt(parentIDStr, 10, 64)
	if err != nil {
		h.logger.Warn("invalid parent comment id in reply", slog.String("parent_id", parentIDStr))
		h.errorHandler.HandleError(w, r, "invalid parent comment id", http.StatusBadRequest)
		return
	}

	// Determine final username
	finalUserName := session.UserName
	if customName != "" && customName != "Anonymous" {
		finalUserName = customName
		session.CustomName = customName
	} else if session.CustomName != "" {
		finalUserName = session.CustomName
	}

	// Use session avatar
	userAvatar := session.UserAvatar
	if userAvatar == "" {
		userAvatar = "/static/default-avatar.png"
	}

	comment := &domain.Comment{
		PostID:          postID,
		ParentCommentID: &parentID,
		Text:            text,
		UserName:        finalUserName,
		UserAvatar:      userAvatar,
		CreatedAt:       time.Now(),
	}

	if err := h.postService.CreateComment(r.Context(), comment); err != nil {
		h.logger.Error("failed to create reply", slog.Any("err", err))
		h.errorHandler.HandleError(w, r, "failed to create reply", http.StatusInternalServerError)
		return
	}

	h.logger.Info("reply created",
		slog.Int64("comment_id", comment.ID),
		slog.Int64("post_id", postID),
		slog.Int64("parent_id", parentID),
		slog.String("user_name", finalUserName),
	)
	// Redirect back to the post
	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}

// AllComments – показать все комментарии под постом
func (h *CommentHandler) AllComments(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		h.logger.Warn("invalid comments path", slog.String("path", r.URL.Path))
		h.errorHandler.Handle404(w, r)
		return
	}

	postID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		h.logger.Warn("invalid post id for comments", slog.String("id", parts[2]))
		h.errorHandler.Handle404(w, r)
		return
	}

	post, comments, err := h.postService.GetPostWithComments(r.Context(), postID)
	if err != nil {
		h.logger.Error("failed to load comments", slog.Any("err", err), slog.Int64("post_id", postID))
		h.errorHandler.HandleError(w, r, "failed to load comments", http.StatusInternalServerError)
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
		h.errorHandler.HandleError(w, r, "template error", http.StatusInternalServerError)
	}
}
