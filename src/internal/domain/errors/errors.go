package errors

import (
	"errors"
	"fmt"
)

type Kind uint8

const (
	KindInternal Kind = iota
	KindValidation
	KindNotFound
	KindPermission
	KindPrecondition
	KindConflict
	KindUnavailable
	KindUnauthenticated
)

var (
	ErrInternal        = errors.New("internal error")
	ErrValidation      = errors.New("validation error")
	ErrNotFound        = errors.New("not found")
	ErrPermission      = errors.New("permission denied")
	ErrPrecondition    = errors.New("failed precondition")
	ErrConflict        = errors.New("conflict")
	ErrUnavailable     = errors.New("service unavailable")
	ErrUnauthenticated = errors.New("unauthenticated")
)

type Error struct {
	Kind    Kind
	Code    string
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" && e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return sentinelFor(e.Kind).Error()
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func (e *Error) Is(target error) bool {
	if e == nil || target == nil {
		return false
	}
	if sentinel := sentinelFor(e.Kind); sentinel != nil && target == sentinel {
		return true
	}
	var other *Error
	if errors.As(target, &other) {
		if other.Kind != e.Kind {
			return false
		}
		return other.Code == "" || other.Code == e.Code
	}
	return false
}

func New(kind Kind, msg string) *Error {
	return &Error{Kind: kind, Message: msg}
}

func NewWithCode(kind Kind, code, msg string) *Error {
	return &Error{Kind: kind, Code: code, Message: msg}
}

func Validation(msg string) *Error      { return New(KindValidation, msg) }
func NotFound(msg string) *Error        { return New(KindNotFound, msg) }
func Permission(msg string) *Error      { return New(KindPermission, msg) }
func Precondition(msg string) *Error    { return New(KindPrecondition, msg) }
func Conflict(msg string) *Error        { return New(KindConflict, msg) }
func Unavailable(msg string) *Error     { return New(KindUnavailable, msg) }
func Unauthenticated(msg string) *Error { return New(KindUnauthenticated, msg) }

func KindOf(err error) Kind {
	if err == nil {
		return KindInternal
	}
	var domErr *Error
	if errors.As(err, &domErr) {
		return domErr.Kind
	}
	switch {
	case errors.Is(err, ErrValidation):
		return KindValidation
	case errors.Is(err, ErrNotFound):
		return KindNotFound
	case errors.Is(err, ErrPermission):
		return KindPermission
	case errors.Is(err, ErrPrecondition):
		return KindPrecondition
	case errors.Is(err, ErrConflict):
		return KindConflict
	case errors.Is(err, ErrUnavailable):
		return KindUnavailable
	case errors.Is(err, ErrUnauthenticated):
		return KindUnauthenticated
	default:
		return KindInternal
	}
}

func sentinelFor(kind Kind) error {
	switch kind {
	case KindValidation:
		return ErrValidation
	case KindNotFound:
		return ErrNotFound
	case KindPermission:
		return ErrPermission
	case KindPrecondition:
		return ErrPrecondition
	case KindConflict:
		return ErrConflict
	case KindUnavailable:
		return ErrUnavailable
	case KindUnauthenticated:
		return ErrUnauthenticated
	default:
		return ErrInternal
	}
}
