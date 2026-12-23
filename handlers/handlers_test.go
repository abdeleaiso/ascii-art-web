package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func setupTestHandler(t *testing.T) *templateHandler {
	t.Helper()

	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(".."); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := os.Chdir(oldDir); err != nil {
			t.Error(err)
		}
	})

	handler, err := NewTemplatesHandler()
	if err != nil {
		t.Fatalf("failed to initialize handler: %v", err)
	}

	return handler
}

func TestNewTemplatesHandler(t *testing.T) {
	t.Run("Templates loaded successfully", func(t *testing.T) {
		handler := setupTestHandler(t)

		if handler == nil {
			t.Fatal("handler is nil")
		}

		if handler.templates == nil {
			t.Fatal("templates are nil")
		}

		if handler.templates.Lookup("home.html") == nil {
			t.Fatal("home.html was not loaded")
		}
	})

	t.Run("Templates directory missing", func(t *testing.T) {
		oldDir, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}

		tempDir := t.TempDir()

		if err := os.Chdir(tempDir); err != nil {
			t.Fatal(err)
		}

		defer os.Chdir(oldDir)

		handler, err := NewTemplatesHandler()

		if err == nil {
			t.Fatal("expected error when templates are missing")
		}

		if handler != nil {
			t.Error("expected nil handler")
		}
	})
}

func TestIsValidBanner(t *testing.T) {
	tests := []struct {
		name   string
		banner string
		valid  bool
	}{
		{"Standard banner", "standard.txt", true},
		{"Shadow banner", "shadow.txt", true},
		{"Thinkertoy banner", "thinkertoy.txt", true},
		{"Invalid banner", "invalid.txt", false},
		{"Empty banner", "", false},
		{"Wrong extension", "standard.html", false},
		{"Wrong capitalization", "STANDARD.txt", false},
		{"Path traversal", "../standard.txt", false},
		{"Absolute path", "/standard.txt", false},
		{"Similar filename", "standard.txt.txt", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidBanner(tt.banner)

			if result != tt.valid {
				t.Errorf("expected %v, got %v", tt.valid, result)
			}
		})
	}
}

