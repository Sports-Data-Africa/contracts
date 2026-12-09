package market

import "testing"

func TestCornersAndCardsTotalRules_MissingLineAndWholeNumberPush(t *testing.T) {
	cornersRule := &FootballCornersTotalRule{}
	cardsRule := &FootballCardsTotalRule{}

	finishedCorners9 := CanonicalEventState{
		CanonicalFixtureID: "SPD-FB-9991",
		SportID:            1,
		IsFinished:         true,
		Corners: map[string]StatData{
			"FT": {Home: 5, Away: 4}, // total 9
		},
	}
	liveCorners9 := CanonicalEventState{
		CanonicalFixtureID: "SPD-FB-9991",
		SportID:            1,
		IsFinished:         false,
		Corners: map[string]StatData{
			"FT": {Home: 5, Away: 4}, // total 9 while still in play
		},
	}

	// 1. Missing line must fail closed to MANUAL_REVIEW (no silent fallback)
	if res := cornersRule.Evaluate(finishedCorners9, BetSelection{SelectionCode: "OVER", Line: nil}); res.Status != BetStatusManualReview || res.Settled {
		t.Fatalf("expected MANUAL_REVIEW unsettled for missing corners line, got %+v", res)
	}

	line9 := 9.0
	// 2. Live whole-number match remains OPEN (match can still produce another corner)
	if res := cornersRule.Evaluate(liveCorners9, BetSelection{SelectionCode: "OVER", Line: &line9}); res.Status != BetStatusOpen || res.Settled {
		t.Fatalf("expected OPEN while live on exact corners line 9.0, got %+v", res)
	}
	if res := cornersRule.Evaluate(liveCorners9, BetSelection{SelectionCode: "UNDER", Line: &line9}); res.Status != BetStatusOpen || res.Settled {
		t.Fatalf("expected OPEN while live on exact corners line 9.0 under, got %+v", res)
	}

	// 3. Finished whole-number match returns PUSH (1.0x) for both OVER and UNDER
	for _, side := range []string{"OVER", "UNDER"} {
		res := cornersRule.Evaluate(finishedCorners9, BetSelection{SelectionCode: side, Line: &line9})
		if res.Status != BetStatusPush || !res.Settled || res.PayoutFactor != 1.0 {
			t.Fatalf("expected PUSH (1.0x) for finished corners %s on exact line 9.0, got %+v", side, res)
		}
	}

	// 4. Finished Cards Total: missing line -> MANUAL_REVIEW; exact tie -> PUSH; live tie -> OPEN
	finishedCards4 := CanonicalEventState{
		CanonicalFixtureID: "SPD-FB-9992",
		SportID:            1,
		IsFinished:         true,
		Cards: map[string]CardStatData{
			"FT": {HomeYellow: 2, AwayYellow: 2, HomeRed: 0, AwayRed: 0}, // total 4
		},
	}
	liveCards4 := CanonicalEventState{
		CanonicalFixtureID: "SPD-FB-9992",
		SportID:            1,
		IsFinished:         false,
		Cards: map[string]CardStatData{
			"FT": {HomeYellow: 2, AwayYellow: 2, HomeRed: 0, AwayRed: 0},
		},
	}
	if res := cardsRule.Evaluate(finishedCards4, BetSelection{SelectionCode: "OVER", Line: nil}); res.Status != BetStatusManualReview || res.Settled {
		t.Fatalf("expected MANUAL_REVIEW unsettled for missing cards line, got %+v", res)
	}
	line4 := 4.0
	if res := cardsRule.Evaluate(liveCards4, BetSelection{SelectionCode: "UNDER", Line: &line4}); res.Status != BetStatusOpen || res.Settled {
		t.Fatalf("expected OPEN while live on exact cards line 4.0, got %+v", res)
	}
	for _, side := range []string{"OVER", "UNDER"} {
		res := cardsRule.Evaluate(finishedCards4, BetSelection{SelectionCode: side, Line: &line4})
		if res.Status != BetStatusPush || !res.Settled || res.PayoutFactor != 1.0 {
			t.Fatalf("expected PUSH (1.0x) for finished cards %s on exact line 4.0, got %+v", side, res)
		}
	}
}
