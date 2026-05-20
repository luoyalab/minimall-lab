package errors

import (
	"fmt"
	"strings"
)

type CodeError interface {
	Code() int
	Msg() string
	Detail() string
	Error() string
	WithDetail(detail string) CodeError
	Wrap(msg string, kv ...any) CodeError
}

type codeError struct {
	code   int
	msg    string
	detail string
}

func NewCodeError(code int, msg string) CodeError {
	return &codeError{code: code, msg: msg}
}

func (e *codeError) Code() int   { return e.code }
func (e *codeError) Msg() string { return e.msg }

func (e *codeError) Detail() string { return e.detail }

func (e *codeError) Error() string {
	if e.detail != "" {
		return fmt.Sprintf("[%d] %s: %s", e.code, e.msg, e.detail)
	}
	return fmt.Sprintf("[%d] %s", e.code, e.msg)
}

func (e *codeError) WithDetail(detail string) CodeError {
	return &codeError{code: e.code, msg: e.msg, detail: detail}
}

func (e *codeError) Wrap(msg string, kv ...any) CodeError {
	var b strings.Builder
	b.WriteString(msg)
	for i := 0; i+1 < len(kv); i += 2 {
		b.WriteString(fmt.Sprintf(" %v=%v", kv[i], kv[i+1]))
	}
	return e.WithDetail(b.String())
}

func Wrap(err error, code int, msg string) CodeError {
	if err == nil {
		return nil
	}
	if ce, ok := err.(CodeError); ok {
		return ce
	}
	return NewCodeError(code, msg).WithDetail(err.Error())
}
