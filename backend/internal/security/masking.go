package security

import (
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var (
	// 16-digit Indonesian NIK (contiguous or 4-4-4-4 grouped with space or hyphen).
	nikRegex = regexp.MustCompile(`\b(?:\d{16}|\d{4}(?:[-\s]\d{4}){3})\b`)
	// Standard email address pattern.
	emailRegex = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	// Indonesian phone numbers starting with +62, 628, or 08.
	phoneRegex = regexp.MustCompile(`(?:\(\+62\)|\+62|\b628|\b08)(?:[\s\-]?\d){7,13}\b`)
)

// SanitizeString redacts 16-digit NIKs, email addresses, Indonesian phone numbers (+62/08),
// and any provided canaryNames, returning the sanitized string and total redaction count.
func SanitizeString(s string, canaryNames []string) (string, int) {
	if s == "" {
		return s, 0
	}

	totalRedactions := 0
	out := s

	out, n := replaceAndCount(out, nikRegex, "[REDACTED_NIK]")
	totalRedactions += n

	out, n = replaceAndCount(out, emailRegex, "[REDACTED_EMAIL]")
	totalRedactions += n

	out, n = replaceAndCount(out, phoneRegex, "[REDACTED_PHONE]")
	totalRedactions += n

	for _, name := range normalizeCanaryNames(canaryNames) {
		pattern := buildCanaryRegex(name)
		out, n = replaceAndCount(out, pattern, "[REDACTED_NAME]")
		totalRedactions += n
	}

	return out, totalRedactions
}

// MaskAndValidateJSON marshals v to JSON, redacts all PII and canary names,
// validates that the resulting payload is valid JSON with zero remaining PII matches,
// and returns the clean JSON string.
func MaskAndValidateJSON(v any, canaryNames []string) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}

	cleaned, _ := SanitizeString(string(raw), canaryNames)
	if !json.Valid([]byte(cleaned)) {
		return "", errors.New("hasil masking bukan JSON yang valid")
	}

	if _, remaining := SanitizeString(cleaned, canaryNames); remaining > 0 {
		return "", errors.New("masih terdeteksi sisa PII setelah proses masking")
	}

	return cleaned, nil
}

func replaceAndCount(input string, re *regexp.Regexp, replacement string) (string, int) {
	matches := re.FindAllStringIndex(input, -1)
	if len(matches) == 0 {
		return input, 0
	}
	return re.ReplaceAllString(input, replacement), len(matches)
}

func normalizeCanaryNames(canaryNames []string) []string {
	seen := make(map[string]struct{}, len(canaryNames))
	cleaned := make([]string, 0, len(canaryNames))

	for _, raw := range canaryNames {
		name := strings.TrimSpace(raw)
		if len([]rune(name)) < 2 {
			continue
		}
		key := strings.ToLower(name)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		cleaned = append(cleaned, name)
	}

	// Longest first so full names are redacted before shorter partial tokens.
	sort.Slice(cleaned, func(i, j int) bool {
		if len(cleaned[i]) == len(cleaned[j]) {
			return cleaned[i] < cleaned[j]
		}
		return len(cleaned[i]) > len(cleaned[j])
	})

	return cleaned
}

func buildCanaryRegex(name string) *regexp.Regexp {
	runes := []rune(name)
	prefix := `(?i)`
	if isWordRune(runes[0]) {
		prefix += `\b`
	}
	suffix := ""
	if isWordRune(runes[len(runes)-1]) {
		suffix = `\b`
	}
	return regexp.MustCompile(prefix + regexp.QuoteMeta(name) + suffix)
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}
