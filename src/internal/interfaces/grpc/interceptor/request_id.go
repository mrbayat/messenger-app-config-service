package interceptor

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"google.golang.org/grpc/metadata"
)

const (
	requestIDMetadataKey = "x-request-id"
	userIDMetadataKey    = "x-user-id"
)

type requestIDCtxKey struct{}

func RequestIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(requestIDCtxKey{}).(string)
	return v
}

func ensureRequestID(ctx context.Context) (context.Context, string) {
	id := strings.TrimSpace(metadataValue(ctx, requestIDMetadataKey))
	if id == "" {
		id = newRequestID()
	}
	return context.WithValue(ctx, requestIDCtxKey{}, id), id
}

func newRequestID() string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("req_%016x", time.Now().UnixNano())
	}
	return "req_" + hex.EncodeToString(buf[:])
}

func metadataValue(ctx context.Context, key string) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	vals := md.Get(key)
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}
