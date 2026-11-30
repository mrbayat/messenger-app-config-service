package clientconfig

import (
	"encoding/json"
	"time"

	"app-config-service/internal/domain/config"
)

type GetActiveInput struct {
	Platform           string
	IfNoneMatchVersion int64
}

type GetActiveOutput struct {
	NotModified bool
	ETag        string
	Version     int64
	Platform    config.Platform
	PublishedAt time.Time
	Config      json.RawMessage
}
