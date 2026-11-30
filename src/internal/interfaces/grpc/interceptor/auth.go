package interceptor

import (
	"context"
	"log/slog"
	"strings"

	"github.com/matfagroup/otelkit/logkit"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"app-config-service/internal/application/identity"
)

const (
	healthServicePrefix     = "/grpc.health.v1.Health/"
	reflectionServicePrefix = "/grpc.reflection."
)

type AuthConfig struct {
	ReflectionEnabled bool
}

func UnaryAuth(cfg AuthConfig) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		ctx, err := authenticate(ctx, cfg, info.FullMethod)
		if err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}

func StreamAuth(cfg AuthConfig) grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		ctx, err := authenticate(ss.Context(), cfg, info.FullMethod)
		if err != nil {
			return err
		}
		return handler(srv, &wrappedServerStream{ServerStream: ss, ctx: ctx})
	}
}

func authenticate(ctx context.Context, cfg AuthConfig, method string) (context.Context, error) {
	if isExemptMethod(method, cfg.ReflectionEnabled) {
		return ctx, nil
	}
	userID, err := extractUserID(ctx, method)
	if err != nil {
		return ctx, err
	}
	return identity.WithUserID(ctx, userID), nil
}

func extractUserID(ctx context.Context, method string) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		logAuthFailure(ctx, method, "missing_metadata")
		return "", status.Error(codes.Unauthenticated, "metadata is not provided")
	}

	values := md.Get(userIDMetadataKey)
	if len(values) == 0 {
		logAuthFailure(ctx, method, "missing_user_id")
		return "", status.Error(codes.Unauthenticated, "user id is not provided")
	}

	userID := strings.TrimSpace(values[0])
	if userID == "" {
		logAuthFailure(ctx, method, "empty_user_id")
		return "", status.Error(codes.Unauthenticated, "user id is empty")
	}
	return userID, nil
}

func isExemptMethod(method string, reflectionEnabled bool) bool {
	if isHealthMethod(method) {
		return true
	}
	return reflectionEnabled && strings.HasPrefix(method, reflectionServicePrefix)
}

func isHealthMethod(method string) bool {
	return strings.HasPrefix(method, healthServicePrefix)
}

func logAuthFailure(ctx context.Context, method, reason string) {
	slog.WarnContext(ctx, "gRPC authentication failed",
		slog.String("grpc.full_method", method),
		slog.String("reason", reason),
		logkit.Component("grpc"),
	)
}
