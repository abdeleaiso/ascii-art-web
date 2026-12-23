package handlers

import (
	"html/template"
	"net/http"
)

type templateHandler struct {
	templates *template.Template
}

func NewTemplatesHandler() (*templateHandler, error) {
	tmpl, err := template.ParseGlob("templates/*.html")
	if err != nil {
		return nil, err
	}
	return &templateHandler{
		templates: tmpl,
	}, nil
}

func (h *templateHandler) Home(w http.ResponseWriter, r *http.Request) {
	tmpl := h.templates.Lookup("home.html")
	if tmpl == nil {
		http.Error(w, "template not found", http.StatusNotFound)
		return
	}

	err := tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
