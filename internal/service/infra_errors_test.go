package service

import (
	"errors"
	"testing"

	"github.com/JasonMetal/kratos-develop-template/internal/pkg/code"
	pkgerrors "github.com/JasonMetal/kratos-develop-template/internal/pkg/errors"
)

func TestMapKafkaErr(t *testing.T) {
	err := mapKafkaErr(errors.New("broker unavailable"))
	if err == nil {
		t.Fatal("expected error")
	}
	if got := pkgerrors.Code(err); got != code.ErrKafkaPublish {
		t.Fatalf("code=%d, want=%d", got, code.ErrKafkaPublish)
	}
}

func TestMapRabbitMQErr(t *testing.T) {
	err := mapRabbitMQErr(errors.New("channel closed"))
	if err == nil {
		t.Fatal("expected error")
	}
	if got := pkgerrors.Code(err); got != code.ErrRabbitMQPublish {
		t.Fatalf("code=%d, want=%d", got, code.ErrRabbitMQPublish)
	}
}

func TestMapInfraErr_Nil(t *testing.T) {
	if mapKafkaErr(nil) != nil {
		t.Fatal("expected nil")
	}
}
