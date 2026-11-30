package interceptor

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"strings"

	"github.com/matfagroup/otelkit/logkit"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	apiKeyMetadataKey       = "x-api-key"
	healthServicePrefix     = "/grpc.health.v1.Health/"
	reflectionServicePrefix = "/grpc.reflection."
)

type AuthConfig struct {
	APIKey            string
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
	if err := validateAPIKey(ctx, cfg.APIKey, method); err != nil {
		return ctx, err
	}
	return ctx, nil
}

func validateAPIKey(ctx context.Context, expectedKey, method string) error {
	if strings.TrimSpace(expectedKey) == "" {
		logAuthFailure(ctx, method, "auth_not_configured")
		return status.Error(codes.Unauthenticated, "API key authentication is not configured")
	}

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		logAuthFailure(ctx, method, "missing_metadata")
		return status.Error(codes.Unauthenticated, "metadata is not provided")
	}

	keys := md.Get(apiKeyMetadataKey)
	if len(keys) == 0 || keys[0] == "" {
		logAuthFailure(ctx, method, "missing_api_key")
		return status.Error(codes.Unauthenticated, "API key is not provided")
	}

	if subtle.ConstantTimeCompare([]byte(keys[0]), []byte(expectedKey)) != 1 {
		logAuthFailure(ctx, method, "invalid_api_key")
		return status.Error(codes.Unauthenticated, "invalid API key")
	}
	return nil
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
