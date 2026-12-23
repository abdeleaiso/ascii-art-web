package asciiart

import (
	"os"
	"strings"
	"testing"
)

func TestPrintGraphicRepresentation(t *testing.T) {
	// Tests run from the asciiart directory.
	banners := []string{
		"../banners/standard.txt",
		"../banners/shadow.txt",
		"../banners/thinkertoy.txt",
	}

	tests := []struct {
		name    string
		input   string
		banner  string
		wantErr bool
	}{
		{
			name:   "Normal text",
			input:  "Hello",
			banner: banners[0],
		},
		{
			name:   "Single character",
			input:  "A",
			banner: banners[0],
		},
		{
			name:   "Multiple words",
			input:  "Hello World",
			banner: banners[0],
		},
		{
			name:   "Numbers",
			input:  "123456",
			banner: banners[0],
		},
		{
			name:   "Special characters",
			input:  "!@#$%",
			banner: banners[0],
		},
		{
			name:   "Newline",
			input:  "Hello\nWorld",
			banner: banners[0],
		},
		{
			name:   "Multiple newlines",
			input:  "Hello\n\nWorld",
			banner: banners[0],
		},
		{
			name:   "Empty input",
			input:  "",
			banner: banners[0],
		},
		{
			name:   "Standard banner",
			input:  "Hello",
			banner: banners[0],
		},
		{
			name:   "Shadow banner",
			input:  "Hello",
			banner: banners[1],
		},
		{
			name:   "Thinkertoy banner",
			input:  "Hello",
			banner: banners[2],
		},
		{
			name:    "Invalid banner",
			input:   "Hello",
			banner:  "../banners/invalid.txt",
			wantErr: true,
		},
		{
			name:    "Missing banner",
			input:   "Hello",
			banner:  "../banners/missing.txt",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PrintGraphicRepresentation(tt.input, tt.banner)

			if tt.wantErr {
				if err == nil {
					t.Error("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.input != "" && got == "" {
				t.Error("expected ASCII art, got empty output")
			}
		})
	}
}

func TestPrintGraphicRepresentationDeterministic(t *testing.T) {
	input := "Hello"
	banner := "../banners/standard.txt"

	first, err := PrintGraphicRepresentation(input, banner)
	if err != nil {
		t.Fatal(err)
	}

	second, err := PrintGraphicRepresentation(input, banner)
	if err != nil {
		t.Fatal(err)
	}

	if first != second {
		t.Error("expected identical output for identical input")
	}
}

func TestBannerFilesExist(t *testing.T) {
	banners := []string{
		"../banners/standard.txt",
		"../banners/shadow.txt",
		"../banners/thinkertoy.txt",
	}

	for _, banner := range banners {
		t.Run(banner, func(t *testing.T) {
			info, err := os.Stat(banner)
			if err != nil {
				t.Fatalf("banner file not found: %v", err)
			}

			if info.IsDir() {
				t.Error("expected a file, got a directory")
			}
		})
	}
}

func TestPrintGraphicRepresentationOutput(t *testing.T) {
	got, err := PrintGraphicRepresentation("Hello", "../banners/standard.txt")
	if err != nil {
		t.Fatal(err)
	}

	if strings.TrimSpace(got) == "" {
		t.Error("ASCII output should not be empty")
	}
}
