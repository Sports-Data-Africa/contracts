package market

import (
	"fmt"
	"testing"
)

// TestMarketContractConsistencyAudit verifies that:
// 1. Every entry in authoritativeAllowlist is strictly canonical ("<SportID>:<MarketCode>")
//    with zero legacy alias keys and zero provider raw numeric IDs.
// 2. Every ACTIVE canonical market definition in the catalogue has a registered
//    settlement rule, non-empty period, and valid RuleVersion.
// 3. 1X2, 1UP, and 2UP remain three distinct canonical market identities.
// 4. Every configured Odibets live half subtype (60, 63, 64, 68, 75, 83, 90, 95)
//    maps to a distinct, period-correct canonical code with a registered settlement
//    rule and passes WorkflowLive gating.
func TestMarketContractConsistencyAudit(t *testing.T) {
	allowlistMu.RLock()
	for k, policy := range authoritativeAllowlist {
		wantKey := fmt.Sprintf("%d:%s", policy.SportID, policy.MarketCode)
		if k != wantKey {
			t.Errorf("authoritativeAllowlist contains non-canonical alias key %q (maps to %q); move aliases to legacyMarketAliases", k, wantKey)
		}
	}
	allowlistMu.RUnlock()

	defs := ListAllMarketDefinitions()
	if len(defs) == 0 {
		t.Fatalf("expected non-empty canonical market definitions")
	}

	activeCount := 0
	for _, def := range defs {
		if def.Status != MarketStatusActive {
			continue
		}
		activeCount++
		if def.MarketCode == "" || def.Period == "" {
			t.Errorf("active definition missing MarketCode or Period: %+v", def)
		}
		if def.RuleVersion <= 0 {
			t.Errorf("active definition %d:%s:%s has invalid RuleVersion=%d", def.SportID, def.MarketCode, def.Period, def.RuleVersion)
		}
		if _, ok := Get(def.SportID, def.MarketCode, def.Period, def.RuleVersion); !ok {
			t.Errorf("active catalogue definition %d:%s:%s (v%d) has NO registered settlement rule",
				def.SportID, def.MarketCode, def.Period, def.RuleVersion)
		}
	}
	if activeCount == 0 {
		t.Fatalf("expected at least one ACTIVE market definition")
	}

	// Verify 1X2, 1UP, and 2UP remain distinct canonical identities.
	r1x2 := MapProviderMarket(ProviderMarketInput{Provider: ProviderSportyBet, SportID: 1, RawMarketID: "1", RawMarketName: "1X2"})
	r2up := MapProviderMarket(ProviderMarketInput{Provider: ProviderSportyBet, SportID: 1, RawMarketID: "60100", RawMarketName: "1X2 - 2UP"})
	r1up := MapProviderMarket(ProviderMarketInput{Provider: ProviderSportyBet, SportID: 1, RawMarketID: "60200", RawMarketName: "1X2 - 1UP"})
	if r1x2.CanonicalMarketCode != "FB_1X2" || r2up.CanonicalMarketCode != "FB_1X2_2UP" || r1up.CanonicalMarketCode != "FB_1X2_1UP" {
		t.Fatalf("expected distinct canonical codes for 1X2/2UP/1UP, got %q / %q / %q",
			r1x2.CanonicalMarketCode, r2up.CanonicalMarketCode, r1up.CanonicalMarketCode)
	}

	// Verify all 8 Odibets live half subtypes map cleanly and pass WorkflowLive.
	line05 := 0.5
	odibetsLiveHalves := []struct {
		id     string
		name   string
		line   *float64
		code   string
		period string
	}{
		{"60", "1st half - 1x2", nil, "FB_HT_1X2", PeriodHalfTime},
		{"63", "1st half - double chance", nil, "FB_HT_DOUBLE_CHANCE", PeriodHalfTime},
		{"64", "1st half - draw no bet", nil, "FB_HT_DNB", PeriodHalfTime},
		{"68", "1st half - total", &line05, "FB_TOTAL_GOALS", PeriodHalfTime},
		{"75", "1st half - both teams to score", nil, "FB_HT_BTTS", PeriodHalfTime},
		{"83", "2nd half - 1x2", nil, "FB_2H_1X2", PeriodSecondHalf},
		{"90", "2nd half - total", &line05, "FB_TOTAL_GOALS", PeriodSecondHalf},
		{"95", "2nd half - both teams to score", nil, "FB_2H_BTTS", PeriodSecondHalf},
	}
	for _, tc := range odibetsLiveHalves {
		res := MapProviderMarket(ProviderMarketInput{
			Provider:      ProviderOdibets,
			SportID:       1,
			RawMarketID:   tc.id,
			RawMarketName: tc.name,
			Line:          tc.line,
		})
		if !res.Mapped || !res.HasRule || res.Status != MarketStatusActive {
			t.Fatalf("Odibets subtype %s (%s) not ACTIVE: mapped=%v hasRule=%v status=%s reason=%s",
				tc.id, tc.name, res.Mapped, res.HasRule, res.Status, res.Reason)
		}
		if res.CanonicalMarketCode != tc.code || res.Period != tc.period {
			t.Fatalf("Odibets subtype %s: got %s/%s, want %s/%s",
				tc.id, res.CanonicalMarketCode, res.Period, tc.code, tc.period)
		}
		if ok, reason := CanPlaceMarketCanonicalWorkflow(MarketPlacementRequest{
			SportID:             1,
			CanonicalMarketCode: res.CanonicalMarketCode,
			Period:              res.Period,
			Line:                res.Line,
			RuleVersion:         res.RuleVersion,
		}, WorkflowLive); !ok {
			t.Fatalf("Odibets subtype %s (%s/%s) denied by WorkflowLive: %s", tc.id, res.CanonicalMarketCode, res.Period, reason)
		}
	}
}
