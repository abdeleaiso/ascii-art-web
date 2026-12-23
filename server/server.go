package server

import (
	"net/http"
	"time"

	"ascii-art-web/routes"
)

func Setup() (*http.Server, error) {
	mux := http.NewServeMux() // intialize the router
	err := routes.Register(mux)
	if err != nil {
		return nil, err
	}

	return &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}, nil
}
