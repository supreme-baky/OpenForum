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
	h.logger.Info("error page requested")

	errorCode := r.URL.Query().Get("code")
	if errorCode == "" {
		errorCode = "404"
	}

	data := struct {
		ErrorCode string
		Message   string
	}{
		ErrorCode: errorCode,
		Message:   "Something went wrong. Please try again.",
	}

	if err := h.tmpl.ExecuteTemplate(w, "error.html", data); err != nil {
		h.logger.Error("error template failed", slog.Any("err", err))
		http.Error(w, "Error template failed", http.StatusInternalServerError)
	}
}

func (h *ErrorHandler) Handle404(w http.ResponseWriter, r *http.Request) {
    h.logger.Info("404 not found", slog.String("path", r.URL.Path))
    
    w.WriteHeader(http.StatusNotFound)
    data := struct {
        ErrorCode string
        Message   string
    }{
        ErrorCode: "404",
        Message:   "Page not found. Please check the URL and try again.",
    }
    
    if err := h.tmpl.ExecuteTemplate(w, "error.html", data); err != nil {
        h.logger.Error("error template failed", slog.Any("err", err))
        http.Error(w, "Error template failed", http.StatusInternalServerError)
    }
}
