// Package mapping holds conversion helpers used by goverter-generated mappers.
package mapping

import "time"

// PointerString dereferences value, using "" for a nil pointer.
func PointerString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// StringPointer returns nil for an empty string, otherwise a pointer to it.
func StringPointer(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// TimeRFC3339 formats t in UTC as an RFC3339 timestamp.
func TimeRFC3339(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}
