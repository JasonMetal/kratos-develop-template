//go:build integration

package integration

import "testing"

// TestIntegrationConfig_Enabled verifies integration profile enables brokers.
func TestIntegrationConfig_Enabled(t *testing.T) {
	data := LoadIntegrationData(t)
	if !data.Kafka.GetEnabled() {
		t.Fatal("kafka.enabled must be true in config/integration")
	}
	if !data.Rabbitmq.GetEnabled() {
		t.Fatal("rabbitmq.enabled must be true in config/integration")
	}
	if len(data.Kafka.Brokers) == 0 {
		t.Fatal("kafka.brokers required")
	}
	if data.Rabbitmq.Url == "" {
		t.Fatal("rabbitmq.url required")
	}
}
