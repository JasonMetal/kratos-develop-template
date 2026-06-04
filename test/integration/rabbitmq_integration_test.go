//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/JasonMetal/kratos-develop-template/internal/biz"
	"github.com/JasonMetal/kratos-develop-template/internal/data"
)

func TestRabbitMQ_SendPeekAndQueueInfo(t *testing.T) {
	RequireInfra(t)
	confData := LoadIntegrationData(t)

	producer, err := data.NewRabbitMQProducer(confData)
	if err != nil {
		t.Fatalf("NewRabbitMQProducer: %v", err)
	}
	t.Cleanup(func() { _ = producer.Close() })

	repo := data.NewRabbitMQRepo(producer)
	uc := biz.NewRabbitMQUseCase(repo)
	ctx := context.Background()

	queue := "kratos-it-queue-" + uniqueSuffix()
	body := "rabbitmq-integration-" + uniqueSuffix()

	if err := uc.SendMessage(ctx, queue, body); err != nil {
		t.Fatalf("SendMessage: %v", err)
	}

	info, err := uc.GetQueueInfo(ctx, queue)
	if err != nil {
		t.Fatalf("GetQueueInfo: %v", err)
	}
	if info.Messages < 1 {
		t.Fatalf("expected messages in queue, got %d", info.Messages)
	}

	msgs, err := uc.PeekMessages(ctx, queue, 5)
	if err != nil {
		t.Fatalf("PeekMessages: %v", err)
	}
	if len(msgs) == 0 {
		t.Fatal("expected at least one peeked message")
	}
	if !strings.Contains(msgs[0].Body, body) {
		t.Fatalf("unexpected body: %q", msgs[0].Body)
	}

	t.Cleanup(func() {
		_, _ = uc.PurgeQueue(context.Background(), queue)
	})
}

func TestRabbitMQ_SendToExchange(t *testing.T) {
	RequireInfra(t)
	confData := LoadIntegrationData(t)

	producer, err := data.NewRabbitMQProducer(confData)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = producer.Close() })

	uc := biz.NewRabbitMQUseCase(data.NewRabbitMQRepo(producer))
	exchange := "kratos-it-ex-" + uniqueSuffix()

	err = uc.SendToExchange(context.Background(), exchange, "direct", "rk1", "exchange-msg")
	if err != nil {
		t.Fatalf("SendToExchange: %v", err)
	}
}

func TestRabbitMQ_HealthCheck(t *testing.T) {
	RequireInfra(t)
	confData := LoadIntegrationData(t)

	producer, err := data.NewRabbitMQProducer(confData)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = producer.Close() })

	uc := biz.NewRabbitMQUseCase(data.NewRabbitMQRepo(producer))
	if err := uc.HealthCheck(context.Background()); err != nil {
		t.Fatalf("HealthCheck: %v", err)
	}
}
