package middleware

import (
	"context"

	"github.com/go-kratos/kratos/v2/middleware"
)

// ParseUserInfo is a no-op placeholder matching gin-develop-template auth middleware.
func ParseUserInfo() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			return handler(ctx, req)
		}
	}
}

// CheckUserAuth is a no-op placeholder matching gin-develop-template user middleware.
func CheckUserAuth() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			return handler(ctx, req)
		}
	}
}
