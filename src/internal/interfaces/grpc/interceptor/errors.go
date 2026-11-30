package interceptor

import (
	"context"
	"errors"
	"log/slog"

	"github.com/matfagroup/otelkit/logkit"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	domerrors "app-config-service/internal/domain/errors"
)

func UnaryErrors() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		resp, err := handler(ctx, req)
		return resp, mapErrorWithLogging(ctx, info.FullMethod, err)
	}
}

func StreamErrors() grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		return mapErrorWithLogging(ss.Context(), info.FullMethod, handler(srv, ss))
	}
}

func mapErrorWithLogging(ctx context.Context, method string, err error) error {
	if err == nil {
		return nil
	}
	mapped := MapToGRPCStatus(err)
	if st, ok := status.FromError(mapped); ok && st.Code() == codes.Internal {
		if _, alreadyStatus := status.FromError(err); !alreadyStatus {
			logInternalError(ctx, method, err)
		}
	}
	return mapped
}

func logInternalError(ctx context.Context, method string, err error) {
	attrs := []slog.Attr{
		logkit.Component("grpc"),
		slog.String("grpc.full_method", method),
	}
	if reqID := RequestIDFromContext(ctx); reqID != "" {
		attrs = append(attrs, logkit.RequestID(reqID))
	}
	logkit.Error(ctx, "gRPC internal error", err, attrs...)
}

func MapToGRPCStatus(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	}
	if errors.Is(err, context.Canceled) {
		return status.Error(codes.Canceled, "request canceled")
	}

	var verr *domerrors.ValidationError
	if errors.As(err, &verr) && !verr.Empty() {
		st := status.New(codes.InvalidArgument, "validation failed")
		br := &errdetails.BadRequest{
			FieldViolations: make([]*errdetails.BadRequest_FieldViolation, len(verr.Violations)),
		}
		for i, v := range verr.Violations {
			br.FieldViolations[i] = &errdetails.BadRequest_FieldViolation{
				Field:       v.Field,
				Description: v.Description,
			}
		}
		if withDetails, derr := st.WithDetails(br); derr == nil {
			return withDetails.Err()
		}
		return st.Err()
	}

	kind := domerrors.KindOf(err)
	msg := publicMessage(err, kind)
	switch kind {
	case domerrors.KindValidation:
		return status.Error(codes.InvalidArgument, msg)
	case domerrors.KindNotFound:
		return status.Error(codes.NotFound, msg)
	case domerrors.KindPermission:
		return status.Error(codes.PermissionDenied, msg)
	case domerrors.KindPrecondition:
		return status.Error(codes.FailedPrecondition, msg)
	case domerrors.KindConflict:
		return status.Error(codes.AlreadyExists, msg)
	case domerrors.KindUnavailable:
		return status.Error(codes.Unavailable, msg)
	case domerrors.KindUnauthenticated:
		return status.Error(codes.Unauthenticated, msg)
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}

func publicMessage(err error, kind domerrors.Kind) string {
	var domErr *domerrors.Error
	if errors.As(err, &domErr) && domErr.Message != "" {
		return domErr.Message
	}
	switch kind {
	case domerrors.KindValidation:
		return "validation error"
	case domerrors.KindNotFound:
		return "resource not found"
	case domerrors.KindPermission:
		return "permission denied"
	case domerrors.KindPrecondition:
		return "failed precondition"
	case domerrors.KindConflict:
		return "resource conflict"
	case domerrors.KindUnavailable:
		return "service unavailable"
	case domerrors.KindUnauthenticated:
		return "unauthenticated"
	default:
		return "internal server error"
	}
}
