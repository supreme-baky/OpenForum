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

// ErrorPage handles the /error endpoint
func (h *ErrorHandler) ErrorPage(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("error page requested")

	errorCode := r.URL.Query().Get("code")
	if errorCode == "" {
		errorCode = "500"
	}

	errorMessage := r.URL.Query().Get("message")
	if errorMessage == "" {
		errorMessage = "Something went wrong. Please try again."
	}

	data := struct {
		ErrorCode string
		Message   string
	}{
		ErrorCode: errorCode,
		Message:   errorMessage,
	}

	w.WriteHeader(http.StatusInternalServerError)
	if err := h.tmpl.ExecuteTemplate(w, "error.html", data); err != nil {
		h.logger.Error("error template failed", slog.Any("err", err))
		http.Error(w, "Error template failed", http.StatusInternalServerError)
	}
}

// Handle404 handles 404 not found errors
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

// HandleError handles any error with custom message and status code
func (h *ErrorHandler) HandleError(w http.ResponseWriter, r *http.Request, message string, statusCode int) {
	h.logger.Info("error handler called",
		slog.String("path", r.URL.Path),
		slog.String("message", message),
		slog.Int("status_code", statusCode))

	// Map status codes to readable error codes
	var errorCodeStr string
	switch statusCode {
	case http.StatusNotFound:
		errorCodeStr = "404"
	case http.StatusBadRequest:
		errorCodeStr = "400"
	case http.StatusUnauthorized:
		errorCodeStr = "401"
	case http.StatusForbidden:
		errorCodeStr = "403"
	case http.StatusMethodNotAllowed:
		errorCodeStr = "405"
	case http.StatusInternalServerError:
		errorCodeStr = "500"
	default:
		errorCodeStr = "Error"
	}

	w.WriteHeader(statusCode)
	data := struct {
		ErrorCode string
		Message   string
	}{
		ErrorCode: errorCodeStr,
		Message:   message,
	}

	if err := h.tmpl.ExecuteTemplate(w, "error.html", data); err != nil {
		h.logger.Error("error template failed", slog.Any("err", err))
		// Fallback to basic HTTP error
		http.Error(w, message, statusCode)
	}
}