func TestHome(t *testing.T) {
	t.Run("Successful homepage", func(t *testing.T) {
		handler := setupTestHandler(t)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		handler.Home(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("Missing template", func(t *testing.T) {
		handler := &templateHandler{
			templates: template.New("other.html"),
		}

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		handler.Home(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected 404, got %d", rec.Code)
		}
	})
}

func TestGenerateAscii(t *testing.T) {
	handler := setupTestHandler(t)

	tests := []struct {
		name   string
		form   url.Values
		status int
	}{
		{
			name:   "Missing data",
			form:   url.Values{"font": {"standard.txt"}},
			status: 400,
		},
		{
			name:   "Missing font",
			form:   url.Values{"data": {"Hello"}},
			status: 400,
		},
		{
			name:   "Empty data",
			form:   url.Values{"data": {""}, "font": {"standard.txt"}},
			status: 200,
		},
		{
			name:   "Empty font",
			form:   url.Values{"data": {"Hello"}, "font": {""}},
			status: 400,
		},
		{
			name:   "Invalid font",
			form:   url.Values{"data": {"Hello"}, "font": {"invalid.txt"}},
			status: 400,
		},
		{
			name:   "Wrong font extension",
			form:   url.Values{"data": {"Hello"}, "font": {"standard.html"}},
			status: 400,
		},
		{
			name:   "Path traversal",
			form:   url.Values{"data": {"Hello"}, "font": {"../standard.txt"}},
			status: 400,
		},
		{
			name:   "Valid standard banner",
			form:   url.Values{"data": {"Hello"}, "font": {"standard.txt"}},
			status: 200,
		},
		{
			name:   "Valid shadow banner",
			form:   url.Values{"data": {"Hello"}, "font": {"shadow.txt"}},
			status: 200,
		},
		{
			name:   "Valid thinkertoy banner",
			form:   url.Values{"data": {"Hello"}, "font": {"thinkertoy.txt"}},
			status: 200,
		},
		{
			name: "Newline input",
			form: url.Values{
				"data": {"Hello\nWorld"},
				"font": {"standard.txt"},
			},
			status: 200,
		},
		{
			name: "Special characters",
			form: url.Values{
				"data": {"!@#$%^&*()"},
				"font": {"standard.txt"},
			},
			status: 200,
		},
		{
			name: "Unicode input",
			form: url.Values{
				"data": {"こんにちは"},
				"font": {"standard.txt"},
			},
			status: 400,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodPost,
				"/ascii-art",
				strings.NewReader(tt.form.Encode()),
			)

			req.Header.Set(
				"Content-Type",
				"application/x-www-form-urlencoded",
			)

			rec := httptest.NewRecorder()

			handler.GenerateAscii(rec, req)

			if rec.Code != tt.status {
				t.Errorf(
					"expected %d, got %d. Response: %s",
					tt.status,
					rec.Code,
					rec.Body.String(),
				)
			}
		})
	}
}

func TestGenerateAsciiMultipleValues(t *testing.T) {
	handler := setupTestHandler(t)

	t.Run("Multiple data values", func(t *testing.T) {
		form := url.Values{
			"data": {"Hello", "World"},
			"font": {"standard.txt"},
		}

		req := httptest.NewRequest(
			http.MethodPost,
			"/ascii-art",
			strings.NewReader(form.Encode()),
		)

		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		rec := httptest.NewRecorder()

		handler.GenerateAscii(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("Multiple font values", func(t *testing.T) {
		form := url.Values{
			"data": {"Hello"},
			"font": {"standard.txt", "invalid.txt"},
		}

		req := httptest.NewRequest(
			http.MethodPost,
			"/ascii-art",
			strings.NewReader(form.Encode()),
		)

		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		rec := httptest.NewRecorder()

		handler.GenerateAscii(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
	})
}

func TestGenerateAsciiInvalidBody(t *testing.T) {
	handler := setupTestHandler(t)

	req := httptest.NewRequest(
		http.MethodPost,
		"/ascii-art",
		strings.NewReader("%ZZ"),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()

	handler.GenerateAscii(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestGenerateAsciiBodySize(t *testing.T) {
	handler := setupTestHandler(t)

	t.Run("Body exactly 100 KB", func(t *testing.T) {
		const suffix = "&font=standard.txt"
		const prefix = "data="

		dataSize := int(maxDataSize) - len(prefix) - len(suffix)

		form := prefix + strings.Repeat("A", dataSize) + suffix

		req := httptest.NewRequest(
			http.MethodPost,
			"/ascii-art",
			strings.NewReader(form),
		)

		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		rec := httptest.NewRecorder()

		handler.GenerateAscii(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("Body exceeds 100 KB", func(t *testing.T) {
		form := url.Values{
			"data": {strings.Repeat("A", int(maxDataSize)+1)},
			"font": {"standard.txt"},
		}

		req := httptest.NewRequest(
			http.MethodPost,
			"/ascii-art",
			strings.NewReader(form.Encode()),
		)

		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		rec := httptest.NewRecorder()

		handler.GenerateAscii(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", rec.Code)
		}
	})
}

func TestGenerateAsciiMissingTemplate(t *testing.T) {
	handler := &templateHandler{
		templates: template.New("other.html"),
	}

	form := url.Values{
		"data": {"Hello"},
		"font": {"standard.txt"},
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/ascii-art",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()

	handler.GenerateAscii(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestGenerateAsciiTemplateExecutionError(t *testing.T) {
	tmpl := template.Must(
		template.New("home.html").Parse(
			`{{.Missing.Field}}`,
		),
	)

	handler := &templateHandler{
		templates: tmpl,
	}

	form := url.Values{
		"data": {"Hello"},
		"font": {"standard.txt"},
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/ascii-art",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()

	handler.GenerateAscii(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

func TestGenerateAsciiWrongContentType(t *testing.T) {
	handler := setupTestHandler(t)

	req := httptest.NewRequest(
		http.MethodPost,
		"/ascii-art",
		strings.NewReader("data=Hello&font=standard.txt"),
	)

	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	handler.GenerateAscii(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestGenerateAsciiResponseContent(t *testing.T) {
	handler := setupTestHandler(t)

	form := url.Values{
		"data": {"Hello"},
		"font": {"standard.txt"},
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/ascii-art",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()

	handler.GenerateAscii(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	if rec.Body.Len() == 0 {
		t.Error("expected generated HTML response, got empty body")
	}

	if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Errorf("expected HTML content type, got %s",
			rec.Header().Get("Content-Type"))
	}
}

// Ensure the test file uses fmt for useful diagnostics if needed.
var _ = fmt.Sprintf
