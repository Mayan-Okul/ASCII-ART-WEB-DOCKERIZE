package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

// TestMain moves the working directory up to the project root before running
// any tests, since these handlers load templates using a path relative to
// the repo root (templates/index.html), not relative to this package folder.
func TestMain(m *testing.M) {
	if err := os.Chdir(".."); err != nil {
		panic("failed to chdir to project root: " + err.Error())
	}
	os.Exit(m.Run())
}

// ---- HomeHandler ----

func TestHomeHandler_GetRoot_ReturnsOK(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	HomeHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestHomeHandler_WrongPath_ReturnsNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
	rec := httptest.NewRecorder()

	HomeHandler(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestHomeHandler_WrongMethod_ReturnsMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rec := httptest.NewRecorder()

	HomeHandler(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

// ---- AsciiArtHandler ----

func postForm(t *testing.T, values url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/ascii-art", strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	AsciiArtHandler(rec, req)
	return rec
}

func TestAsciiArtHandler_WrongMethod_ReturnsMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/ascii-art", nil)
	rec := httptest.NewRecorder()

	AsciiArtHandler(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestAsciiArtHandler_MissingBanner_ReturnsBadRequest(t *testing.T) {
	values := url.Values{"text": {"hello"}} // no "banner" field at all
	rec := postForm(t, values)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestAsciiArtHandler_InvalidBanner_ReturnsBadRequest(t *testing.T) {
	values := url.Values{"text": {"hello"}, "banner": {"not-a-real-banner"}}
	rec := postForm(t, values)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestAsciiArtHandler_ValidRequest_ReturnsOK(t *testing.T) {
	values := url.Values{"text": {"hi"}, "banner": {"standard"}}
	rec := postForm(t, values)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "<html") {
		t.Errorf("expected rendered HTML page in response body")
	}
}

func TestAsciiArtHandler_EmptyText_ReturnsOKWithFriendlyMessage(t *testing.T) {
	values := url.Values{"text": {""}, "banner": {"standard"}}
	rec := postForm(t, values)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "forgot to type") {
		t.Errorf("expected friendly empty-input message in response body")
	}
}

func TestAsciiArtHandler_AllValidBanners(t *testing.T) {
	banners := []string{"standard", "shadow", "thinkertoy"}

	for _, banner := range banners {
		t.Run(banner, func(t *testing.T) {
			values := url.Values{"text": {"hi"}, "banner": {banner}}
			rec := postForm(t, values)

			if rec.Code != http.StatusOK {
				t.Errorf("banner %q: expected status %d, got %d", banner, http.StatusOK, rec.Code)
			}
		})
	}
}