package biz

import (
	"context"
	"time"
)

// RabbitMQMessage represents a RabbitMQ message.
type RabbitMQMessage struct {
	Body          string            `json:"body"`
	ContentType   string            `json:"content_type"`
	RoutingKey    string            `json:"routing_key"`
	Exchange      string            `json:"exchange"`
	DeliveryTag   uint64            `json:"delivery_tag"`
	Redelivered   bool              `json:"redelivered"`
	Timestamp     time.Time         `json:"timestamp"`
	Headers       map[string]string `json:"headers"`
}

// QueueInfo represents RabbitMQ queue information.
type QueueInfo struct {
	Name      string `json:"name"`
	Messages  int    `json:"messages"`
	Consumers int    `json:"consumers"`
}

// RabbitMQRepo is the interface for RabbitMQ operations.
type RabbitMQRepo interface {
	SendMessage(ctx context.Context, queueName, message string) error
	SendToExchange(ctx context.Context, exchange, exchangeType, routingKey, message string) error
	SendJSON(ctx context.Context, queueName string, data interface{}) error
	SendBatch(ctx context.Context, queueName string, messages []string) (int, error)
	HealthCheck(ctx context.Context) error
	DeclareAndGetQueueInfo(ctx context.Context, queueName string) (*QueueInfo, error)
	PeekMessages(ctx context.Context, queueName string, limit int) ([]RabbitMQMessage, error)
	ConsumeMessages(ctx context.Context, queueName string, limit int) ([]RabbitMQMessage, error)
	PurgeQueue(ctx context.Context, queueName string) (int, error)
	DeleteQueue(ctx context.Context, queueName string, ifUnused, ifEmpty bool) (int, error)
}

// RabbitMQUseCase handles business logic for RabbitMQ operations.
type RabbitMQUseCase struct {
	repo RabbitMQRepo
}

// NewRabbitMQUseCase creates a new RabbitMQUseCase.
func NewRabbitMQUseCase(repo RabbitMQRepo) *RabbitMQUseCase {
	return &RabbitMQUseCase{repo: repo}
}

func (uc *RabbitMQUseCase) SendMessage(ctx context.Context, queueName, message string) error {
	return uc.repo.SendMessage(ctx, queueName, message)
}

func (uc *RabbitMQUseCase) SendJSON(ctx context.Context, queueName string, data interface{}) error {
	return uc.repo.SendJSON(ctx, queueName, data)
}

func (uc *RabbitMQUseCase) SendToExchange(ctx context.Context, exchange, exchangeType, routingKey, message string) error {
	return uc.repo.SendToExchange(ctx, exchange, exchangeType, routingKey, message)
}

func (uc *RabbitMQUseCase) SendBatch(ctx context.Context, queueName string, messages []string) (int, error) {
	return uc.repo.SendBatch(ctx, queueName, messages)
}

func (uc *RabbitMQUseCase) HealthCheck(ctx context.Context) error {
	return uc.repo.HealthCheck(ctx)
}

func (uc *RabbitMQUseCase) GetQueueInfo(ctx context.Context, queueName string) (*QueueInfo, error) {
	return uc.repo.DeclareAndGetQueueInfo(ctx, queueName)
}

func (uc *RabbitMQUseCase) PeekMessages(ctx context.Context, queueName string, limit int) ([]RabbitMQMessage, error) {
	return uc.repo.PeekMessages(ctx, queueName, limit)
}

func (uc *RabbitMQUseCase) ConsumeMessages(ctx context.Context, queueName string, limit int) ([]RabbitMQMessage, error) {
	return uc.repo.ConsumeMessages(ctx, queueName, limit)
}

func (uc *RabbitMQUseCase) PurgeQueue(ctx context.Context, queueName string) (int, error) {
	return uc.repo.PurgeQueue(ctx, queueName)
}

func (uc *RabbitMQUseCase) DeleteQueue(ctx context.Context, queueName string, ifUnused, ifEmpty bool) (int, error) {
	return uc.repo.DeleteQueue(ctx, queueName, ifUnused, ifEmpty)
}
