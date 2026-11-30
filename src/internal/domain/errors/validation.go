package errors

import (
	"fmt"
	"strings"
)

type FieldViolation struct {
	Field       string
	Description string
}

type ValidationError struct {
	Violations []FieldViolation
}

func (e *ValidationError) Add(field, description string) {
	e.Violations = append(e.Violations, FieldViolation{
		Field:       field,
		Description: description,
	})
}

func (e *ValidationError) Empty() bool {
	return e == nil || len(e.Violations) == 0
}

func (e *ValidationError) Error() string {
	if e.Empty() {
		return ErrValidation.Error()
	}
	parts := make([]string, len(e.Violations))
	for i, v := range e.Violations {
		parts[i] = fmt.Sprintf("%s: %s", v.Field, v.Description)
	}
	return "validation failed: " + strings.Join(parts, "; ")
}

func (e *ValidationError) Is(target error) bool {
	return target == ErrValidation
}

func (e *ValidationError) Err() error {
	if e.Empty() {
		return nil
	}
	return e
}
