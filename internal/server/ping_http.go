package server

import (
	"encoding/json"
	"net/http"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

// RegisterPing registers Gin-compatible health check (raw JSON string body, no wrapper).
func RegisterPing(srv *khttp.Server) {
	srv.Route("/").GET("/ping", func(ctx khttp.Context) error {
		w := ctx.Response()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		return json.NewEncoder(w).Encode("Health check for Gin framework:init pong")
	})
}
