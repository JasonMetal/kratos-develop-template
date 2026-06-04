package server

import (
	"encoding/json"
	stdhttp "net/http"

	hellopb "github.com/JasonMetal/kratos-develop-template/api/hello/v1"

	kerrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// ResJSON matches gin-develop-template unified response shape.
type ResJSON struct {
	Code    int32       `json:"code"`
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
}

// ResponseEncoder wraps successful payloads as {code:0, data, message}.
func ResponseEncoder(w stdhttp.ResponseWriter, r *stdhttp.Request, v interface{}) error {
	if v == nil {
		v = map[string]interface{}{}
	}
	if data := unwrapResponseData(v); data != nil {
		v = data
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("web-srv", "go")
	return json.NewEncoder(w).Encode(ResJSON{
		Code: 0,
		Data: v,
	})
}

// unwrapResponseData aligns selected handlers with gin-develop-template response shapes.
func unwrapResponseData(v interface{}) interface{} {
	if r, ok := v.(*hellopb.HelloReply); ok && r != nil {
		return r.Message
	}
	return nil
}

// ErrorEncoder maps Kratos errors to gin-style JSON responses.
func ErrorEncoder(w stdhttp.ResponseWriter, r *stdhttp.Request, err error) {
	se := kerrors.FromError(err)
	code := int32(se.Code)
	if code == 0 {
		code = 400
	}
	body := ResJSON{
		Code:    code,
		Message: se.Message,
		Data:    map[string]interface{}{},
	}
	if body.Message == "" {
		body.Message = "服务器繁忙，请稍后再�?
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("web-srv", "go")
	w.WriteHeader(stdhttp.StatusOK)
	_ = json.NewEncoder(w).Encode(body)
}

// RegisterResponseEncoder sets custom encoders on the HTTP server.
func RegisterResponseEncoder(opts *[]http.ServerOption) {
	*opts = append(*opts,
		http.ResponseEncoder(ResponseEncoder),
		http.ErrorEncoder(ErrorEncoder),
	)
}
