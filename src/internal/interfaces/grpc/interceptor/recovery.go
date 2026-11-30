package interceptor

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/matfagroup/otelkit/logkit"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func UnaryRecovery() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				logkit.Error(ctx, fmt.Sprintf("gRPC unary panic recovered: %s", info.FullMethod),
					fmt.Errorf("%v\n%s", r, debug.Stack()),
					logkit.Component("grpc"),
				)
				err = status.Error(codes.Internal, "internal server error")
			}
		}()
		return handler(ctx, req)
	}
}

func StreamRecovery() grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) (err error) {
		defer func() {
			if r := recover(); r != nil {
				logkit.Error(ss.Context(), fmt.Sprintf("gRPC stream panic recovered: %s", info.FullMethod),
					fmt.Errorf("%v\n%s", r, debug.Stack()),
					logkit.Component("grpc"),
				)
				err = status.Error(codes.Internal, "internal server error")
			}
		}()
		return handler(srv, ss)
	}
}
