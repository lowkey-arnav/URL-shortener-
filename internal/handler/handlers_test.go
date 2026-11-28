package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/arnavkulkarni127-stack/URL-shortener-/internal/models"
)

type fakeStore struct {
	shortenFn func(userID int, ogurl string) (string, error)
}

func (f *fakeStore) ShortenRequest(userID int, ogurl string) (string, error) {
	return f.shortenFn(userID, ogurl)
}
func (f *fakeStore) CreateUser(email, passwordHash string) (int, error) { return 0, nil }
func (f *fakeStore) GetUserByEmail(email string) (int, string, error)   { return 0, "", nil }
func (f *fakeStore) GetUserLinks(userID, limit, offset int) ([]models.URLLinks, error) {
	return nil, nil
}
func (f *fakeStore) DeleteUserLink(ctx context.Context, userID int, shortCode string) error {
	return nil
}
func (f *fakeStore) GET(ctx context.Context, code string) (string, bool) { return "", false }

func TestShortenHandler_Success(t *testing.T) {
	fs := &fakeStore{shortenFn: func(int, string) (string, error) { return "abc123", nil }}
	h := &Handler{store: fs, secret: "x"}

	body, _ := json.Marshal(models.ShortenRequest{URL: "https://example.com"})
	req := httptest.NewRequest("POST", "/api/v1/shorten", bytes.NewReader(body))
	req.Header.Set("X-User-ID", "1")
	rec := httptest.NewRecorder()

	h.ShortenHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var resp models.ShortenResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.ShortCode != "abc123" {
		t.Errorf("code = %q, want abc123", resp.ShortCode)
	}
}
func TestShortenHandler_MissingUserID(t *testing.T) {
	h := &Handler{store: &fakeStore{}, secret: "x"}

	body, _ := json.Marshal(models.ShortenRequest{URL: "https://example.com"})
	req := httptest.NewRequest("POST", "/api/v1/shorten", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	h.ShortenHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestShortenHandler_InvalidURL(t *testing.T) {
	h := &Handler{store: &fakeStore{}, secret: "x"}

	body, _ := json.Marshal(models.ShortenRequest{URL: "not-a-url"})
	req := httptest.NewRequest("POST", "/api/v1/shorten", bytes.NewReader(body))
	req.Header.Set("X-User-ID", "1")
	rec := httptest.NewRecorder()

	h.ShortenHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}
