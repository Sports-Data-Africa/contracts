package market

import "testing"

func TestMissingDataFailClosed_NeverFabricatesZero(t *testing.T) {
	cases := []struct {
		name  string
		state CanonicalEventState
		bet   BetSelection
	}{
		{
			name: "Tennis Total Games UNDER without TennisSets",
			state: CanonicalEventState{
				SportID: 3, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 2, Away: 1},
			},
			bet: BetSelection{SportID: 3, CanonicalMarketCode: "TN_TOTAL_GAMES", Period: PeriodFullTime, SelectionCode: "UNDER", Line: linePtr(21.5)},
		},
		{
			name: "Tennis Game Handicap without TennisSets",
			state: CanonicalEventState{
				SportID: 3, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 2, Away: 0},
			},
			bet: BetSelection{SportID: 3, CanonicalMarketCode: "TN_GAME_HANDICAP", Period: PeriodFullTime, SelectionCode: "1", Line: linePtr(-3.5)},
		},
		{
			name: "Tennis Set 1 Winner without TennisSets",
			state: CanonicalEventState{
				SportID: 3, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 2, Away: 0},
			},
			bet: BetSelection{SportID: 3, CanonicalMarketCode: "TN_SET_WINNER", Period: PeriodSet1, SelectionCode: "1"},
		},
		{
			name: "Basketball HT Totals UNDER without HT or Q1+Q2",
			state: CanonicalEventState{
				SportID: 2, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 98, Away: 92},
				PeriodScores: map[string]ScoreData{"FT": {Home: 98, Away: 92}},
			},
			bet: BetSelection{SportID: 2, CanonicalMarketCode: "BB_TOTAL_POINTS", Period: PeriodHalfTime, SelectionCode: "UNDER", Line: linePtr(95.5)},
		},
		{
			name: "Basketball Q1 Totals UNDER without Q1",
			state: CanonicalEventState{
				SportID: 2, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 98, Away: 92},
				PeriodScores: map[string]ScoreData{"FT": {Home: 98, Away: 92}},
			},
			bet: BetSelection{SportID: 2, CanonicalMarketCode: "BB_QUARTER_TOTALS", Period: PeriodQuarter1, SelectionCode: "UNDER", Line: linePtr(48.5)},
		},
		{
			name: "Volleyball Total Points UNDER with only FT set count in PeriodScores",
			state: CanonicalEventState{
				SportID: 5, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 3, Away: 1},
				PeriodScores: map[string]ScoreData{"FT": {Home: 3, Away: 1}},
			},
			bet: BetSelection{SportID: 5, CanonicalMarketCode: "VB_TOTAL_POINTS", Period: PeriodFullTime, SelectionCode: "UNDER", Line: linePtr(182.5)},
		},
		{
			name: "Volleyball Point Handicap with only FT set count in PeriodScores",
			state: CanonicalEventState{
				SportID: 5, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 3, Away: 1},
				PeriodScores: map[string]ScoreData{"FT": {Home: 3, Away: 1}},
			},
			bet: BetSelection{SportID: 5, CanonicalMarketCode: "VB_POINT_HANDICAP", Period: PeriodFullTime, SelectionCode: "1", Line: linePtr(-7.5)},
		},
		{
			name: "Volleyball Odd/Even with only FT set count in PeriodScores",
			state: CanonicalEventState{
				SportID: 5, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 3, Away: 1},
				PeriodScores: map[string]ScoreData{"FT": {Home: 3, Away: 1}},
			},
			bet: BetSelection{SportID: 5, CanonicalMarketCode: "VB_ODD_EVEN", Period: PeriodFullTime, SelectionCode: "EVEN"},
		},
		{
			name: "Table Tennis Total Points UNDER with only FT game count in PeriodScores",
			state: CanonicalEventState{
				SportID: 13, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 3, Away: 1},
				PeriodScores: map[string]ScoreData{"FT": {Home: 3, Away: 1}},
			},
			bet: BetSelection{SportID: 13, CanonicalMarketCode: "TT_TOTAL_POINTS", Period: PeriodFullTime, SelectionCode: "UNDER", Line: linePtr(74.5)},
		},
		{
			name: "Table Tennis Point Handicap with only FT game count in PeriodScores",
			state: CanonicalEventState{
				SportID: 13, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 3, Away: 1},
				PeriodScores: map[string]ScoreData{"FT": {Home: 3, Away: 1}},
			},
			bet: BetSelection{SportID: 13, CanonicalMarketCode: "TT_POINT_HANDICAP", Period: PeriodFullTime, SelectionCode: "1", Line: linePtr(-5.5)},
		},
		{
			name: "Ice Hockey Regulation 1X2 without P1-P3 or ExtraTime flag",
			state: CanonicalEventState{
				SportID: 4, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 3, Away: 2},
				PeriodScores: map[string]ScoreData{"FT": {Home: 3, Away: 2}},
			},
			bet: BetSelection{SportID: 4, CanonicalMarketCode: "IH_REGULATION_1X2", Period: PeriodFullTime, SelectionCode: "1"},
		},
		{
			name: "Ice Hockey P1 Totals UNDER without P1",
			state: CanonicalEventState{
				SportID: 4, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 3, Away: 2},
				PeriodScores: map[string]ScoreData{"FT": {Home: 3, Away: 2}},
			},
			bet: BetSelection{SportID: 4, CanonicalMarketCode: "IH_PERIOD_TOTALS", Period: PeriodPeriod1, SelectionCode: "UNDER", Line: linePtr(1.5)},
		},
		{
			name: "Ice Hockey Highest Scoring Period without P1-P3",
			state: CanonicalEventState{
				SportID: 4, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 3, Away: 2},
				PeriodScores: map[string]ScoreData{"FT": {Home: 3, Away: 2}},
			},
			bet: BetSelection{SportID: 4, CanonicalMarketCode: "IH_HIGHEST_SCORING_PERIOD", Period: PeriodFullTime, SelectionCode: "EQUAL"},
		},
		{
			name: "Football 1UP Home on 1-1 draw without GoalTimeline",
			state: CanonicalEventState{
				SportID: 1, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 1, Away: 1},
			},
			bet: BetSelection{SportID: 1, CanonicalMarketCode: "FB_1X2_1UP", Period: PeriodFullTime, SelectionCode: "1"},
		},
		{
			name: "Football 2UP Home on 2-2 draw without GoalTimeline",
			state: CanonicalEventState{
				SportID: 1, Status: FixtureStatusFT, IsFinished: true,
				Score: ScoreData{Home: 2, Away: 2},
			},
			bet: BetSelection{SportID: 1, CanonicalMarketCode: "FB_1X2_2UP", Period: PeriodFullTime, SelectionCode: "1"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := Evaluate(tc.state, tc.bet)
			if err != nil {
				t.Fatalf("unexpected evaluate error: %v", err)
			}
			if res.Settled || res.Status == BetStatusWon || res.Status == BetStatusLost || res.PayoutFactor != 0 {
				t.Fatalf("expected fail-closed unsettled hold/review for missing data, got status=%s settled=%v payout=%.2f reason=%q",
					res.Status, res.Settled, res.PayoutFactor, res.Reason)
			}
		})
	}
}

