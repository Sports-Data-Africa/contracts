package b2b

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// PublicBrandProvider is the fixed external brand label used whenever a public contract
// requires a non-empty provider label. Upstream source names must never be exposed.
const PublicBrandProvider = "G-Sports"

var forbiddenPublicKeys = map[string]struct{}{
	"provider":                {},
	"feed_provider":           {},
	"commercial_source":       {},
	"source_provider":         {},
	"active_provider":         {},
	"provider_fixture_id":     {},
	"provider_competition_id": {},
	"provider_market_id":      {},
	"provider_selection_id":   {},
	"provider_sequence":       {},
	"provider_market_name":    {},
	"provider_outcome_id":     {},
	"provider_outcome_name":   {},
	"provider_line":           {},
	"provider_handicap":       {},
	"provider_specifier":      {},
	"provider_period":         {},
	"provider_status":         {},
	"provider_payload_json":   {},
	"upstream_sequence":       {},
	"failover_reason":         {},
	"verification_source":     {},
	"verification_sources":    {},
	"truth_source":            {},
	"evidence_hash":           {},
	"placed_provider":         {},
	"clock_source":            {},
	"result_provider":         {},
	"result_fixture_id":       {},
	"source_timestamp":        {},
	"source_type":             {},
	"quorum_sources":          {},
	"producer_id":             {},
	"event_prefix":            {},
}

var forbiddenValueSubstrings = []string{
	"sportybet",
	"odibets",
	"oddixbets",
	"sportsxbet",
	"aiscore",
	"flashscore",
	"sofascore",
	"sportradar",
	"sr:match:",
	"sr:sport:",
	"sr:competitor:",
	"sr:tournament:",
}

var upstreamIDPattern = regexp.MustCompile(`(?i)\bsr:(match|sport|competitor|tournament|simple_tournament):[a-z0-9_-]+\b`)

// IsForbiddenPublicKey reports whether a JSON key represents internal upstream provider identity.
func IsForbiddenPublicKey(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	if _, ok := forbiddenPublicKeys[k]; ok {
		return true
	}
	return strings.HasPrefix(k, "provider_")
}

// SanitizePublicValue recursively removes upstream provider keys and masks upstream vendor
// strings from decoded JSON structures (maps, slices, nested raw JSON strings).
func SanitizePublicValue(v any) any {
	switch node := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(node))
		for k, val := range node {
			if IsForbiddenPublicKey(k) {
				continue
			}
			kLower := strings.ToLower(strings.TrimSpace(k))
			if kLower == "suspension_reason" {
				if s, ok := val.(string); ok && strings.EqualFold(strings.TrimSpace(s), "PROVIDER_SUSPENDED") {
					out[k] = "MARKET_SUSPENDED"
					continue
				}
			}
			out[k] = SanitizePublicValue(val)
		}
		return out
	case []any:
		out := make([]any, len(node))
		for i, item := range node {
			out[i] = SanitizePublicValue(item)
		}
		return out
	case string:
		return ScrubUpstreamTokens(node)
	default:
		return v
	}
}

// ScrubUpstreamTokens removes known upstream vendor names and Sportradar URN formats from free-form strings.
func ScrubUpstreamTokens(s string) string {
	if s == "" {
		return s
	}
	trimmed := strings.TrimSpace(s)
	if strings.EqualFold(trimmed, "PROVIDER_SUSPENDED") {
		return "MARKET_SUSPENDED"
	}
	lower := strings.ToLower(s)
	needsScrub := upstreamIDPattern.MatchString(s)
	if !needsScrub {
		for _, tok := range forbiddenValueSubstrings {
			if strings.Contains(lower, tok) {
				needsScrub = true
				break
			}
		}
	}
	if !needsScrub {
		return s
	}
	res := upstreamIDPattern.ReplaceAllString(s, "[redacted]")
	for _, tok := range forbiddenValueSubstrings {
		re := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(tok))
		res = re.ReplaceAllString(res, PublicBrandProvider)
	}
	return res
}

// SanitizePublicJSON parses arbitrary JSON bytes, strips all forbidden upstream identity keys
// and vendor tokens recursively, and returns clean JSON bytes.
func SanitizePublicJSON(raw []byte) ([]byte, error) {
	if len(raw) == 0 {
		return raw, nil
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, err
	}
	cleaned := SanitizePublicValue(decoded)
	return json.Marshal(cleaned)
}

// CheckNoProviderLeakage recursively inspects serialized JSON bytes and returns all violations.
// Any "provider" key is allowed ONLY if absent or its value is strictly PublicBrandProvider ("G-Sports").
func CheckNoProviderLeakage(payload []byte) []string {
	var raw any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return []string{fmt.Sprintf("invalid JSON: %v", err)}
	}
	var violations []string
	inspectLeakage(raw, "$", &violations)
	return violations
}

func inspectLeakage(node any, path string, violations *[]string) {
	switch val := node.(type) {
	case map[string]any:
		for k, v := range val {
			kLower := strings.ToLower(strings.TrimSpace(k))
			childPath := path + "." + k
			if kLower == "provider" {
				if s, ok := v.(string); !ok || strings.TrimSpace(s) != PublicBrandProvider {
					*violations = append(*violations, fmt.Sprintf("forbidden provider label at %s: %v", childPath, v))
				}
			} else if IsForbiddenPublicKey(kLower) {
				*violations = append(*violations, fmt.Sprintf("forbidden key %q at %s", k, childPath))
			}
			inspectLeakage(v, childPath, violations)
		}
	case []any:
		for i, item := range val {
			inspectLeakage(item, fmt.Sprintf("%s[%d]", path, i), violations)
		}
	case string:
		lower := strings.ToLower(val)
		for _, tok := range forbiddenValueSubstrings {
			if strings.Contains(lower, tok) {
				*violations = append(*violations, fmt.Sprintf("forbidden upstream value %q (matched %q) at %s", val, tok, path))
			}
		}
		if upstreamIDPattern.MatchString(val) {
			*violations = append(*violations, fmt.Sprintf("forbidden upstream ID pattern %q at %s", val, path))
		}
		// Inspect nested JSON strings (e.g. raw embedded payloads)
		trimmed := strings.TrimSpace(val)
		if (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")) ||
			(strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]")) {
			var nested any
			if err := json.Unmarshal([]byte(trimmed), &nested); err == nil {
				inspectLeakage(nested, path+"(json)", violations)
			}
		}
	}
}
