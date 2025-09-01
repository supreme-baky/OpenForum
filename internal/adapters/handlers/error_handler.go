package handlers

import (
	"html/template"
	"net/http"
)

type ErrorHandler struct {
	tmpl *template.Template
}

func NewErrorHandler(tmpl *template.Template) *ErrorHandler {
	return &ErrorHandler{tmpl: tmpl}
}

func (h *ErrorHandler) ErrorPage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	h.tmpl.ExecuteTemplate(w, "error.html", map[string]any{
		"Message": "Something went wrong",
	})
}