func TestValidZeroValuedScores_DistinguishedFromAbsent(t *testing.T) {
	// 1. Explicit 0-0 in Ice Hockey P1 settles UNDER 1.5 as WON
	ihRes, err := Evaluate(CanonicalEventState{
		SportID: 4, Status: FixtureStatusFT, IsFinished: true,
		Score:        ScoreData{Home: 1, Away: 0},
		PeriodScores: map[string]ScoreData{"P1": {Home: 0, Away: 0}, "P2": {Home: 1, Away: 0}, "P3": {Home: 0, Away: 0}},
	}, BetSelection{SportID: 4, CanonicalMarketCode: "IH_PERIOD_TOTALS", Period: PeriodPeriod1, SelectionCode: "UNDER", Line: linePtr(1.5)})
	if err != nil || !ihRes.Settled || ihRes.Status != BetStatusWon {
		t.Fatalf("expected explicit P1 0-0 to settle UNDER 1.5 WON, got status=%s settled=%v err=%v", ihRes.Status, ihRes.Settled, err)
	}

	// 2. Explicit 0-0, 0-0, 0-0 in Ice Hockey Regulation 1X2 settles DRAW (X) as WON
	ihRegRes, err := Evaluate(CanonicalEventState{
		SportID: 4, Status: FixtureStatusFT, IsFinished: true,
		Score:        ScoreData{Home: 1, Away: 0}, // OT winner
		PeriodScores: map[string]ScoreData{"P1": {Home: 0, Away: 0}, "P2": {Home: 0, Away: 0}, "P3": {Home: 0, Away: 0}},
	}, BetSelection{SportID: 4, CanonicalMarketCode: "IH_REGULATION_1X2", Period: PeriodFullTime, SelectionCode: "X"})
	if err != nil || !ihRegRes.Settled || ihRegRes.Status != BetStatusWon {
		t.Fatalf("expected explicit 0-0 regulation periods to settle X WON, got status=%s settled=%v err=%v", ihRegRes.Status, ihRegRes.Settled, err)
	}

	// 3. Explicit 0-0 in Basketball Q1 settles UNDER 48.5 as WON
	bbQ1Res, err := Evaluate(CanonicalEventState{
		SportID: 2, Status: FixtureStatusFT, IsFinished: true,
		Score:        ScoreData{Home: 60, Away: 55},
		PeriodScores: map[string]ScoreData{"Q1": {Home: 0, Away: 0}},
	}, BetSelection{SportID: 2, CanonicalMarketCode: "BB_QUARTER_TOTALS", Period: PeriodQuarter1, SelectionCode: "UNDER", Line: linePtr(48.5)})
	if err != nil || !bbQ1Res.Settled || bbQ1Res.Status != BetStatusWon {
		t.Fatalf("expected explicit Q1 0-0 to settle UNDER 48.5 WON, got status=%s settled=%v err=%v", bbQ1Res.Status, bbQ1Res.Settled, err)
	}

	// 4. Football 1UP Home on 0-0 draw: Home scored 0 so could never have led -> LOST even without timeline
	fb1UpRes, err := Evaluate(CanonicalEventState{
		SportID: 1, Status: FixtureStatusFT, IsFinished: true,
		Score: ScoreData{Home: 0, Away: 0},
	}, BetSelection{SportID: 1, CanonicalMarketCode: "FB_1X2_1UP", Period: PeriodFullTime, SelectionCode: "1"})
	if err != nil || !fb1UpRes.Settled || fb1UpRes.Status != BetStatusLost {
		t.Fatalf("expected Football 1UP Home on 0-0 to settle LOST, got status=%s settled=%v err=%v", fb1UpRes.Status, fb1UpRes.Settled, err)
	}
}

