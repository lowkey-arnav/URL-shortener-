package store

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newTestStore(t *testing.T) (*URLStore, sqlmock.Sqlmock, *miniredis.Miniredis) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return NewURLStore(db, rdb), mock, mr
}

func TestGET_CacheHit(t *testing.T) {
	s, _, mr := newTestStore(t)
	mr.Set("url:abc123", "https://example.com")

	url, ok := s.GET(context.Background(), "abc123")
	if !ok || url != "https://example.com" {
		t.Errorf("got (%q, %v), want (https://example.com, true)", url, ok)
	}
}

func TestGET_CacheMiss_FallsBackToDB(t *testing.T) {
	s, mock, _ := newTestStore(t)
	mock.ExpectQuery("SELECT original_url FROM urls").
		WithArgs("abc123").
		WillReturnRows(sqlmock.NewRows([]string{"original_url"}).AddRow("https://example.com"))

	url, ok := s.GET(context.Background(), "abc123")
	if !ok || url != "https://example.com" {
		t.Errorf("got (%q, %v), want (https://example.com, true)", url, ok)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
