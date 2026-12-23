package server

import (
	"os"
	"testing"
)

func TestSetup(t *testing.T) {
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(".."); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldDir)

	srv, err := Setup()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if srv == nil {
		t.Fatal("expected server, got nil")
	}

	if srv.Addr != ":8080" {
		t.Errorf("expected :8080, got %s", srv.Addr)
	}

	if srv.Handler == nil {
		t.Error("expected non-nil handler")
	}
}
