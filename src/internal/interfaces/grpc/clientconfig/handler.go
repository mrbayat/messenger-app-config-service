package clientconfig

import (
	"context"
	"strings"

	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"

	clientconfigv1 "app-config-service/gen/proto/clientconfig/v1"
	appclientconfig "app-config-service/internal/application/clientconfig"
	domerr "app-config-service/internal/domain/errors"
)

const clientPlatformMetadataKey = "x-client-platform"

type Handler struct {
	clientconfigv1.UnimplementedClientConfigServiceServer
	getActive *appclientconfig.GetActive
}

func NewHandler(getActive *appclientconfig.GetActive) *Handler {
	return &Handler{getActive: getActive}
}

func (h *Handler) GetActiveClientConfig(
	ctx context.Context,
	req *clientconfigv1.GetActiveClientConfigRequest,
) (*clientconfigv1.GetActiveClientConfigResponse, error) {
	if req == nil {
		return nil, domerr.Validation("request is required")
	}

	platform, err := extractClientPlatform(ctx)
	if err != nil {
		return nil, err
	}

	out, err := h.getActive.Execute(ctx, appclientconfig.GetActiveInput{
		Platform:           platform,
		IfNoneMatchVersion: req.GetIfNoneMatchVersion(),
	})
	if err != nil {
		return nil, err
	}

	resp := &clientconfigv1.GetActiveClientConfigResponse{
		NotModified: out.NotModified,
		Etag:        out.ETag,
		Version:     out.Version,
		Platform:    string(out.Platform),
	}
	if !out.NotModified {
		resp.ConfigJson = out.Config
		if !out.PublishedAt.IsZero() {
			resp.PublishedAt = timestamppb.New(out.PublishedAt)
		}
	}
	return resp, nil
}

func extractClientPlatform(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", domerr.Validation("x-client-platform header is required")
	}
	values := md.Get(clientPlatformMetadataKey)
	if len(values) == 0 || strings.TrimSpace(values[0]) == "" {
		return "", domerr.Validation("x-client-platform header is required")
	}
	return values[0], nil
}
