// Package errors provides error handling primitives with stack traces and error codes.
//
// Extracted from operations/pkg/component-base/errors
// Adapted for kratos-develop-template
//
// Traditional Go error handling loses context as errors bubble up. This package
// adds context (stack traces, error codes) without destroying the original error.
//
// Usage:
//
//   // Create an error with stack trace
//   err := errors.New("something failed")
//
//   // Wrap an error with context
//   err = errors.Wrap(err, "operation failed")
//
//   // Create an error with a business code
//   err = errors.WithCode(code.ErrNotFound, "user not found")
//
//   // Retrieve the original error
//   cause := errors.Cause(err)
//
//   // Format with stack trace
//   fmt.Printf("%+v", err)
package errors

import (
	"fmt"
	"io"
)

// New returns an error with the supplied message and stack trace.
func New(message string) error {
	return &fundamental{msg: message, stack: callers()}
}

// Errorf formats according to a format specifier and returns an error with stack trace.
func Errorf(format string, args ...interface{}) error {
	return &fundamental{msg: fmt.Sprintf(format, args...), stack: callers()}
}

// fundamental is an error that has a message and a stack, but no caller.
type fundamental struct {
	msg   string
	*stack
}

func (f *fundamental) Error() string { return f.msg }

func (f *fundamental) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			io.WriteString(s, f.msg)
			f.stack.Format(s, verb)
			return
		}
		fallthrough
	case 's':
		io.WriteString(s, f.msg)
	case 'q':
		fmt.Fprintf(s, "%q", f.msg)
	}
}

// ─── WithStack ───────────────────────────────────────────────────────────────

// WithStack annotates err with a stack trace at the point WithStack was called.
// If err is nil, WithStack returns nil.
func WithStack(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*withCode); ok {
		return &withCode{err: e.err, code: e.code, cause: err, stack: callers()}
	}
	return &withStack{err, callers()}
}

type withStack struct {
	error
	*stack
}

func (w *withStack) Cause() error { return w.error }

// Unwrap provides compatibility for Go 1.13 error chains.
func (w *withStack) Unwrap() error {
	if e, ok := w.error.(interface{ Unwrap() error }); ok {
		return e.Unwrap()
	}
	return w.error
}

func (w *withStack) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			fmt.Fprintf(s, "%+v", w.Cause())
			w.stack.Format(s, verb)
			return
		}
		fallthrough
	case 's':
		io.WriteString(s, w.Error())
	case 'q':
		fmt.Fprintf(s, "%q", w.Error())
	}
}

// ─── Wrap ────────────────────────────────────────────────────────────────────

// Wrap returns an error annotating err with a stack trace and message.
// If err is nil, Wrap returns nil.
func Wrap(err error, message string) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*withCode); ok {
		return &withCode{err: fmt.Errorf("%s", message), code: e.code, cause: err, stack: callers()}
	}
	return &withStack{&withMessage{cause: err, msg: message}, callers()}
}

// Wrapf returns an error annotating err with a stack trace and format specifier.
func Wrapf(err error, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*withCode); ok {
		return &withCode{err: fmt.Errorf(format, args...), code: e.code, cause: err, stack: callers()}
	}
	return &withStack{&withMessage{cause: err, msg: fmt.Sprintf(format, args...)}, callers()}
}

// WithMessage annotates err with a new message (no stack trace).
func WithMessage(err error, message string) error {
	if err == nil {
		return nil
	}
	return &withMessage{cause: err, msg: message}
}

// WithMessagef annotates err with a format specifier (no stack trace).
func WithMessagef(err error, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}
	return &withMessage{cause: err, msg: fmt.Sprintf(format, args...)}
}

type withMessage struct {
	cause error
	msg   string
}

func (w *withMessage) Error() string { return w.msg }
func (w *withMessage) Cause() error  { return w.cause }
func (w *withMessage) Unwrap() error { return w.cause }

func (w *withMessage) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			fmt.Fprintf(s, "%+v\n", w.Cause())
			io.WriteString(s, w.msg)
			return
		}
		fallthrough
	case 's', 'q':
		io.WriteString(s, w.Error())
	}
}

// ─── WithCode ────────────────────────────────────────────────────────────────
//
// withCode wraps an error with a business error code (from internal/pkg/code).
// This is the key type that bridges our errors package with Kratos's HTTP/gRPC
// error mapping middleware.

type withCode struct {
	err   error
	code  int
	cause error
	*stack
}

// WithCode creates an error with a business code and message.
// Example: errors.WithCode(code.ErrNotFound, "user %d not found", id)
func WithCode(code int, format string, args ...interface{}) error {
	return &withCode{
		err:   fmt.Errorf(format, args...),
		code:  code,
		stack: callers(),
	}
}

// WrapC wraps an existing error with a business code.
// If err is nil, WrapC returns nil.
func WrapC(err error, code int, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}
	return &withCode{
		err:   fmt.Errorf(format, args...),
		code:  code,
		cause: err,
		stack: callers(),
	}
}

// Code returns the business error code.
// Returns 0 if the error (or its cause chain) is not a withCode.
func Code(err error) int {
	if err == nil {
		return 0
	}
	if e, ok := err.(*withCode); ok {
		return e.code
	}
	// Check wrapped cause
	if u, ok := err.(interface{ Unwrap() error }); ok {
		return Code(u.Unwrap())
	}
	if c, ok := err.(interface{ Cause() error }); ok {
		return Code(c.Cause())
	}
	return 0
}

// Error returns the externally-safe error message.
func (w *withCode) Error() string { return fmt.Sprintf("%v", w) }

// Cause returns the underlying cause of the withCode error.
func (w *withCode) Cause() error { return w.cause }

// Unwrap provides compatibility for Go 1.13 error chains.
func (w *withCode) Unwrap() error { return w.cause }

// Code returns the business error code (from internal/pkg/code).
func (w *withCode) Code() int { return w.code }

// ─── Cause ───────────────────────────────────────────────────────────────────

// Cause returns the underlying cause of the error, if possible.
// It recursively unwraps the error chain until it finds an error
// that does not implement the causer interface.
func Cause(err error) error {
	type causer interface{ Cause() error }
	for err != nil {
		cause, ok := err.(causer)
		if !ok {
			break
		}
		if cause.Cause() == nil {
			break
		}
		err = cause.Cause()
	}
	return err
}
