package errors

import (
	stderrors "errors"
	"fmt"
	"testing"
)

func TestError_IsAndUnwrap(t *testing.T) {
	t.Parallel()

	cause := stderrors.New("root cause")
	err := &Error{
		Kind:    KindNotFound,
		Code:    "CONFIG_NOT_FOUND",
		Message: "config missing",
		Err:     cause,
	}

	if !stderrors.Is(err, ErrNotFound) {
		t.Fatalf("expected error to match ErrNotFound")
	}
	if stderrors.Is(err, ErrConflict) {
		t.Fatalf("did not expect error to match ErrConflict")
	}
	if !stderrors.Is(err, cause) {
		t.Fatalf("expected error to unwrap to root cause")
	}
	if !stderrors.Is(err, NewWithCode(KindNotFound, "CONFIG_NOT_FOUND", "other msg")) {
		t.Fatalf("expected error to match same kind and code")
	}
	if !stderrors.Is(err, New(KindNotFound, "any")) {
		t.Fatalf("expected error to match same kind with empty target code")
	}
	if stderrors.Is(err, NewWithCode(KindNotFound, "OTHER_CODE", "other")) {
		t.Fatalf("did not expect error to match different code")
	}
	if got := err.Error(); got != "config missing: root cause" {
		t.Fatalf("unexpected Error() string: %q", got)
	}
}

func TestError_FormattingFallbacks(t *testing.T) {
	t.Parallel()

	var nilErr *Error
	if nilErr.Error() != "" {
		t.Fatalf("expected empty string for nil *Error")
	}
	if nilErr.Unwrap() != nil {
		t.Fatalf("expected nil Unwrap for nil *Error")
	}

	onlyKind := &Error{Kind: KindConflict}
	if onlyKind.Error() != ErrConflict.Error() {
		t.Fatalf("expected sentinel message, got %q", onlyKind.Error())
	}

	onlyCause := &Error{Kind: KindInternal, Err: stderrors.New("boom")}
	if onlyCause.Error() != "boom" {
		t.Fatalf("expected cause message, got %q", onlyCause.Error())
	}
}

func TestKindOfAndConstructors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		err  error
		want Kind
	}{
		{"nil", nil, KindInternal},
		{"validation ctor", Validation("bad"), KindValidation},
		{"not found ctor", NotFound("missing"), KindNotFound},
		{"permission ctor", Permission("denied"), KindPermission},
		{"precondition ctor", Precondition("failed"), KindPrecondition},
		{"conflict ctor", Conflict("dup"), KindConflict},
		{"unavailable ctor", Unavailable("down"), KindUnavailable},
		{"unauthenticated ctor", Unauthenticated("no auth"), KindUnauthenticated},
		{"wrapped sentinel", fmt.Errorf("wrap: %w", ErrNotFound), KindNotFound},
		{"unknown error", stderrors.New("plain"), KindInternal},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := KindOf(tc.err); got != tc.want {
				t.Fatalf("KindOf(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}
