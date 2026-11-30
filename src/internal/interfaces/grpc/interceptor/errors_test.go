package interceptor

import (
	"context"
	stderrors "errors"
	"strings"
	"testing"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	domerrors "app-config-service/internal/domain/errors"
)

func TestMapToGRPCStatus_DomainKinds(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		err      error
		wantCode codes.Code
		wantMsg  string
	}{
		{"nil", nil, codes.OK, ""},
		{"validation", domerrors.Validation("invalid key"), codes.InvalidArgument, "invalid key"},
		{"not found", domerrors.NotFound("entry missing"), codes.NotFound, "entry missing"},
		{"permission", domerrors.Permission("forbidden"), codes.PermissionDenied, "forbidden"},
		{"precondition", domerrors.Precondition("stale version"), codes.FailedPrecondition, "stale version"},
		{"conflict", domerrors.Conflict("already exists"), codes.AlreadyExists, "already exists"},
		{"unavailable", domerrors.Unavailable("db down"), codes.Unavailable, "db down"},
		{"unauthenticated", domerrors.Unauthenticated("bad token"), codes.Unauthenticated, "bad token"},
		{"deadline exceeded", context.DeadlineExceeded, codes.DeadlineExceeded, "deadline exceeded"},
		{"canceled", context.Canceled, codes.Canceled, "request canceled"},
		{"already grpc status", status.Error(codes.ResourceExhausted, "rate limited"), codes.ResourceExhausted, "rate limited"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mapped := MapToGRPCStatus(tc.err)
			if tc.err == nil {
				if mapped != nil {
					t.Fatalf("expected nil, got %v", mapped)
				}
				return
			}
			st, ok := status.FromError(mapped)
			if !ok {
				t.Fatalf("expected gRPC status error, got %T", mapped)
			}
			if st.Code() != tc.wantCode {
				t.Fatalf("code = %v, want %v", st.Code(), tc.wantCode)
			}
			if st.Message() != tc.wantMsg {
				t.Fatalf("message = %q, want %q", st.Message(), tc.wantMsg)
			}
		})
	}
}

func TestMapToGRPCStatus_ValidationErrorDetails(t *testing.T) {
	t.Parallel()

	ve := &domerrors.ValidationError{}
	ve.Add("key", "is required")
	ve.Add("platform", "unsupported")

	mapped := MapToGRPCStatus(ve)
	st, ok := status.FromError(mapped)
	if !ok {
		t.Fatalf("expected gRPC status")
	}
	if st.Code() != codes.InvalidArgument {
		t.Fatalf("code = %v, want InvalidArgument", st.Code())
	}

	details := st.Details()
	if len(details) != 1 {
		t.Fatalf("expected 1 detail, got %d", len(details))
	}
	br, ok := details[0].(*errdetails.BadRequest)
	if !ok {
		t.Fatalf("expected *errdetails.BadRequest, got %T", details[0])
	}
	if len(br.FieldViolations) != 2 {
		t.Fatalf("expected 2 field violations, got %d", len(br.FieldViolations))
	}
	if br.FieldViolations[0].Field != "key" || br.FieldViolations[1].Field != "platform" {
		t.Fatalf("unexpected field violations: %+v", br.FieldViolations)
	}
}

func TestMapToGRPCStatus_UnknownErrorDoesNotLeakDetails(t *testing.T) {
	t.Parallel()

	mapped := MapToGRPCStatus(stderrors.New("pq: relation secret_table does not exist"))
	st, ok := status.FromError(mapped)
	if !ok {
		t.Fatalf("expected gRPC status")
	}
	if st.Code() != codes.Internal {
		t.Fatalf("code = %v, want Internal", st.Code())
	}
	if strings.Contains(st.Message(), "secret_table") {
		t.Fatalf("internal error leaked raw details: %q", st.Message())
	}
	if st.Message() != "internal server error" {
		t.Fatalf("message = %q, want %q", st.Message(), "internal server error")
	}
}
