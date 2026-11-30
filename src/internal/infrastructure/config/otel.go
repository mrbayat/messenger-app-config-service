package config

import (
	"os"
	"strings"
)

func NormalizeOTLPEndpoint(endpoint string) (string, bool) {
	endpoint = strings.TrimSpace(endpoint)
	lower := strings.ToLower(endpoint)
	switch {
	case strings.HasPrefix(lower, "https://"):
		return endpoint[len("https://"):], true
	case strings.HasPrefix(lower, "http://"):
		return endpoint[len("http://"):], false
	default:
		return endpoint, false
	}
}

func ClearOTLPProcessEnv() {
	for _, key := range []string{
		"OTEL_EXPORTER_OTLP_ENDPOINT",
		"OTEL_EXPORTER_OTLP_INSECURE",
		"OTEL_EXPORTER_OTLP_HEADERS",
		"OTEL_SERVICE_NAME",
		"OTEL_SERVICE_VERSION",
		"OTEL_SERVICE_NAMESPACE",
		"OTEL_DEPLOYMENT_ENVIRONMENT",
		"OTEL_TRACES_SAMPLER_ARG",
	} {
		_ = os.Unsetenv(key)
	}
}
