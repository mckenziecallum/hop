package server

import (
	"fmt"
	"html/template"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mckenziecallum/hop/db"
)

func setupTestServer(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	if err := db.Open(path); err != nil {
		t.Fatalf("opening test db: %v", err)
	}

	var err error
	templates, err = template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		t.Fatalf("parsing templates: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
		os.Remove(path)
	})
}

func TestRedirectExactMatch(t *testing.T) {
	setupTestServer(t)

	defaultProfile, _ := db.GetDefaultProfile()
	db.CreateLink("travel", "https://travel.example.com", defaultProfile.ID)

	req := httptest.NewRequest(http.MethodGet, "/s/travel", nil)
	w := httptest.NewRecorder()
	handleRedirect(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("expected 302, got %d", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "https://travel.example.com" {
		t.Errorf("expected redirect to travel URL, got %q", loc)
	}
}

func TestRedirectWithParams(t *testing.T) {
	setupTestServer(t)

	defaultProfile, _ := db.GetDefaultProfile()
	db.CreateLink("jira", "https://jira.example.com/browse/{1}", defaultProfile.ID)

	req := httptest.NewRequest(http.MethodGet, "/s/jira+PROJ-123", nil)
	w := httptest.NewRecorder()
	handleRedirect(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("expected 302, got %d", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "https://jira.example.com/browse/PROJ-123" {
		t.Errorf("expected parameterized URL, got %q", loc)
	}
}

func TestRedirectMultipleParams(t *testing.T) {
	setupTestServer(t)

	defaultProfile, _ := db.GetDefaultProfile()
	db.CreateLink("gh", "https://github.com/{1}/{2}", defaultProfile.ID)

	req := httptest.NewRequest(http.MethodGet, "/s/gh+user+repo", nil)
	w := httptest.NewRecorder()
	handleRedirect(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("expected 302, got %d", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "https://github.com/user/repo" {
		t.Errorf("expected multi-param URL, got %q", loc)
	}
}

func TestRedirectNotFound(t *testing.T) {
	setupTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/s/nonexistent", nil)
	w := httptest.NewRecorder()
	handleRedirect(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "nonexistent") {
		t.Error("expected not-found page to contain the keyword")
	}
}

func TestAPICreateAndListLinks(t *testing.T) {
	setupTestServer(t)

	defaultProfile, _ := db.GetDefaultProfile()

	body := strings.NewReader(fmt.Sprintf(`{"keyword":"test","url":"https://test.com","profile_id":%d}`, defaultProfile.ID))
	req := httptest.NewRequest(http.MethodPost, "/api/links", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handleAPILinks(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/links", nil)
	w = httptest.NewRecorder()
	handleAPILinks(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "test") {
		t.Error("expected list to contain 'test' link")
	}
}

func TestAPIDeleteLink(t *testing.T) {
	setupTestServer(t)

	defaultProfile, _ := db.GetDefaultProfile()
	link, _ := db.CreateLink("deleteme", "https://delete.example.com", defaultProfile.ID)

	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/links/%d", link.ID), nil)
	w := httptest.NewRecorder()
	handleAPILink(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	resolved, _ := db.ResolveLink("deleteme")
	if resolved != nil {
		t.Error("expected link to be deleted")
	}
}
