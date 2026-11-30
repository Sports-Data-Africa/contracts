package market

import "testing"

func TestFootballHalfMarketsMappingAndLiveWorkflow(t *testing.T) {
	line05 := 0.5
	lineNeg05 := -0.5

	t.Run("SportyBet and Odibets 2nd Half BTTS maps strictly to FB_2H_BTTS (2H)", func(t *testing.T) {
		for _, provider := range []string{ProviderSportyBet, ProviderOddixBets} {
			res := MapProviderMarket(ProviderMarketInput{
				Provider:       provider,
				SportID:        1,
				RawMarketID:    "95",
				RawMarketName:  "2nd Half - GG/NG",
				RawOutcomeID:   "74",
				RawOutcomeName: "Yes",
			})
			if res.CanonicalMarketCode != "FB_2H_BTTS" {
				t.Fatalf("[%s] expected FB_2H_BTTS for 2nd Half - GG/NG, got %q", provider, res.CanonicalMarketCode)
			}
			if res.Period != PeriodSecondHalf {
				t.Fatalf("[%s] expected period %q for 2nd Half - GG/NG, got %q", provider, PeriodSecondHalf, res.Period)
			}
			if res.Status != MarketStatusActive {
				t.Fatalf("[%s] expected ACTIVE status for FB_2H_BTTS, got %q", provider, res.Status)
			}
			ok, reason := CanPlaceMarketCanonicalWorkflow(MarketPlacementRequest{
				SportID:             1,
				CanonicalMarketCode: res.CanonicalMarketCode,
				Period:              res.Period,
				RuleVersion:         res.RuleVersion,
			}, WorkflowLive)
			if !ok {
				t.Fatalf("[%s] expected FB_2H_BTTS to be live-allowed, got denied: %s", provider, reason)
			}
		}
	})

	t.Run("SportyBet and Odibets Excluded Number of Goals and Goal Bounds fail closed", func(t *testing.T) {
		blocked := []struct {
			id   string
			name string
		}{
			{id: "810001", name: "Goal Bounds - 1st Half"},
			{id: "810002", name: "Excluded Number of Goals - First Half"},
		}
		for _, provider := range []string{ProviderSportyBet, ProviderOddixBets} {
			for _, tc := range blocked {
				res := MapProviderMarket(ProviderMarketInput{
					Provider:       provider,
					SportID:        1,
					RawMarketID:    tc.id,
					RawMarketName:  tc.name,
					RawOutcomeID:   "1",
					RawOutcomeName: "0-1",
				})
				if res.CanonicalMarketCode != "" {
					t.Fatalf("[%s] %s (%s) must remain unmapped, got %q (%q)", provider, tc.name, tc.id, res.CanonicalMarketCode, res.Period)
				}
				if res.Status == MarketStatusActive {
					t.Fatalf("[%s] %s (%s) must not be ACTIVE, got %q", provider, tc.name, tc.id, res.Status)
				}
			}
		}

		// Market 65 (1st Half - Handicap with colon score-handicap hcp=0:1) must remain
		// non-bettable (SUSPENDED) until European handicap line sign semantics are verified.
		hcp65 := MapProviderMarket(ProviderMarketInput{
			Provider:       ProviderSportyBet,
			SportID:        1,
			RawMarketID:    "65",
			RawMarketName:  "1st Half - Handicap",
			RawSpecifier:   "hcp=0:1",
			RawOutcomeID:   "1711",
			RawOutcomeName: "Home (0:1)",
		})
		if hcp65.Status == MarketStatusActive {
			t.Fatalf("1st Half - Handicap (id=65, hcp=0:1) must remain non-ACTIVE until line semantics are verified, got %q", hcp65.Status)
		}
	})

	t.Run("Odibets team totals (19/20) map strictly to FB_HOME_TOTALS/FB_AWAY_TOTALS FT even for Shakhtar/Brighton names", func(t *testing.T) {
		home := MapProviderMarket(ProviderMarketInput{
			Provider:       ProviderOddixBets,
			SportID:        1,
			RawMarketID:    "19",
			RawMarketName:  "FC Shakhtar Donetsk total",
			RawSpecifier:   "total=1.5",
			Line:           &line05,
			RawOutcomeID:   "12",
			RawOutcomeName: "Over 0.5",
		})
		if home.CanonicalMarketCode != "FB_HOME_TOTALS" || home.Period != PeriodFullTime {
			t.Fatalf("expected (FB_HOME_TOTALS, FT) for Shakhtar id=19, got (%q, %q)", home.CanonicalMarketCode, home.Period)
		}
		away := MapProviderMarket(ProviderMarketInput{
			Provider:       ProviderOddixBets,
			SportID:        1,
			RawMarketID:    "20",
			RawMarketName:  "Brighton & Hove Albion total",
			RawSpecifier:   "total=0.5",
			Line:           &line05,
			RawOutcomeID:   "12",
			RawOutcomeName: "Over 0.5",
		})
		if away.CanonicalMarketCode != "FB_AWAY_TOTALS" || away.Period != PeriodFullTime {
			t.Fatalf("expected (FB_AWAY_TOTALS, FT) for Brighton id=20, got (%q, %q)", away.CanonicalMarketCode, away.Period)
		}
	})

	t.Run("SportyBet 1st Half and 2nd Half standard markets map with expected period and live workflow readiness", func(t *testing.T) {
		cases := []struct {
			id         string
			name       string
			specifier  string
			line       *float64
			outcome    string
			wantCode   string
			wantPeriod string
		}{
			{id: "60", name: "1st Half - 1X2", outcome: "Home", wantCode: "FB_HT_1X2", wantPeriod: PeriodHalfTime},
			{id: "68", name: "1st Half - Over/Under", specifier: "total=0.5", line: &line05, outcome: "Over 0.5", wantCode: "FB_TOTAL_GOALS", wantPeriod: PeriodHalfTime},
			{id: "63", name: "1st Half - Double Chance", outcome: "Home or Draw", wantCode: "FB_HT_DOUBLE_CHANCE", wantPeriod: PeriodHalfTime},
			{id: "66", name: "1st Half - Asian Handicap", specifier: "hcp=-0.5", line: &lineNeg05, outcome: "Home (-0.5)", wantCode: "FB_HT_ASIAN_HANDICAP", wantPeriod: PeriodHalfTime},
			{id: "75", name: "1st Half - GG/NG", outcome: "Yes", wantCode: "FB_HT_BTTS", wantPeriod: PeriodHalfTime},
			{id: "64", name: "1st Half - Draw No Bet", outcome: "Home", wantCode: "FB_HT_DNB", wantPeriod: PeriodHalfTime},
			{id: "81", name: "1st Half - Correct Score", outcome: "0:0", wantCode: "FB_HT_CORRECT_SCORE", wantPeriod: PeriodHalfTime},
			{id: "47", name: "Half Time/Full Time", outcome: "Home/Home", wantCode: "FB_HT_FT", wantPeriod: PeriodFullTime},
			{id: "52", name: "Highest Scoring Half", outcome: "1st Half", wantCode: "FB_HIGHEST_SCORING_HALF", wantPeriod: PeriodFullTime},
			{id: "83", name: "2nd Half - 1X2", outcome: "Home", wantCode: "FB_2H_1X2", wantPeriod: PeriodSecondHalf},
		}

		for _, tc := range cases {
			res := MapProviderMarket(ProviderMarketInput{
				Provider:       ProviderSportyBet,
				SportID:        1,
				RawMarketID:    tc.id,
				RawMarketName:  tc.name,
				RawSpecifier:   tc.specifier,
				Line:           tc.line,
				RawOutcomeID:   "1",
				RawOutcomeName: tc.outcome,
			})
			if res.CanonicalMarketCode != tc.wantCode || res.Period != tc.wantPeriod {
				t.Errorf("%s (id=%s): got (%q, %q), want (%q, %q)", tc.name, tc.id, res.CanonicalMarketCode, res.Period, tc.wantCode, tc.wantPeriod)
				continue
			}
			if res.Status != MarketStatusActive {
				t.Errorf("%s (id=%s): expected ACTIVE, got %q", tc.name, tc.id, res.Status)
				continue
			}
			ok, reason := CanPlaceMarketCanonicalWorkflow(MarketPlacementRequest{
				SportID:             1,
				CanonicalMarketCode: res.CanonicalMarketCode,
				Period:              res.Period,
				Line:                res.Line,
				RuleVersion:         res.RuleVersion,
			}, WorkflowLive)
			if !ok {
				t.Errorf("%s (id=%s, %s/%s): WorkflowLive denied: %s", tc.name, tc.id, res.CanonicalMarketCode, res.Period, reason)
			}
		}
	})
}
