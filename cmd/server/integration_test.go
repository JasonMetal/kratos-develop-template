//go:build integration

package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	pkgotel "github.com/JasonMetal/kratos-develop-template/internal/pkg/otel"
	"github.com/JasonMetal/kratos-develop-template/test/integration"

	"github.com/go-kratos/kratos/v2/log"
)

func TestIntegration_ServerHTTPRoutes(t *testing.T) {
	integration.RequireInfra(t)
	integration.EnsureIntegrationCerts(t)
	bc := integration.LoadIntegrationBootstrap(t)
	if bc.Server == nil || bc.Data == nil {
		t.Fatal("invalid bootstrap")
	}

	logger := log.NewStdLogger(io.Discard)
	app, cleanup, err := initApp(bc.Server, bc.Data, bc.App, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = app.Run() }()

	base := "http://127.0.0.1:8989"
	if err := waitHTTPReady(ctx, base+"/ping", 60*time.Second); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Stop(context.Background()) })

	client := &http.Client{Timeout: 15 * time.Second}

	// /ping (Gin raw string JSON)
	resp, err := client.Get(base + "/ping")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	var ping string
	if err := json.Unmarshal(body, &ping); err != nil || ping == "" {
		t.Fatalf("ping body: %s err=%v", body, err)
	}

	// /test/ with trailing slash (gin AddRouter parity)
	resp, err = client.Get(base + "/test/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	var envelope struct {
		Code int    `json:"code"`
		Data string `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil || envelope.Data != "hello world" {
		t.Fatalf("/test/ response: %s err=%v", body, err)
	}

	// RabbitMQ health via full stack
	resp, err = client.Get(base + "/rabbitmq/health")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rabbitmq health status %d body=%s", resp.StatusCode, body)
	}
}

func waitHTTPReady(ctx context.Context, url string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(deadline) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return context.DeadlineExceeded
}

func TestMain(m *testing.M) {
	if _, err := os.Stat("go.mod"); os.IsNotExist(err) {
		if _, err := os.Stat("../../go.mod"); err == nil {
			_ = os.Chdir("../..")
		}
	}
	if os.Getenv("INTEGRATION_CONF") == "" {
		_ = os.Setenv("INTEGRATION_CONF", "config/integration")
	}
	shutdownOTel := pkgotel.MustSetup("kratos-develop-template-test")
	code := m.Run()
	shutdownOTel()
	os.Exit(code)
}
