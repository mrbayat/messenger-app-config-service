package config

import (
	"time"

	"github.com/google/uuid"
)

type FeatureFlagDefinition struct {
	ID          uuid.UUID
	Title       string
	FlagKey     string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type FeatureFlag struct {
	ID           uuid.UUID
	DefinitionID uuid.UUID
	IsEnabled    bool
	Platforms    []Platform
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type FeatureFlagWithDefinition struct {
	Definition FeatureFlagDefinition
	Flag       FeatureFlag
}
