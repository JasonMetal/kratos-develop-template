//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/JasonMetal/kratos-develop-template/internal/biz"
	"github.com/JasonMetal/kratos-develop-template/internal/data"
)

func TestKafka_SendAndFetchMessages(t *testing.T) {
	RequireInfra(t)
	confData := LoadIntegrationData(t)

	producer, err := data.NewKafkaProducer(confData, nil)
	if err != nil {
		t.Fatalf("NewKafkaProducer: %v", err)
	}
	t.Cleanup(func() { _ = producer.Close() })

	repo := data.NewKafkaRepo(producer)
	uc := biz.NewKafkaUseCase(repo)
	ctx := context.Background()

	topic := "kratos-it-" + uniqueSuffix()
	payload := "integration-test-message-" + uniqueSuffix()

	if err := uc.SendMessage(ctx, topic, payload); err != nil {
		t.Fatalf("SendMessage: %v", err)
	}

	info, err := uc.GetTopicInfo(ctx, topic)
	if err != nil {
		t.Fatalf("GetTopicInfo: %v", err)
	}
	if len(info.Partitions) == 0 {
		t.Fatal("expected at least one partition")
	}
	partition := info.Partitions[0].Partition

	var result *biz.FetchMessagesResult
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		result, err = uc.FetchMessages(ctx, topic, partition, 0, 10, 1)
		if err != nil {
			t.Fatalf("FetchMessages: %v", err)
		}
		for _, m := range result.Messages {
			if strings.Contains(m.Value, payload) {
				return
			}
		}
		time.Sleep(2 * time.Second)
	}
	t.Fatalf("message not found after retries, last fetch count=%d", len(result.Messages))
}

func TestKafka_SendJSON(t *testing.T) {
	RequireInfra(t)
	confData := LoadIntegrationData(t)

	producer, err := data.NewKafkaProducer(confData, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = producer.Close() })

	uc := biz.NewKafkaUseCase(data.NewKafkaRepo(producer))
	topic := "kratos-it-json-" + uniqueSuffix()

	err = uc.SendJSON(context.Background(), topic, map[string]string{
		"event": "integration",
		"id":    uniqueSuffix(),
	})
	if err != nil {
		t.Fatalf("SendJSON: %v", err)
	}
}
