package biz

import (
	"github.com/JasonMetal/kratos-develop-template/internal/pkg/code"
	"github.com/JasonMetal/kratos-develop-template/internal/pkg/errors"
)

// Business error codes.
// Uses the errors.WithCode pattern extracted from operations project:
// - Wraps errors with stack traces for debugging (%+v prints full stack)
// - Associates business codes from internal/pkg/code for HTTP/gRPC mapping
// - Supports Go 1.13 error chains (Unwrap / Cause)
var (
	ErrBadRequest     = errors.WithCode(code.ErrBadRequest, "invalid request")
	ErrUnauthorized   = errors.WithCode(code.ErrUnauthorized, "unauthorized access")
	ErrNotFound       = errors.WithCode(code.ErrNotFound, "resource not found")
	ErrInternalServer = errors.WithCode(code.ErrInternalServer, "internal server error")

	ErrAuthFailed      = errors.WithCode(code.ErrAuthFailed, "authentication failed")
	ErrKafkaPublish    = errors.WithCode(code.ErrKafkaPublish, "failed to publish message")
	ErrRabbitMQPublish = errors.WithCode(code.ErrRabbitMQPublish, "failed to publish message")
)
