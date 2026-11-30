package interceptor

import (
	"context"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestUnaryRecovery(t *testing.T) {
	t.Parallel()

	t.Run("passes through without panic", func(t *testing.T) {
		t.Parallel()
		resp, err := UnaryRecovery()(
			context.Background(),
			nil,
			&grpc.UnaryServerInfo{FullMethod: "/test/Method"},
			func(context.Context, any) (any, error) { return "ok", nil },
		)
		if err != nil || resp != "ok" {
			t.Fatalf("got (%v, %v), want (\"ok\", nil)", resp, err)
		}
	})

	t.Run("recovers panic as Internal", func(t *testing.T) {
		t.Parallel()
		_, err := UnaryRecovery()(
			context.Background(),
			nil,
			&grpc.UnaryServerInfo{FullMethod: "/test/Panic"},
			func(context.Context, any) (any, error) { panic("boom") },
		)
		if got := status.Code(err); got != codes.Internal {
			t.Fatalf("status.Code(err) = %v, want Internal", got)
		}
	})
}

func TestEnsureRequestID(t *testing.T) {
	t.Parallel()

	t.Run("uses incoming x-request-id header", func(t *testing.T) {
		t.Parallel()
		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-request-id", "  req-custom-1  "))
		outCtx, id := ensureRequestID(ctx)
		if id != "req-custom-1" || RequestIDFromContext(outCtx) != "req-custom-1" {
			t.Fatalf("got id=%q ctxID=%q, want \"req-custom-1\"", id, RequestIDFromContext(outCtx))
		}
	})

	t.Run("generates request id when missing", func(t *testing.T) {
		t.Parallel()
		outCtx, id := ensureRequestID(context.Background())
		if !strings.HasPrefix(id, "req_") || RequestIDFromContext(outCtx) != id {
			t.Fatalf("unexpected generated id=%q ctxID=%q", id, RequestIDFromContext(outCtx))
		}
	})
}
