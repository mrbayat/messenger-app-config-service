package interceptor

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type fakeServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (f *fakeServerStream) Context() context.Context { return f.ctx }

func TestUnaryAuth(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name              string
		cfg               AuthConfig
		method            string
		ctx               context.Context
		wantCode          codes.Code
		expectHandlerCall bool
	}{
		{
			name:              "health method exempt without metadata",
			cfg:               AuthConfig{APIKey: "secret", ReflectionEnabled: false},
			method:            "/grpc.health.v1.Health/Check",
			ctx:               context.Background(),
			wantCode:          codes.OK,
			expectHandlerCall: true,
		},
		{
			name:              "reflection exempt when enabled",
			cfg:               AuthConfig{APIKey: "secret", ReflectionEnabled: true},
			method:            "/grpc.reflection.v1.ServerReflection/ServerReflectionInfo",
			ctx:               context.Background(),
			wantCode:          codes.OK,
			expectHandlerCall: true,
		},
		{
			name:              "reflection blocked when disabled",
			cfg:               AuthConfig{APIKey: "secret", ReflectionEnabled: false},
			method:            "/grpc.reflection.v1.ServerReflection/ServerReflectionInfo",
			ctx:               context.Background(),
			wantCode:          codes.Unauthenticated,
			expectHandlerCall: false,
		},
		{
			name:              "missing metadata rejected",
			cfg:               AuthConfig{APIKey: "secret"},
			method:            "/appconfig.v1.ConfigService/GetConfig",
			ctx:               context.Background(),
			wantCode:          codes.Unauthenticated,
			expectHandlerCall: false,
		},
		{
			name:              "missing api key rejected",
			cfg:               AuthConfig{APIKey: "secret"},
			method:            "/appconfig.v1.ConfigService/GetConfig",
			ctx:               metadata.NewIncomingContext(context.Background(), metadata.Pairs("other", "val")),
			wantCode:          codes.Unauthenticated,
			expectHandlerCall: false,
		},
		{
			name:              "wrong api key rejected",
			cfg:               AuthConfig{APIKey: "secret"},
			method:            "/appconfig.v1.ConfigService/GetConfig",
			ctx:               metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-api-key", "wrong")),
			wantCode:          codes.Unauthenticated,
			expectHandlerCall: false,
		},
		{
			name:              "valid api key allowed",
			cfg:               AuthConfig{APIKey: "secret"},
			method:            "/appconfig.v1.ConfigService/GetConfig",
			ctx:               metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-api-key", "secret")),
			wantCode:          codes.OK,
			expectHandlerCall: true,
		},
		{
			name:              "unconfigured api key rejected",
			cfg:               AuthConfig{APIKey: ""},
			method:            "/appconfig.v1.ConfigService/GetConfig",
			ctx:               metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-api-key", "secret")),
			wantCode:          codes.Unauthenticated,
			expectHandlerCall: false,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			called := false
			ic := UnaryAuth(tc.cfg)
			_, err := ic(tc.ctx, nil, &grpc.UnaryServerInfo{FullMethod: tc.method}, func(context.Context, any) (any, error) {
				called = true
				return "ok", nil
			})

			if called != tc.expectHandlerCall {
				t.Fatalf("handler called = %v, want %v", called, tc.expectHandlerCall)
			}
			if got := status.Code(err); got != tc.wantCode {
				t.Fatalf("status code = %v, want %v (err=%v)", got, tc.wantCode, err)
			}
		})
	}
}

func TestStreamAuth(t *testing.T) {
	t.Parallel()

	ic := StreamAuth(AuthConfig{APIKey: "secret", ReflectionEnabled: false})

	t.Run("rejects invalid api key", func(t *testing.T) {
		t.Parallel()
		ss := &fakeServerStream{
			ctx: metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-api-key", "bad")),
		}
		err := ic(nil, ss, &grpc.StreamServerInfo{FullMethod: "/appconfig.v1.ConfigService/Watch"}, func(any, grpc.ServerStream) error {
			t.Fatalf("handler should not be called")
			return nil
		})
		if status.Code(err) != codes.Unauthenticated {
			t.Fatalf("got code %v, want Unauthenticated", status.Code(err))
		}
	})

	t.Run("allows valid api key", func(t *testing.T) {
		t.Parallel()
		called := false
		ss := &fakeServerStream{
			ctx: metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-api-key", "secret")),
		}
		err := ic(nil, ss, &grpc.StreamServerInfo{FullMethod: "/appconfig.v1.ConfigService/Watch"}, func(any, grpc.ServerStream) error {
			called = true
			return nil
		})
		if err != nil || !called {
			t.Fatalf("expected handler call without error, called=%v err=%v", called, err)
		}
	})
}
