package redis

import "strings"

const keyPrefix = "appcfg:"

func Key(parts ...string) string {
	return keyPrefix + strings.Join(parts, ":")
}
