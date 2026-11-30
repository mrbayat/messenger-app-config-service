package config

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Revision struct {
	ID             uuid.UUID
	BundleID       uuid.UUID
	RevisionNumber int32
	Config         json.RawMessage
	ChangedBy      *uuid.UUID
	Description    string
	CreatedAt      time.Time
}
