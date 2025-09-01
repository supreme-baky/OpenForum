package handlers

import (
	"html/template"
	"log/slog"
	"net/http"
)

type ErrorHandler struct {
	tmpl   *template.Template
	logger *slog.Logger
}

func NewErrorHandler(tmpl *template.Template, logger *slog.Logger) *ErrorHandler {
	return &ErrorHandler{
		tmpl:   tmpl,
		logger: logger,
	}
}

func (h *ErrorHandler) ErrorPage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	h.tmpl.ExecuteTemplate(w, "error.html", map[string]any{
		"Message": "Something went wrong",
	})
}
