package service

import (
	"github.com/JasonMetal/kratos-develop-template/internal/pkg/code"
	"github.com/JasonMetal/kratos-develop-template/internal/pkg/errors"
)

// mapInfraErr maps broker/client failures to business error codes.
// Uses the errors.WithCode pattern extracted from operations project.
func mapInfraErr(err error, errCode int) error {
	if err == nil {
		return nil
	}
	return errors.WrapC(err, errCode, "%s", err.Error())
}

// mapKafkaErr wraps Kafka errors with the KafkaPublish error code.
func mapKafkaErr(err error) error {
	return mapInfraErr(err, code.ErrKafkaPublish)
}

// mapRabbitMQErr wraps RabbitMQ errors with the RabbitMQPublish error code.
func mapRabbitMQErr(err error) error {
	return mapInfraErr(err, code.ErrRabbitMQPublish)
}
