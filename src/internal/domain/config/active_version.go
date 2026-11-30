package config

import (
	"time"

	"github.com/google/uuid"
)

type ActiveVersion struct {
	Platform  Platform
	BundleID  uuid.UUID
	UpdatedAt time.Time
}
