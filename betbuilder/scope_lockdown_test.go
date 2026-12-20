package betbuilder

import (
	"reflect"
	"testing"
)

func TestBetBuilderV1ScopeLockdown_ApprovedAllowlistExact8FTMarkets(t *testing.T) {
	got := ApprovedMarkets()
	expectedKeys := []string{
		"FB_1X2",
		"FB_DOUBLE_CHANCE",
		"FB_TOTAL_GOALS",
		"FB_BTTS",
		"FB_HOME_TOTALS",
		"FB_AWAY_TOTALS",
		"FB_CLEAN_SHEET",
		"FB_WIN_TO_NIL",
	}
	if len(got) != len(expectedKeys) {
		t.Fatalf("expected exactly %d approved V1 markets, got %d: %v", len(expectedKeys), len(got), got)
	}
	for _, k := range expectedKeys {
		if _, ok := got[k]; !ok {
			t.Fatalf("missing expected approved V1 market %q", k)
		}
	}
	if !reflect.DeepEqual(got["FB_TOTAL_GOALS"], []float64{0.5, 1.5, 2.5, 3.5, 4.5, 5.5}) {
		t.Fatalf("unexpected FB_TOTAL_GOALS lines: %v", got["FB_TOTAL_GOALS"])
	}
	if !reflect.DeepEqual(got["FB_HOME_TOTALS"], []float64{0.5, 1.5, 2.5, 3.5}) {
		t.Fatalf("unexpected FB_HOME_TOTALS lines: %v", got["FB_HOME_TOTALS"])
	}
	if !reflect.DeepEqual(got["FB_AWAY_TOTALS"], []float64{0.5, 1.5, 2.5, 3.5}) {
		t.Fatalf("unexpected FB_AWAY_TOTALS lines: %v", got["FB_AWAY_TOTALS"])
	}

	line15 := 1.5
	approvedCases := []LegSpec{
		{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "HOME", StandaloneOdds: 1.80},
		{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_DOUBLE_CHANCE", Period: "FT", SelectionCode: "1X", StandaloneOdds: 1.25},
		{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: &line15, SelectionCode: "OVER", StandaloneOdds: 1.40},
		{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_BTTS", Period: "FT", SelectionCode: "YES", StandaloneOdds: 1.75},
		{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_HOME_TOTALS", Period: "FT", LineValue: &line15, SelectionCode: "OVER", StandaloneOdds: 1.90},
		{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_AWAY_TOTALS", Period: "FT", LineValue: &line15, SelectionCode: "UNDER", StandaloneOdds: 1.35},
		{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_CLEAN_SHEET", Period: "FT", SelectionCode: "HOME", StandaloneOdds: 2.30},
		{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_WIN_TO_NIL", Period: "FT", SelectionCode: "HOME", StandaloneOdds: 2.80},
	}
	for _, tc := range approvedCases {
		if _, err := ValidateAllowlistLeg(1, tc); err != nil {
			t.Fatalf("approved V1 FT market %s was unexpectedly rejected: %v", tc.CanonicalMarketCode, err)
		}
	}
}

func TestBetBuilderV1ScopeLockdown_RejectsCornersCardsPlayerPropsNonFTAndNonFootball(t *testing.T) {
	line95 := 9.5
	line35 := 3.5
	line15 := 1.5

	rejectedCases := []struct {
		name    string
		sportID int
		leg     LegSpec
	}{
		{"corners_total", 1, LegSpec{CanonicalMarketCode: "FB_TOTAL_CORNERS", Period: "FT", LineValue: &line95, SelectionCode: "OVER"}},
		{"corners_generic", 1, LegSpec{CanonicalMarketCode: "FB_CORNERS", Period: "FT", LineValue: &line95, SelectionCode: "OVER"}},
		{"cards_total", 1, LegSpec{CanonicalMarketCode: "FB_TOTAL_CARDS", Period: "FT", LineValue: &line35, SelectionCode: "OVER"}},
		{"bookings", 1, LegSpec{CanonicalMarketCode: "FB_BOOKINGS", Period: "FT", LineValue: &line35, SelectionCode: "OVER"}},
		{"player_anytime_scorer", 1, LegSpec{CanonicalMarketCode: "FB_ANYTIME_GOALSCORER", Period: "FT", SelectionCode: "PLAYER_1"}},
		{"player_shots_on_target", 1, LegSpec{CanonicalMarketCode: "FB_PLAYER_SHOTS_ON_TARGET", Period: "FT", LineValue: &line15, SelectionCode: "OVER"}},
		{"ht_period", 1, LegSpec{CanonicalMarketCode: "FB_1X2", Period: "HT", SelectionCode: "HOME"}},
		{"1h_period", 1, LegSpec{CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "1H", LineValue: &line15, SelectionCode: "OVER"}},
		{"2h_period", 1, LegSpec{CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "2H", LineValue: &line15, SelectionCode: "OVER"}},
		{"ht_market_code", 1, LegSpec{CanonicalMarketCode: "FB_HT_1X2", Period: "FT", SelectionCode: "HOME"}},
		{"basketball_sport", 2, LegSpec{CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "HOME"}},
	}

	for _, tc := range rejectedCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ValidateAllowlistLeg(tc.sportID, tc.leg); err == nil {
				t.Fatalf("expected %s to be rejected by Bet Builder V1 allowlist", tc.name)
			}
		})
	}
}
