package errtax

import (
	"errors"
	"fmt"
)

var _ error = (*ErrTax)(nil)

type Op string

type Transient bool

type ErrTax struct {
	Code      Code                   `json:"code"`
	Message   string                 `json:"message"`
	Op        string                 `json:"op,omitempty"`
	Err       error                  `json:"-"`
	Meta      map[string]interface{} `json:"meta,omitempty"`
	Transient bool                   `json:"-"`
}

func (e *ErrTax) Error() string {
	if e == nil {
		return "<nil>"
	}

	if e.Op != "" {
		return fmt.Sprint(e.Op, ": ", e.Code, ": ", e.Message)
	}

	return fmt.Sprint(e.Code, ":", e.Message)
}

func (e *ErrTax) Unwrap() error {
	return e.Err
}

func (e *ErrTax) WithMeta(key string, value interface{}) *ErrTax {
	if e.Meta == nil {
		e.Meta = make(map[string]interface{})
	}
	e.Meta[key] = value
	return e
}

func PublicMessage(e *ErrTax) string {
	if e == nil {
		return ""
	}

	return e.Message
}

func New(code Code, msg string) *ErrTax {
	return &ErrTax{Code: code, Message: msg}
}

func IsCode(err error, code Code) bool {
	var et *ErrTax
	if errors.As(err, &et) {
		if et.Code == code {
			return true
		}
	}

	if u := errors.Unwrap(err); u != nil {
		return IsCode(u, code)
	}

	return false
}

func Return(err error) {
	panic(err)
}

func ToErrTax(err error) *ErrTax {
	if err == nil {
		return nil
	}

	var et *ErrTax
	if errors.As(err, &et) {
		return et
	}

	return &ErrTax{Code: INTERNAL_SERVER_ERROR, Message: err.Error(), Err: err}
}

func E(args ...interface{}) *ErrTax {
	var (
		code      Code = INTERNAL_SERVER_ERROR
		msg       string
		op        string
		err       error
		meta      map[string]interface{}
		transient bool
	)

	for _, arg := range args {
		switch v := arg.(type) {
		case Code:
			code = v
		case string:
			if msg == "" {
				msg = v
			} else {
				if op == "" {
					op = v
				} else {
					msg += " " + v
				}
			}
		case error:
			err = v
		case map[string]interface{}:
			if meta == nil {
				meta = map[string]interface{}{}
			}

			for key, value := range v {
				meta[key] = value
			}
		case Op:
			op = string(v)
		case Transient:
			transient = bool(v)
		}
	}

	if msg == "" {
		msg = string(code)
	}

	return &ErrTax{
		Code:      code,
		Message:   msg,
		Op:        op,
		Err:       err,
		Meta:      meta,
		Transient: transient,
	}
}
