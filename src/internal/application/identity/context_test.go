package identity

import (
	"context"
	"testing"
)

func TestUserIDContext(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	if id, ok := UserIDFromContext(ctx); ok || id != "" {
		t.Fatalf("expected empty user ID on bare context, got (%q, %v)", id, ok)
	}

	if same := WithUserID(ctx, ""); same != ctx {
		t.Fatalf("expected WithUserID with empty string to return original context")
	}

	withID := WithUserID(ctx, "user-42")
	id, ok := UserIDFromContext(withID)
	if !ok || id != "user-42" {
		t.Fatalf("UserIDFromContext = (%q, %v), want (\"user-42\", true)", id, ok)
	}
}
