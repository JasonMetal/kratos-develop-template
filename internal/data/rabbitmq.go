package data

import (
	"log"
	"sync"

	"github.com/JasonMetal/kratos-develop-template/internal/conf"

	amqp "github.com/rabbitmq/amqp091-go"
)

// RabbitMQProducer manages the RabbitMQ connection and publishing.
type RabbitMQProducer struct {
	url          string
	exchange     string
	exchangeType string
	routingKey   string
	durable      bool
	conn         *amqp.Connection
	channel      *amqp.Channel
	mu           sync.Mutex
}

// NewRabbitMQProducer creates a new RabbitMQ producer.
func NewRabbitMQProducer(c *conf.Data) (*RabbitMQProducer, error) {
	rc := c.Rabbitmq
	if rc == nil || !rc.Enabled {
		log.Println("[data/rabbitmq] skipped (enabled=false)")
		return nil, nil
	}

	log.Printf("[data/rabbitmq] connecting to rabbitmq: %s (exchange=%s, type=%s)",
		rc.Url, rc.Exchange, rc.ExchangeType)

	conn, err := amqp.Dial(rc.Url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	// Declare exchange
	if err := ch.ExchangeDeclare(
		rc.Exchange,     // name
		rc.ExchangeType, // type
		rc.Durable,      // durable
		false,           // auto-deleted
		false,           // internal
		false,           // no-wait
		nil,             // arguments
	); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	log.Printf("[data/rabbitmq] rabbitmq connected (exchange=%s, routing_key=%s)", rc.Exchange, rc.RoutingKey)

	return &RabbitMQProducer{
		url:          rc.Url,
		exchange:     rc.Exchange,
		exchangeType: rc.ExchangeType,
		routingKey:   rc.RoutingKey,
		durable:      rc.Durable,
		conn:         conn,
		channel:      ch,
	}, nil
}

// PublishToNamedExchange publishes to a specific exchange and routing key.
func (p *RabbitMQProducer) PublishToNamedExchange(exchange, exchangeType, routingKey string, message []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.requireChannel(); err != nil {
		return err
	}
	if exchange != "" && exchange != p.exchange {
		if err := p.channel.ExchangeDeclare(exchange, exchangeType, p.durable, false, false, false, nil); err != nil {
			return err
		}
	}
	key := routingKey
	if key == "" {
		key = p.routingKey
	}
	ex := exchange
	if ex == "" {
		ex = p.exchange
	}
	return p.channel.Publish(ex, key, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "application/json",
		Body:         message,
	})
}

// Publish publishes a message to the default exchange.
func (p *RabbitMQProducer) Publish(message []byte, routingKey ...string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	key := p.routingKey
	if len(routingKey) > 0 {
		key = routingKey[0]
	}

	return p.channel.Publish(
		p.exchange, // exchange
		key,        // routing key
		false,      // mandatory
		false,      // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         message,
		},
	)
}

// PublishWithOptions publishes a message with custom publishing options.
func (p *RabbitMQProducer) PublishWithOptions(message []byte, routingKey string, opts amqp.Publishing) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.channel.Publish(
		p.exchange,
		routingKey,
		false,
		false,
		opts,
	)
}

// Close closes the RabbitMQ connection.
func (p *RabbitMQProducer) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.channel != nil {
		p.channel.Close()
		p.channel = nil
	}
	if p.conn != nil {
		p.conn.Close()
		p.conn = nil
	}

	log.Println("[data/rabbitmq] rabbitmq connection closed")
	return nil
}
