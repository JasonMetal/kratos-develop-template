// Package code defines business error codes for the application.
//
// Extracted from operations/internal/pkg/code
// Adapted for kratos-develop-template
//
// Each module gets a range of 50 codes. HTTP status codes are mapped
// in the biz/errors.go or service layer.
//
// ┌──────────────────────┬──────────┐
// │ Module               │ Range    │
// ├──────────────────────┼──────────┤
// │ Auth                 │ 10001-   │
// │ User                 │ 10101-   │
// │ Kafka                │ 20001-   │
// │ RabbitMQ             │ 30001-   │
// └──────────────────────┴──────────┴
package code

//go:generate go run gen.go

// Common errors (10001-10099)
const (
	// ErrBind - 400: request body bind failed.
	ErrBind int = 10001 + iota
	// ErrValidation - 400: validation failed.
	ErrValidation
	// ErrToken - 401: token invalid.
	ErrToken
	// ErrTokenExpired - 401: token expired.
	ErrTokenExpired
	// ErrAuthFailed - 401: authentication failed.
	ErrAuthFailed
	// ErrPermissionDenied - 403: permission denied.
	ErrPermissionDenied
	// ErrNotFound - 404: resource not found.
	ErrNotFound
	// ErrInternalServer - 500: internal server error.
	ErrInternalServer
	// ErrBadRequest - 400: bad request.
	ErrBadRequest
	// ErrUnauthorized - 401: unauthorized.
	ErrUnauthorized
)

// Auth errors (10001-10050) — alias for readability
const (
	ErrAuthMissing       = ErrToken
	ErrAuthInvalid       = ErrAuthFailed
	ErrAuthExpired       = ErrTokenExpired
	ErrAccessDenied      = ErrPermissionDenied
)

// Kafka errors (20001-20050)
const (
	// ErrKafkaPublish - 500: failed to publish Kafka message.
	ErrKafkaPublish int = 20001 + iota
	// ErrKafkaConsume - 500: failed to consume Kafka message.
	ErrKafkaConsume
)

// RabbitMQ errors (30001-30050)
const (
	// ErrRabbitMQPublish - 500: failed to publish RabbitMQ message.
	ErrRabbitMQPublish int = 30001 + iota
	// ErrRabbitMQConsume - 500: failed to consume RabbitMQ message.
	ErrRabbitMQConsume
)

// ┌─────────────────────────────────────────────────────────────┐
// │ 新增业务错误码：按模块分组，每组 50 个起始值，永不冲突      │
// │ 示例：                                                       │
// │  User 模块:    iota + 10101                                  │
// │  Order 模块:   iota + 10201                                  │
// │  Payment 模块: iota + 10301                                  │
// └─────────────────────────────────────────────────────────────┘
//
// User errors (10101-10150)
// const (
// 	ErrUserNotFound int = iota + 10101
// 	ErrUserAlreadyExist
// 	ErrUserDisabled
// )
