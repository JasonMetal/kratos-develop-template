package data

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/JasonMetal/kratos-develop-template/internal/biz"
)

type rabbitmqRepo struct {
	producer *RabbitMQProducer
}

func NewRabbitMQRepo(producer *RabbitMQProducer) biz.RabbitMQRepo {
	return &rabbitmqRepo{producer: producer}
}

func (r *rabbitmqRepo) SendMessage(ctx context.Context, queueName, message string) error {
	if r.producer == nil {
		return errInfraDisabled
	}
	return r.producer.PublishToQueue(queueName, []byte(message))
}

func (r *rabbitmqRepo) SendToExchange(ctx context.Context, exchange, exchangeType, routingKey, message string) error {
	if r.producer == nil {
		return errInfraDisabled
	}
	return r.producer.PublishToNamedExchange(exchange, exchangeType, routingKey, []byte(message))
}

func (r *rabbitmqRepo) SendJSON(ctx context.Context, queueName string, data interface{}) error {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if r.producer == nil {
		return errInfraDisabled
	}
	return r.producer.PublishToQueue(queueName, jsonBytes)
}

func (r *rabbitmqRepo) SendBatch(ctx context.Context, queueName string, messages []string) (int, error) {
	sent := 0
	for i, msg := range messages {
		if err := r.SendMessage(ctx, queueName, msg); err != nil {
			return sent, fmt.Errorf("message %d: %w", i, err)
		}
		sent++
	}
	return sent, nil
}

func (r *rabbitmqRepo) HealthCheck(ctx context.Context) error {
	if r.producer == nil {
		return errInfraDisabled
	}
	return r.producer.requireChannel()
}

func (r *rabbitmqRepo) DeclareAndGetQueueInfo(ctx context.Context, queueName string) (*biz.QueueInfo, error) {
	if r.producer == nil {
		return nil, errInfraDisabled
	}
	info, err := r.producer.DeclareAndGetQueueInfo(queueName)
	if err != nil {
		return nil, err
	}
	return &biz.QueueInfo{Name: info.Name, Messages: info.Messages, Consumers: info.Consumers}, nil
}

func (r *rabbitmqRepo) PeekMessages(ctx context.Context, queueName string, limit int) ([]biz.RabbitMQMessage, error) {
	if r.producer == nil {
		return nil, errInfraDisabled
	}
	msgs, err := r.producer.PeekMessages(queueName, limit)
	if err != nil {
		return nil, err
	}
	return toBizMessages(msgs), nil
}

func (r *rabbitmqRepo) ConsumeMessages(ctx context.Context, queueName string, limit int) ([]biz.RabbitMQMessage, error) {
	if r.producer == nil {
		return nil, errInfraDisabled
	}
	msgs, err := r.producer.ConsumeMessages(queueName, limit)
	if err != nil {
		return nil, err
	}
	return toBizMessages(msgs), nil
}

func (r *rabbitmqRepo) PurgeQueue(ctx context.Context, queueName string) (int, error) {
	if r.producer == nil {
		return 0, errInfraDisabled
	}
	return r.producer.PurgeQueue(queueName)
}

func (r *rabbitmqRepo) DeleteQueue(ctx context.Context, queueName string, ifUnused, ifEmpty bool) (int, error) {
	if r.producer == nil {
		return 0, errInfraDisabled
	}
	return r.producer.DeleteQueue(queueName, ifUnused, ifEmpty)
}

func toBizMessages(msgs []QueueMessage) []biz.RabbitMQMessage {
	out := make([]biz.RabbitMQMessage, len(msgs))
	for i, m := range msgs {
		out[i] = biz.RabbitMQMessage{
			Body:        m.Body,
			ContentType: m.ContentType,
			RoutingKey:  m.RoutingKey,
			Exchange:    m.Exchange,
			DeliveryTag: m.DeliveryTag,
			Redelivered: m.Redelivered,
			Timestamp:   m.Timestamp,
			Headers:     m.Headers,
		}
	}
	return out
}
