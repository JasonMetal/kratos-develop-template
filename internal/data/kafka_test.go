package data

import (
	"io"
	"testing"

	"github.com/JasonMetal/kratos-develop-template/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
)

func TestNewKafkaProducer_Disabled(t *testing.T) {
	p, err := NewKafkaProducer(&conf.Data{
		Kafka: &conf.Kafka{Enabled: false},
	}, log.NewStdLogger(io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	if p != nil {
		t.Fatal("expected nil producer when disabled")
	}
}

func TestKafkaProducer_logPublishError_NilSafe(t *testing.T) {
	var p *KafkaProducer
	p.logPublishError("topic", nil)
}
