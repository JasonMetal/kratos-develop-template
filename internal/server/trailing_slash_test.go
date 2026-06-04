package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTrailingSlashFilter(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.URL.Path)
	})
	h := trailingSlashFilter(next)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test/", nil)
	h.ServeHTTP(rec, req)
	if rec.Body.String() != "/test" {
		t.Fatalf("got path body %q", rec.Body.String())
	}
}
