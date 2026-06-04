package data

import (
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// QueueMessage is a RabbitMQ message payload for query APIs.
type QueueMessage struct {
	Body          string
	ContentType   string
	DeliveryMode  uint8
	Priority      uint8
	CorrelationID string
	ReplyTo       string
	Expiration    string
	MessageID     string
	Timestamp     time.Time
	Type          string
	UserID        string
	AppID         string
	Headers       map[string]string
	DeliveryTag   uint64
	Redelivered   bool
	Exchange      string
	RoutingKey    string
}

// QueueStats holds passive queue inspection result.
type QueueStats struct {
	Name      string
	Messages  int
	Consumers int
}

func (p *RabbitMQProducer) requireChannel() error {
	if p == nil || p.channel == nil {
		return errInfraDisabled
	}
	return nil
}

// PublishToQueue declares queue (if needed) and publishes directly to it.
func (p *RabbitMQProducer) PublishToQueue(queueName string, body []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.requireChannel(); err != nil {
		return err
	}
	if _, err := p.channel.QueueDeclare(queueName, p.durable, false, false, false, nil); err != nil {
		return fmt.Errorf("declare queue: %w", err)
	}
	return p.channel.Publish("", queueName, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "text/plain",
		Body:         body,
	})
}

// DeclareAndGetQueueInfo declares queue and returns stats.
func (p *RabbitMQProducer) DeclareAndGetQueueInfo(queueName string) (*QueueStats, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.requireChannel(); err != nil {
		return nil, err
	}
	q, err := p.channel.QueueDeclare(queueName, p.durable, false, false, false, nil)
	if err != nil {
		return nil, fmt.Errorf("declare queue: %w", err)
	}
	return &QueueStats{Name: q.Name, Messages: q.Messages, Consumers: q.Consumers}, nil
}

// GetQueueInfo inspects an existing queue.
func (p *RabbitMQProducer) GetQueueInfo(queueName string) (*QueueStats, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.requireChannel(); err != nil {
		return nil, err
	}
	q, err := p.channel.QueueInspect(queueName)
	if err != nil {
		return nil, fmt.Errorf("inspect queue: %w", err)
	}
	return &QueueStats{Name: q.Name, Messages: q.Messages, Consumers: q.Consumers}, nil
}

// PeekMessages reads messages and requeues them (non-destructive).
func (p *RabbitMQProducer) PeekMessages(queueName string, count int) ([]QueueMessage, error) {
	if count <= 0 || count > 100 {
		return nil, fmt.Errorf("count must be between 1 and 100")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.requireChannel(); err != nil {
		return nil, err
	}

	var messages []QueueMessage
	for i := 0; i < count; i++ {
		delivery, ok, err := p.channel.Get(queueName, false)
		if err != nil {
			return messages, fmt.Errorf("get message: %w", err)
		}
		if !ok {
			break
		}
		messages = append(messages, deliveryToQueueMessage(delivery))
		if err := p.channel.Nack(delivery.DeliveryTag, false, true); err != nil {
			return messages, fmt.Errorf("nack message: %w", err)
		}
	}
	return messages, nil
}

// ConsumeMessages reads and acknowledges messages (destructive).
func (p *RabbitMQProducer) ConsumeMessages(queueName string, count int) ([]QueueMessage, error) {
	if count <= 0 || count > 100 {
		return nil, fmt.Errorf("count must be between 1 and 100")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.requireChannel(); err != nil {
		return nil, err
	}

	var messages []QueueMessage
	for i := 0; i < count; i++ {
		delivery, ok, err := p.channel.Get(queueName, true)
		if err != nil {
			return messages, fmt.Errorf("get message: %w", err)
		}
		if !ok {
			break
		}
		messages = append(messages, deliveryToQueueMessage(delivery))
	}
	return messages, nil
}

// PurgeQueue removes all messages from a queue.
func (p *RabbitMQProducer) PurgeQueue(queueName string) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.requireChannel(); err != nil {
		return 0, err
	}
	n, err := p.channel.QueuePurge(queueName, false)
	if err != nil {
		return 0, fmt.Errorf("purge queue: %w", err)
	}
	return n, nil
}

// DeleteQueue deletes a queue.
func (p *RabbitMQProducer) DeleteQueue(queueName string, ifUnused, ifEmpty bool) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.requireChannel(); err != nil {
		return 0, err
	}
	n, err := p.channel.QueueDelete(queueName, ifUnused, ifEmpty, false)
	if err != nil {
		return 0, fmt.Errorf("delete queue: %w", err)
	}
	return n, nil
}

func deliveryToQueueMessage(delivery amqp.Delivery) QueueMessage {
	headers := make(map[string]string)
	for k, v := range delivery.Headers {
		headers[k] = fmt.Sprintf("%v", v)
	}
	return QueueMessage{
		Body:          string(delivery.Body),
		ContentType:   delivery.ContentType,
		DeliveryMode:  delivery.DeliveryMode,
		Priority:      delivery.Priority,
		CorrelationID: delivery.CorrelationId,
		ReplyTo:       delivery.ReplyTo,
		Expiration:    delivery.Expiration,
		MessageID:     delivery.MessageId,
		Timestamp:     delivery.Timestamp,
		Type:          delivery.Type,
		UserID:        delivery.UserId,
		AppID:         delivery.AppId,
		Headers:       headers,
		DeliveryTag:   delivery.DeliveryTag,
		Redelivered:   delivery.Redelivered,
		Exchange:      delivery.Exchange,
		RoutingKey:    delivery.RoutingKey,
	}
}
