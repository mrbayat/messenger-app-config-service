package config

import (
	"testing"

	domerr "app-config-service/internal/domain/errors"
)

func TestPlatform_Validation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		platform Platform
		valid    bool
		client   bool
	}{
		{PlatformAll, true, false},
		{PlatformAndroid, true, true},
		{PlatformIOS, true, true},
		{PlatformWeb, true, true},
		{PlatformDesktop, true, true},
		{Platform(""), false, false},
		{Platform("mobile"), false, false},
	}

	for _, tc := range cases {
		if got := tc.platform.IsValid(); got != tc.valid {
			t.Fatalf("Platform(%q).IsValid() = %v, want %v", tc.platform, got, tc.valid)
		}
		if got := tc.platform.IsClientPlatform(); got != tc.client {
			t.Fatalf("Platform(%q).IsClientPlatform() = %v, want %v", tc.platform, got, tc.client)
		}
	}
}

func TestParsePlatform(t *testing.T) {
	t.Parallel()

	p, err := ParsePlatform("  Android ")
	if err != nil || p != PlatformAndroid {
		t.Fatalf("ParsePlatform(\"  Android \") = (%q, %v), want (%q, nil)", p, err, PlatformAndroid)
	}

	p, err = ParsePlatform("ALL")
	if err != nil || p != PlatformAll {
		t.Fatalf("ParsePlatform(\"ALL\") = (%q, %v), want (%q, nil)", p, err, PlatformAll)
	}

	_, err = ParsePlatform("tv")
	if err == nil || domerr.KindOf(err) != domerr.KindValidation {
		t.Fatalf("expected validation error for invalid platform, got %v", err)
	}
}

func TestParseClientPlatform(t *testing.T) {
	t.Parallel()

	p, err := ParseClientPlatform("iOS")
	if err != nil || p != PlatformIOS {
		t.Fatalf("ParseClientPlatform(\"iOS\") = (%q, %v), want (%q, nil)", p, err, PlatformIOS)
	}

	_, err = ParseClientPlatform("all")
	if err == nil || domerr.KindOf(err) != domerr.KindValidation {
		t.Fatalf("expected validation error for 'all' client platform, got %v", err)
	}
}

func TestAllClientPlatforms(t *testing.T) {
	t.Parallel()

	platforms := AllClientPlatforms()
	if len(platforms) != 4 {
		t.Fatalf("expected 4 client platforms, got %d", len(platforms))
	}
	for _, p := range platforms {
		if !p.IsClientPlatform() {
			t.Fatalf("platform %q is not a client platform", p)
		}
	}
}

func TestBundleStatusAndETag(t *testing.T) {
	t.Parallel()

	if !StatusDraft.IsValid() || !StatusPublished.IsValid() || !StatusArchived.IsValid() {
		t.Fatalf("expected known bundle statuses to be valid")
	}
	if BundleStatus("unknown").IsValid() {
		t.Fatalf("expected unknown status to be invalid")
	}

	b := &Bundle{Version: 42}
	if got := b.ETag(); got != "\"config-42\"" {
		t.Fatalf("ETag() = %q, want %q", got, "\"config-42\"")
	}

	var nilBundle *Bundle
	if got := nilBundle.ETag(); got != "" {
		t.Fatalf("nil Bundle.ETag() = %q, want empty", got)
	}
}
