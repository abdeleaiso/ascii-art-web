package routes

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestRegister(t *testing.T) {
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(".."); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldDir)

	mux := http.NewServeMux()

	err = Register(mux)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	tests := []struct {
		name   string
		method string
		path   string
		status int
	}{
		{"GET homepage", "GET", "/", 200},
		{"POST homepage", "POST", "/", 405},
		{"PUT homepage", "PUT", "/", 405},
		{"DELETE homepage", "DELETE", "/", 405},
		{"POST ASCII art", "POST", "/ascii-art", 400},
		{"GET ASCII art", "GET", "/ascii-art", 405},
		{"PUT ASCII art", "PUT", "/ascii-art", 405},
		{"DELETE ASCII art", "DELETE", "/ascii-art", 405},
		{"Unknown route", "GET", "/unknown", 404},
		{"Unknown POST route", "POST", "/unknown", 404},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Errorf("expected %d, got %d", tt.status, rec.Code)
			}
		})
	}
}
