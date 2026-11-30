package clientconfig

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	clientconfigv1 "app-config-service/gen/proto/clientconfig/v1"
	appclientconfig "app-config-service/internal/application/clientconfig"
	domerr "app-config-service/internal/domain/errors"
)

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

	out, err := h.getActive.Execute(ctx, appclientconfig.GetActiveInput{
		Platform:           req.GetPlatform(),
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