func TestReleaseDenials_BlockUnderEvidencedAndAllowCoreFTMarkets(t *testing.T) {
	blocked := []struct {
		sportID int
		code    string
		period  string
	}{
		{3, "TN_TOTAL_GAMES", PeriodFullTime},
		{3, "TN_GAME_HANDICAP", PeriodFullTime},
		{3, "TN_SET_WINNER", PeriodSet1},
		{2, "BB_TOTAL_POINTS", PeriodHalfTime},
		{2, "BB_QUARTER_TOTALS", PeriodQuarter1},
		{5, "VB_TOTAL_POINTS", PeriodFullTime},
		{5, "VB_POINT_HANDICAP", PeriodFullTime},
		{5, "VB_ODD_EVEN", PeriodFullTime},
		{13, "TT_TOTAL_POINTS", PeriodFullTime},
		{13, "TT_POINT_HANDICAP", PeriodFullTime},
		{4, "IH_REGULATION_1X2", PeriodFullTime},
		{4, "IH_PERIOD_TOTALS", PeriodPeriod1},
		{1, "FB_1X2_1UP", PeriodFullTime},
		{1, "FB_1X2_2UP", PeriodFullTime},
		{7, "RB_HT_1X2", PeriodHalfTime},
		{9, "AF_TOTAL_POINTS", PeriodHalfTime},
		{9, "AF_QUARTER_WINNER", PeriodQuarter1},
		{10, "HB_HT_1X2", PeriodHalfTime},
		{10, "HB_TOTAL_GOALS", PeriodHalfTime},
	}
	for _, b := range blocked {
		req := MarketPlacementRequest{SportID: b.sportID, CanonicalMarketCode: b.code, Period: b.period}
		if ok, _ := CanPlaceMarketCanonicalWorkflow(req, WorkflowPrematch); ok {
			t.Errorf("expected prematch placement denied for %d:%s:%s", b.sportID, b.code, b.period)
		}
		if ok, _ := CanPlaceMarketCanonicalWorkflow(req, WorkflowLive); ok {
			t.Errorf("expected live placement denied for %d:%s:%s", b.sportID, b.code, b.period)
		}
	}

	allowed := []struct {
		sportID int
		code    string
		period  string
		line    *float64
	}{
		{1, "FB_1X2", PeriodFullTime, nil},
		{1, "FB_TOTAL_GOALS", PeriodFullTime, linePtr(2.5)},
		{2, "BB_MONEYLINE", PeriodFullTime, nil},
		{2, "BB_TOTAL_POINTS", PeriodFullTime, linePtr(153.5)},
		{2, "BB_SPREAD", PeriodFullTime, linePtr(-4.5)},
		{3, "TN_MATCH_WINNER", PeriodFullTime, nil},
		{4, "IH_MONEYLINE", PeriodFullTime, nil},
		{5, "VB_MATCH_WINNER", PeriodFullTime, nil},
		{13, "TT_MATCH_WINNER", PeriodFullTime, nil},
	}
	for _, a := range allowed {
		req := MarketPlacementRequest{SportID: a.sportID, CanonicalMarketCode: a.code, Period: a.period, Line: a.line}
		if ok, reason := CanPlaceMarketCanonicalWorkflow(req, WorkflowPrematch); !ok {
			t.Errorf("expected core FT market %d:%s:%s allowed, got denied: %s", a.sportID, a.code, a.period, reason)
		}
	}
}
