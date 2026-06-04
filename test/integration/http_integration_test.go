//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

// TestHTTP_KafkaAndRabbitMQRoutes hits real HTTP handlers (server must be running separately
// or use scripts/integration-test-http.ps1 which starts server with integration config).
func TestHTTP_KafkaAndRabbitMQRoutes(t *testing.T) {
	if os.Getenv("INTEGRATION_HTTP") != "1" {
		t.Skip("set INTEGRATION_HTTP=1 to run HTTP integration tests")
	}
	RequireInfra(t)
	base := osGetenv("INTEGRATION_HTTP_BASE", "http://127.0.0.1:8989")

	client := &http.Client{Timeout: 15 * time.Second}

	// Kafka send-json
	topic := "kratos-http-it-" + uniqueSuffix()
	body, _ := json.Marshal(map[string]string{
		"topic": topic,
		"data":  `{"ping":"integration"}`,
	})
	resp, err := client.Post(base+"/kafka/send-json", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("kafka send-json: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("kafka send-json status %d", resp.StatusCode)
	}

	// RabbitMQ health
	resp, err = client.Get(base + "/rabbitmq/health")
	if err != nil {
		t.Fatalf("rabbitmq health: %v", err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	var envelope struct {
		Code int `json:"code"`
		Data struct {
			Healthy bool `json:"healthy"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &envelope); err != nil {
		t.Fatalf("decode: %v body=%s", err, b)
	}
	if envelope.Code != 0 || !envelope.Data.Healthy {
		t.Fatalf("rabbitmq unhealthy: %s", b)
	}
}

func osGetenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
