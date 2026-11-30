package errors

import (
	stderrors "errors"
	"strings"
	"testing"
)

func TestValidationError(t *testing.T) {
	t.Parallel()

	var nilErr *ValidationError
	if !nilErr.Empty() {
		t.Fatalf("expected nil ValidationError to be empty")
	}
	if nilErr.Err() != nil {
		t.Fatalf("expected nil Err() for nil ValidationError")
	}
	if nilErr.Error() != ErrValidation.Error() {
		t.Fatalf("unexpected Error() for nil ValidationError: %q", nilErr.Error())
	}

	ve := &ValidationError{}
	if !ve.Empty() || ve.Err() != nil {
		t.Fatalf("expected new ValidationError to be empty")
	}

	ve.Add("platform", "must be android or ios")
	ve.Add("version", "is required")

	if ve.Empty() {
		t.Fatalf("expected non-empty ValidationError")
	}
	if ve.Err() != ve {
		t.Fatalf("expected Err() to return self")
	}
	if !stderrors.Is(ve, ErrValidation) {
		t.Fatalf("expected ValidationError to match ErrValidation")
	}
	if KindOf(ve) != KindValidation {
		t.Fatalf("expected KindOf(ValidationError) == KindValidation")
	}

	msg := ve.Error()
	if !strings.Contains(msg, "platform: must be android or ios") || !strings.Contains(msg, "version: is required") {
		t.Fatalf("unexpected formatted message: %q", msg)
	}
}
