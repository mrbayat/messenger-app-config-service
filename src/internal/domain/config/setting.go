package config

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Setting struct {
	ID        uuid.UUID
	BundleID  uuid.UUID
	Platform  Platform
	Config    json.RawMessage
	CreatedAt time.Time
	UpdatedAt time.Time
}
