package datamodel

import (
	"fmt"
	"strings"
	"time"
)

// RecordETag returns the ETag that names the version of a record the caller
// holds. Data-service sends it as the ETag header of a single-record response
// and accepts it back in If-Match on PATCH, which then writes only while the
// record is still that version (412 record_precondition_failed otherwise).
//
// The tag is built from updated_at, which every record carries, so a record
// from a list, a hook envelope or an event yields its tag without a response
// header. Treat the value as opaque: build it here, never by hand.
//
// It is a weak tag (W/"…"): it names the stored version, not the bytes of one
// response, and two callers may be shown different attributes of that version.
//
// ok is false when the record has no usable updated_at.
func RecordETag(record Record) (etag string, ok bool) {
	var updatedAt time.Time
	switch value := record["updated_at"].(type) {
	case time.Time:
		updatedAt = value
	case string:
		parsed, err := time.Parse(time.RFC3339Nano, value)
		if err != nil {
			return "", false
		}
		updatedAt = parsed
	default:
		return "", false
	}
	if updatedAt.IsZero() {
		return "", false
	}
	return `W/"` + updatedAt.UTC().Format(time.RFC3339Nano) + `"`, true
}

// ParseRecordETag reads a tag RecordETag built back into the updated_at it
// names. The weak marker is optional, so a client that drops it still matches.
func ParseRecordETag(etag string) (time.Time, error) {
	value := strings.TrimPrefix(strings.TrimSpace(etag), "W/")
	if len(value) < 2 || !strings.HasPrefix(value, `"`) || !strings.HasSuffix(value, `"`) {
		return time.Time{}, fmt.Errorf("record ETag %q is not a quoted entity tag", etag)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, value[1:len(value)-1])
	if err != nil {
		return time.Time{}, fmt.Errorf("record ETag %q does not name a record version", etag)
	}
	return updatedAt, nil
}
