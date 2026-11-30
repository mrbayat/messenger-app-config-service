package config

import (
	"fmt"
	"strings"

	domerr "app-config-service/internal/domain/errors"
)

type Platform string

const (
	PlatformAll     Platform = "all"
	PlatformAndroid Platform = "android"
	PlatformIOS     Platform = "ios"
	PlatformWeb     Platform = "web"
	PlatformDesktop Platform = "desktop"
)

func (p Platform) IsValid() bool {
	switch p {
	case PlatformAll, PlatformAndroid, PlatformIOS, PlatformWeb, PlatformDesktop:
		return true
	default:
		return false
	}
}

func (p Platform) IsClientPlatform() bool {
	switch p {
	case PlatformAndroid, PlatformIOS, PlatformWeb, PlatformDesktop:
		return true
	default:
		return false
	}
}

func ParsePlatform(raw string) (Platform, error) {
	p := Platform(strings.ToLower(strings.TrimSpace(raw)))
	if !p.IsValid() {
		return "", domerr.Validation(fmt.Sprintf("invalid platform %q", raw))
	}
	return p, nil
}

func ParseClientPlatform(raw string) (Platform, error) {
	p := Platform(strings.ToLower(strings.TrimSpace(raw)))
	if !p.IsClientPlatform() {
		return "", domerr.Validation(fmt.Sprintf("invalid client platform %q", raw))
	}
	return p, nil
}

func AllClientPlatforms() []Platform {
	return []Platform{
		PlatformAndroid,
		PlatformIOS,
		PlatformWeb,
		PlatformDesktop,
	}
}
