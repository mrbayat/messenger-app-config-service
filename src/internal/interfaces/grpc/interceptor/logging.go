package interceptor

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/matfagroup/otelkit/logkit"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func UnaryLogging() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		ctx, reqID := ensureRequestID(ctx)
		_ = grpc.SetHeader(ctx, metadata.Pairs(requestIDMetadataKey, reqID))

		svc, method := splitFullMethod(info.FullMethod)
		start := time.Now()

		resp, err := handler(ctx, req)
		logCall(ctx, reqID, svc, method, time.Since(start), err, isHealthMethod(info.FullMethod))
		return resp, err
	}
}

func StreamLogging() grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		ctx, reqID := ensureRequestID(ss.Context())
		_ = ss.SetHeader(metadata.Pairs(requestIDMetadataKey, reqID))

		svc, method := splitFullMethod(info.FullMethod)
		start := time.Now()

		err := handler(srv, &wrappedServerStream{ServerStream: ss, ctx: ctx})
		logCall(ctx, reqID, svc, method, time.Since(start), err, isHealthMethod(info.FullMethod))
		return err
	}
}

func logCall(ctx context.Context, reqID, svc, method string, elapsed time.Duration, err error, health bool) {
	dur := elapsed.Milliseconds()
	st, _ := status.FromError(err)
	code := st.Code()

	attrs := []slog.Attr{
		logkit.Component("grpc"),
		logkit.RequestID(reqID),
		slog.String("grpc.service", svc),
		slog.String("grpc.method", method),
		slog.String("grpc.code", code.String()),
		slog.Int64("duration_ms", dur),
	}
	if uid := metadataValue(ctx, userIDMetadataKey); uid != "" {
		attrs = append(attrs, logkit.UserID(uid))
	}

	anyAttrs := make([]any, len(attrs))
	for i := range attrs {
		anyAttrs[i] = attrs[i]
	}

	if health {
		if err != nil {
			slog.WarnContext(ctx, fmt.Sprintf("gRPC health check failed: %s.%s (%dms)", svc, method, dur), anyAttrs...)
		}
		return
	}

	switch {
	case err == nil || code == codes.OK:
		slog.InfoContext(ctx, fmt.Sprintf("gRPC call completed: %s.%s %s (%dms)", svc, method, code, dur), anyAttrs...)
	case isClientCode(code):
		slog.WarnContext(ctx, fmt.Sprintf("gRPC call rejected: %s.%s %s (%dms)", svc, method, code, dur), anyAttrs...)
	default:
		logkit.Error(ctx, fmt.Sprintf("gRPC call failed: %s.%s %s (%dms)", svc, method, code, dur), err, attrs...)
	}
}

func isClientCode(code codes.Code) bool {
	switch code {
	case codes.InvalidArgument,
		codes.NotFound,
		codes.AlreadyExists,
		codes.PermissionDenied,
		codes.FailedPrecondition,
		codes.Aborted,
		codes.Unauthenticated,
		codes.Canceled,
		codes.ResourceExhausted:
		return true
	default:
		return false
	}
}

type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedServerStream) Context() context.Context { return w.ctx }

func splitFullMethod(full string) (string, string) {
	full = strings.TrimPrefix(full, "/")
	if idx := strings.Index(full, "/"); idx >= 0 {
		return full[:idx], full[idx+1:]
	}
	return "", full
}
