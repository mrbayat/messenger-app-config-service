package config

import "fmt"

func Mask(value string) string {
	return fmt.Sprintf("**** (%d chars)", len(value))
}
