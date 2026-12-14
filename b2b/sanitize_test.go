package b2b_test

import (
	"encoding/json"
	"testing"

	"github.com/Sports-Data-Africa/contracts/b2b"
)

func TestSanitizePublicJSON_StripsNestedUpstreamLeaksAndPreservesCanonicalIDs(t *testing.T) {
	dirty := map[string]any{
		"fixture_id":           10118295,
		"canonical_fixture_id": "SPD-FB-118295",
		"provider":             "odibets",
		"provider_fixture_id":  "75146920",
		"provider_sequence":    9942,
		"clock_source":         "sportybet",
		"clock_precision":      "EXACT_SECOND",
		"payload": map[string]any{
			"fixture_id":          10118295,
			"provider_fixture_id": "sr:match:55123456",
			"clock_source":        "odibets",
			"markets": []any{
				map[string]any{
					"market_id":             18,
					"canonical_market_code": "FB_1X2",
					"provider_market_id":    "1000018",
					"suspension_reason":     "PROVIDER_SUSPENDED",
					"selections": []any{
						map[string]any{
							"selection_id":          12,
							"selection_code":        "HOME",
							"provider_selection_id": 99912,
							"odds":                  1.95,
						},
					},
				},
			},
		},
	}

	raw, err := json.Marshal(dirty)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	cleaned, err := b2b.SanitizePublicJSON(raw)
	if err != nil {
		t.Fatalf("SanitizePublicJSON failed: %v", err)
	}

	if violations := b2b.CheckNoProviderLeakage(cleaned); len(violations) > 0 {
		t.Fatalf("expected zero provider leakage after sanitize, got: %v\npayload=%s", violations, string(cleaned))
	}

	var decoded map[string]any
	if err := json.Unmarshal(cleaned, &decoded); err != nil {
		t.Fatalf("unmarshal cleaned failed: %v", err)
	}
	if decoded["fixture_id"] != float64(10118295) {
		t.Fatalf("expected fixture_id 10118295 preserved, got %v", decoded["fixture_id"])
	}
	if decoded["canonical_fixture_id"] != "SPD-FB-118295" {
		t.Fatalf("expected canonical_fixture_id preserved, got %v", decoded["canonical_fixture_id"])
	}
	if decoded["clock_precision"] != "EXACT_SECOND" {
		t.Fatalf("expected clock_precision preserved, got %v", decoded["clock_precision"])
	}
}

func TestCheckNoProviderLeakage_AllowsGSportsBrandAndRejectsUpstreamSources(t *testing.T) {
	okPayload := []byte(`{"fixture_id":10118295,"provider":"G-Sports","status":"LIVE"}`)
	if violations := b2b.CheckNoProviderLeakage(okPayload); len(violations) > 0 {
		t.Fatalf("expected G-Sports brand label to pass, got: %v", violations)
	}

	badPayloads := []string{
		`{"fixture_id":10118295,"provider":"odibets"}`,
		`{"fixture_id":10118295,"provider_fixture_id":"75146920"}`,
		`{"fixture_id":10118295,"clock_source":"sportybet"}`,
		`{"fixture_id":10118295,"note":"matched sr:match:12345678"}`,
		`{"fixture_id":10118295,"raw":"{\"provider\":\"sofascore\"}"}`,
	}
	for _, bp := range badPayloads {
		if violations := b2b.CheckNoProviderLeakage([]byte(bp)); len(violations) == 0 {
			t.Fatalf("expected leakage violation for payload: %s", bp)
		}
	}
}
