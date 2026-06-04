package e2e_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JasonMetal/kratos-develop-template/internal/server"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

func TestPingRoute(t *testing.T) {
	srv := khttp.NewServer()
	server.RegisterPing(srv)

	ts := httptest.NewServer(srv)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/ping")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var s string
	if err := json.Unmarshal(body, &s); err != nil {
		t.Fatalf("body %q: %v", body, err)
	}
	want := "Health check for Gin framework:init pong"
	if s != want {
		t.Fatalf("got %q want %q", s, want)
	}
}
