package routes

import (
	"net/http"

	"ascii-art-web/handlers"
)

func Register(mux *http.ServeMux) error {
	templateHandler, err := handlers.NewTemplatesHandler() // to parse global templates
	if err != nil {
		return err
	}
	// regiter routes
	mux.HandleFunc("GET /{$}", templateHandler.Home)
	mux.HandleFunc("POST /ascii-art", templateHandler.GenerateAscii)
	return nil
}
