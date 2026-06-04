package data

import (
	"testing"

	"github.com/JasonMetal/kratos-develop-template/internal/conf"
)

func TestNewRabbitMQProducer_Disabled(t *testing.T) {
	p, err := NewRabbitMQProducer(&conf.Data{
		Rabbitmq: &conf.RabbitMQ{Enabled: false},
	})
	if err != nil {
		t.Fatal(err)
	}
	if p != nil {
		t.Fatal("expected nil producer when disabled")
	}
}
