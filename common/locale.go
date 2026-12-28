package common

import (
	"fmt"
	"strings"

	"golang.org/x/text/language"
)

// maxLocaleLength is how long a locale may be: the width of the columns that
// hold one, and what RFC 5646 tells software to have room for.
const maxLocaleLength = 35

// NormalizeLocale validates a BCP-47 language tag (with optional script and
// region: "de", "de-CH", "pt-BR", "zh-Hant") and returns its canonical casing
// ("DE-de" → "de-DE"); "" stays "". Underscore separators (Java/POSIX
// "de_DE") are accepted and canonicalized to hyphens. Pure.
func NormalizeLocale(raw string) (string, error) {
	trimmed := strings.ReplaceAll(strings.TrimSpace(raw), "_", "-")
	if trimmed == "" {
		return "", nil
	}
	// Strict parsing rejects malformed tags outright; the value must also
	// carry an explicit language subtag — "und", "und-DE" and private-use
	// tags like "x-klingon" parse but name no language. Raw() reads the
	// subtag as written (Base() would infer one from the region).
	tag, err := language.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("locale %q is not a BCP-47 language tag", raw)
	}
	base, _, _ := tag.Raw()
	if base.String() == "und" {
		return "", fmt.Errorf("locale %q carries no language", raw)
	}
	normalized := tag.String()
	if len(normalized) > maxLocaleLength {
		return "", fmt.Errorf("locale %q is longer than %d characters", raw, maxLocaleLength)
	}
	return normalized, nil
}
