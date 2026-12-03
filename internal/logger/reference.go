package logger

import "strings"

// MaskReference formats an opaque payment reference for diagnostic logs.
func MaskReference(ref string) string {
	chars := []rune(strings.TrimSpace(ref))
	switch {
	case len(chars) == 0:
		return ""
	case len(chars) <= 10:
		return "***"
	default:
		return string(chars[:6]) + "..." + string(chars[len(chars)-4:])
	}
}
