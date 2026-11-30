package config

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type BundleStatus string

const (
	StatusDraft     BundleStatus = "draft"
	StatusPublished BundleStatus = "published"
	StatusArchived  BundleStatus = "archived"
)

func (s BundleStatus) IsValid() bool {
	switch s {
	case StatusDraft, StatusPublished, StatusArchived:
		return true
	default:
		return false
	}
}

type Bundle struct {
	ID             uuid.UUID
	Version        int64
	Platform       *Platform
	SourceBundleID *uuid.UUID
	Config         json.RawMessage
	Status         BundleStatus
	Description    string
	LockVersion    int32
	CreatedBy      *uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
	PublishedAt    *time.Time
}

func (b *Bundle) ETag() string {
	if b == nil {
		return ""
	}
	return fmt.Sprintf("\"config-%d\"", b.Version)
}
