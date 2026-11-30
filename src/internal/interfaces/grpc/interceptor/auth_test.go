package interceptor

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"app-config-service/internal/application/identity"
)

func TestUnaryAuth(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		cfg        AuthConfig
		method     string
		md         metadata.MD
		wantCode   codes.Code
		wantUserID string
	}{
		{
			name:       "valid x-user-id injects user into context",
			cfg:        AuthConfig{},
			method:     "/messenger.appconfig.v1.ClientConfigService/GetActiveClientConfig",
			md:         metadata.Pairs("x-user-id", "user-123"),
			wantCode:   codes.OK,
			wantUserID: "user-123",
		},
		{
			name:       "x-user-id is trimmed",
			cfg:        AuthConfig{},
			method:     "/messenger.appconfig.v1.ClientConfigService/GetActiveClientConfig",
			md:         metadata.Pairs("x-user-id", "  user-456  "),
			wantCode:   codes.OK,
			wantUserID: "user-456",
		},
		{
			name:     "missing metadata rejected",
			cfg:      AuthConfig{},
			method:   "/messenger.appconfig.v1.ClientConfigService/GetActiveClientConfig",
			wantCode: codes.Unauthenticated,
		},
		{
			name:     "missing x-user-id rejected",
			cfg:      AuthConfig{},
			method:   "/messenger.appconfig.v1.ClientConfigService/GetActiveClientConfig",
			md:       metadata.Pairs("other", "val"),
			wantCode: codes.Unauthenticated,
		},
		{
			name:     "empty x-user-id rejected",
			cfg:      AuthConfig{},
			method:   "/messenger.appconfig.v1.ClientConfigService/GetActiveClientConfig",
			md:       metadata.Pairs("x-user-id", "   "),
			wantCode: codes.Unauthenticated,
		},
		{
			name:     "health check exempt",
			cfg:      AuthConfig{},
			method:   "/grpc.health.v1.Health/Check",
			wantCode: codes.OK,
		},
		{
			name:     "reflection exempt when enabled",
			cfg:      AuthConfig{ReflectionEnabled: true},
			method:   "/grpc.reflection.v1.ServerReflection/ServerReflectionInfo",
			wantCode: codes.OK,
		},
		{
			name:     "reflection rejected when disabled",
			cfg:      AuthConfig{ReflectionEnabled: false},
			method:   "/grpc.reflection.v1.ServerReflection/ServerReflectionInfo",
			wantCode: codes.Unauthenticated,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			if tc.md != nil {
				ctx = metadata.NewIncomingContext(ctx, tc.md)
			}

			var gotUserID string
			_, err := UnaryAuth(tc.cfg)(
				ctx,
				nil,
				&grpc.UnaryServerInfo{FullMethod: tc.method},
				func(ctx context.Context, _ any) (any, error) {
					gotUserID, _ = identity.UserIDFromContext(ctx)
					return "ok", nil
				},
			)

			if got := status.Code(err); got != tc.wantCode {
				t.Fatalf("status.Code(err) = %v, want %v (err=%v)", got, tc.wantCode, err)
			}
			if tc.wantCode == codes.OK && gotUserID != tc.wantUserID {
				t.Fatalf("UserIDFromContext = %q, want %q", gotUserID, tc.wantUserID)
			}
		})
	}
}
