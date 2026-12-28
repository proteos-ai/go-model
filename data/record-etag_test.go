package datamodel

import (
	"testing"
	"time"
)

func TestRecordETag_RoundTripsTheStoredVersion(t *testing.T) {
	// Postgres keeps microseconds; the tag must carry all of them, and must
	// read the same whether the record came as a time or as decoded JSON.
	stored := time.Date(2026, 12, 25, 10, 4, 11, 482913000, time.UTC)
	berlin := time.FixedZone("CET", 3600)

	cases := map[string]Record{
		"time":            {"updated_at": stored},
		"time other zone": {"updated_at": stored.In(berlin)},
		"json string":     {"updated_at": "2026-12-25T10:04:11.482913Z"},
		"json offset":     {"updated_at": "2026-12-25T11:04:11.482913+01:00"},
	}
	for name, record := range cases {
		etag, ok := RecordETag(record)
		if !ok {
			t.Fatalf("%s: no ETag", name)
		}
		if etag != `W/"2026-12-25T10:04:11.482913Z"` {
			t.Errorf("%s: ETag = %s", name, etag)
		}
		parsed, err := ParseRecordETag(etag)
		if err != nil {
			t.Fatalf("%s: parse: %v", name, err)
		}
		if !parsed.Equal(stored) {
			t.Errorf("%s: parsed %s, want %s", name, parsed, stored)
		}
	}
}

func TestRecordETag_NeedsAnUpdatedAt(t *testing.T) {
	for name, record := range map[string]Record{
		"missing":  {"id": "r1"},
		"zero":     {"updated_at": time.Time{}},
		"not time": {"updated_at": "yesterday"},
		"number":   {"updated_at": 17},
	} {
		if etag, ok := RecordETag(record); ok {
			t.Errorf("%s: got ETag %s", name, etag)
		}
	}
}

func TestParseRecordETag(t *testing.T) {
	want := time.Date(2026, 12, 25, 10, 4, 11, 482913000, time.UTC)
	for _, etag := range []string{
		`W/"2026-12-25T10:04:11.482913Z"`,
		`"2026-12-25T10:04:11.482913Z"`,
		` W/"2026-12-25T11:04:11.482913+01:00" `,
	} {
		got, err := ParseRecordETag(etag)
		if err != nil {
			t.Errorf("%s: %v", etag, err)
			continue
		}
		if !got.Equal(want) {
			t.Errorf("%s: got %s", etag, got)
		}
	}
	for _, etag := range []string{``, `*`, `2026-12-25T10:04:11.482913Z`, `""`, `"7"`, `W/"abc"`, `"a", "b"`} {
		if _, err := ParseRecordETag(etag); err == nil {
			t.Errorf("%q: parsed, want an error", etag)
		}
	}
}
