package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	hellopb "github.com/JasonMetal/kratos-develop-template/api/hello/v1"

	"github.com/go-kratos/kratos/v2/errors"
)

func TestResponseEncoder(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	if err := ResponseEncoder(rec, req, map[string]string{"message": "hello world"}); err != nil {
		t.Fatal(err)
	}

	var body ResJSON
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Code != 0 {
		t.Fatalf("expected code 0, got %d", body.Code)
	}
}

func TestResponseEncoder_HelloReplyStringData(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	if err := ResponseEncoder(rec, req, &hellopb.HelloReply{Message: "hello world"}); err != nil {
		t.Fatal(err)
	}

	var body ResJSON
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Data != "hello world" {
		t.Fatalf("expected string data %q, got %#v", "hello world", body.Data)
	}
}

func TestErrorEncoder(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	ErrorEncoder(rec, req, errors.BadRequest("TEST", "bad request"))

	var body ResJSON
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Code == 0 {
		t.Fatal("expected non-zero error code")
	}
}
