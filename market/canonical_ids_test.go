package market

import (
	"strings"
	"testing"
)

func assertPanics(t *testing.T, name string, wantSubstr string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("%s: expected panic containing %q, but did not panic", name, wantSubstr)
		}
		msg, ok := r.(string)
		if !ok {
			if err, isErr := r.(error); isErr {
				msg = err.Error()
			}
		}
		if wantSubstr != "" && !strings.Contains(msg, wantSubstr) {
			t.Fatalf("%s: panic %q did not contain %q", name, msg, wantSubstr)
		}
	}()
	fn()
}

func TestCanonicalMarketIDs_EveryCatalogueEntryHasUniquePermanentID(t *testing.T) {
	all := ListCanonicalMarketCatalog(0)
	if len(all) == 0 {
		t.Fatal("expected non-empty canonical market catalog")
	}

	catalogueMu.RLock()
	totalRegistered := len(catalogue)
	catalogueMu.RUnlock()
	if len(all) != totalRegistered {
		t.Fatalf("every catalogue definition must have an explicit canonical_market_id: catalog=%d, with_id=%d", totalRegistered, len(all))
	}

	seen := make(map[int]string, len(all))
	for _, def := range all {
		if def.CanonicalMarketID <= 0 {
			t.Fatalf("definition %d:%s:%s missing positive canonical_market_id", def.SportID, def.MarketCode, def.Period)
		}
		key := defKey(def.SportID, def.MarketCode, def.Period)
		if prev, dup := seen[def.CanonicalMarketID]; dup {
			t.Fatalf("duplicate canonical_market_id %d shared by %s and %s", def.CanonicalMarketID, prev, key)
		}
		seen[def.CanonicalMarketID] = key

		// Bidirectional lookup round-trip
		gotID, ok := LookupMarketID(def.SportID, def.MarketCode, def.Period)
		if !ok || gotID != def.CanonicalMarketID {
			t.Fatalf("LookupMarketID(%d, %s, %s) = (%d, %v), want (%d, true)", def.SportID, def.MarketCode, def.Period, gotID, ok, def.CanonicalMarketID)
		}
		gotDef, ok := LookupMarketByID(def.CanonicalMarketID)
		if !ok || gotDef.SportID != def.SportID || gotDef.MarketCode != def.MarketCode || gotDef.Period != def.Period {
			t.Fatalf("LookupMarketByID(%d) mismatch: got %+v, want %+v", def.CanonicalMarketID, gotDef, def)
		}
	}
}

func TestCanonicalMarketIDs_FullGoldenImmutabilitySnapshot(t *testing.T) {
	// Complete golden snapshot of ALL 176 permanent G-Sports canonical_market_id assignments.
	// Any mutation, removal, or renumbering of ANY existing ID MUST fail this test.
	// When adding a brand-new market in the future, append a new unique ID; NEVER alter an existing entry.
	golden := []struct {
		id     int
		sport  int
		code   string
		period string
	}{
		// Sport 1: Football (57 markets: 1001..1057)
		{1001, 1, "FB_1X2", PeriodFullTime},
		{1002, 1, "FB_1X2_2UP", PeriodFullTime},
		{1003, 1, "FB_1X2_1UP", PeriodFullTime},
		{1004, 1, "FB_TOTAL_GOALS", PeriodFullTime},
		{1005, 1, "FB_BTTS", PeriodFullTime},
		{1006, 1, "FB_DOUBLE_CHANCE", PeriodFullTime},
		{1007, 1, "FB_DNB", PeriodFullTime},
		{1008, 1, "FB_ASIAN_HANDICAP", PeriodFullTime},
		{1009, 1, "FB_EUROPEAN_HANDICAP", PeriodFullTime},
		{1010, 1, "FB_CORRECT_SCORE", PeriodFullTime},
		{1011, 1, "FB_HT_1X2", PeriodHalfTime},
		{1012, 1, "FB_TOTAL_GOALS", PeriodHalfTime},
		{1013, 1, "FB_2H_1X2", PeriodSecondHalf},
		{1014, 1, "FB_TOTAL_GOALS", PeriodSecondHalf},
		{1015, 1, "FB_HT_FT", PeriodFullTime},
		{1016, 1, "FB_ODD_EVEN", PeriodFullTime},
		{1017, 1, "FB_CLEAN_SHEET", PeriodFullTime},
		{1018, 1, "FB_WIN_TO_NIL", PeriodFullTime},
		{1019, 1, "FB_HOME_TOTALS", PeriodFullTime},
		{1020, 1, "FB_AWAY_TOTALS", PeriodFullTime},
		{1021, 1, "FB_HT_BTTS", PeriodHalfTime},
		{1022, 1, "FB_HT_DOUBLE_CHANCE", PeriodHalfTime},
		{1023, 1, "FB_HT_DNB", PeriodHalfTime},
		{1024, 1, "FB_HT_ASIAN_HANDICAP", PeriodHalfTime},
		{1025, 1, "FB_HT_EUROPEAN_HCP", PeriodHalfTime},
		{1026, 1, "FB_HT_CORRECT_SCORE", PeriodHalfTime},
		{1027, 1, "FB_HT_CLEAN_SHEET", PeriodHalfTime},
		{1028, 1, "FB_HT_WIN_TO_NIL", PeriodHalfTime},
		{1029, 1, "FB_HOME_TOTALS_HT", PeriodHalfTime},
		{1030, 1, "FB_AWAY_TOTALS_HT", PeriodHalfTime},
		{1031, 1, "FB_EXACT_GOALS", PeriodFullTime},
		{1032, 1, "FB_EXACT_GOALS_HT", PeriodHalfTime},
		{1033, 1, "FB_GOAL_RANGE", PeriodFullTime},
		{1034, 1, "FB_GOAL_RANGE_HT", PeriodHalfTime},
		{1035, 1, "FB_HOME_EXACT_GOALS", PeriodFullTime},
		{1036, 1, "FB_AWAY_EXACT_GOALS", PeriodFullTime},
		{1037, 1, "FB_HOME_ODD_EVEN", PeriodFullTime},
		{1038, 1, "FB_AWAY_ODD_EVEN", PeriodFullTime},
		{1039, 1, "FB_HT_ODD_EVEN", PeriodHalfTime},
		{1040, 1, "FB_HIGHEST_SCORING_HALF", PeriodFullTime},
		{1041, 1, "FB_HOME_HIGHEST_HALF", PeriodFullTime},
		{1042, 1, "FB_AWAY_HIGHEST_HALF", PeriodFullTime},
		{1043, 1, "FB_WIN_BOTH_HALVES", PeriodFullTime},
		{1044, 1, "FB_SCORE_BOTH_HALVES", PeriodFullTime},
		{1045, 1, "FB_TO_WIN_EITHER_HALF", PeriodFullTime},
		{1046, 1, "FB_MULTI_GOALS", PeriodFullTime},
		{1047, 1, "FB_RESULT_BTTS", PeriodFullTime},
		{1048, 1, "FB_RESULT_TOTALS", PeriodFullTime},
		{1049, 1, "FB_BTTS_TOTALS", PeriodFullTime},
		{1050, 1, "FB_CORNERS_1X2", PeriodFullTime},
		{1051, 1, "FB_CORNERS_TOTAL", PeriodFullTime},
		{1052, 1, "FB_CARDS_TOTAL", PeriodFullTime},
		{1053, 1, "FB_2H_BTTS", PeriodSecondHalf},
		{1054, 1, "FB_CORNERS_ODD_EVEN", PeriodFullTime},
		{1055, 1, "FB_CARDS_ODD_EVEN", PeriodFullTime},
		{1056, 1, "FB_CARDS_1X2", PeriodFullTime},
		{1057, 1, "FB_HT_CORNERS_TOTAL", PeriodHalfTime},

		// Sport 2: Basketball (19 markets: 2001..2019)
		{2001, 2, "BB_MONEYLINE", PeriodFullTime},
		{2002, 2, "BB_SPREAD", PeriodFullTime},
		{2003, 2, "BB_TOTAL_POINTS", PeriodFullTime},
		{2004, 2, "BB_TOTAL_POINTS", PeriodHalfTime},
		{2005, 2, "BB_1H_WINNER", PeriodHalfTime},
		{2006, 2, "BB_QUARTER_WINNER", PeriodQuarter1},
		{2007, 2, "BB_QUARTER_WINNER", PeriodQuarter2},
		{2008, 2, "BB_QUARTER_WINNER", PeriodQuarter3},
		{2009, 2, "BB_QUARTER_WINNER", PeriodQuarter4},
		{2010, 2, "BB_QUARTER_TOTALS", PeriodQuarter1},
		{2011, 2, "BB_QUARTER_TOTALS", PeriodQuarter2},
		{2012, 2, "BB_QUARTER_TOTALS", PeriodQuarter3},
		{2013, 2, "BB_QUARTER_TOTALS", PeriodQuarter4},
		{2014, 2, "BB_1H_SPREAD", PeriodHalfTime},
		{2015, 2, "BB_ODD_EVEN", PeriodFullTime},
		{2016, 2, "BB_QUARTER_SPREAD", PeriodQuarter1},
		{2017, 2, "BB_QUARTER_SPREAD", PeriodQuarter2},
		{2018, 2, "BB_QUARTER_SPREAD", PeriodQuarter3},
		{2019, 2, "BB_QUARTER_SPREAD", PeriodQuarter4},

		// Sport 3: Tennis (10 markets: 3001..3010)
		{3001, 3, "TN_MATCH_WINNER", PeriodFullTime},
		{3002, 3, "TN_SET_WINNER", PeriodSet1},
		{3003, 3, "TN_SET_WINNER", PeriodSet2},
		{3004, 3, "TN_SET_WINNER", PeriodSet3},
		{3005, 3, "TN_SET_WINNER", PeriodSet4},
		{3006, 3, "TN_SET_WINNER", PeriodSet5},
		{3007, 3, "TN_TOTAL_GAMES", PeriodFullTime},
		{3008, 3, "TN_GAME_HANDICAP", PeriodFullTime},
		{3009, 3, "TN_SET_HANDICAP", PeriodFullTime},
		{3010, 3, "TN_CORRECT_SET_SCORE", PeriodFullTime},

		// Sport 4: Ice Hockey (15 markets: 4001..4015)
		{4001, 4, "IH_REGULATION_1X2", PeriodFullTime},
		{4002, 4, "IH_MONEYLINE", PeriodFullTime},
		{4003, 4, "IH_PUCK_LINE", PeriodFullTime},
		{4004, 4, "IH_TOTAL_GOALS", PeriodFullTime},
		{4005, 4, "IH_PERIOD_1X2", PeriodPeriod1},
		{4006, 4, "IH_PERIOD_TOTALS", PeriodPeriod1},
		{4007, 4, "IH_PERIOD_1X2", PeriodPeriod2},
		{4008, 4, "IH_PERIOD_1X2", PeriodPeriod3},
		{4009, 4, "IH_PERIOD_TOTALS", PeriodPeriod2},
		{4010, 4, "IH_PERIOD_TOTALS", PeriodPeriod3},
		{4011, 4, "IH_ODD_EVEN", PeriodFullTime},
		{4012, 4, "IH_TEAM_TOTALS", PeriodFullTime},
		{4013, 4, "IH_HOME_TOTALS", PeriodFullTime},
		{4014, 4, "IH_AWAY_TOTALS", PeriodFullTime},
		{4015, 4, "IH_HIGHEST_SCORING_PERIOD", PeriodFullTime},

		// Sport 5: Volleyball (11 markets: 5001..5011)
		{5001, 5, "VB_MATCH_WINNER", PeriodFullTime},
		{5002, 5, "VB_SET_WINNER", PeriodSet1},
		{5003, 5, "VB_SET_WINNER", PeriodSet2},
		{5004, 5, "VB_SET_WINNER", PeriodSet3},
		{5005, 5, "VB_SET_WINNER", PeriodSet4},
		{5006, 5, "VB_SET_WINNER", PeriodSet5},
		{5007, 5, "VB_TOTAL_POINTS", PeriodFullTime},
		{5008, 5, "VB_SET_HANDICAP", PeriodFullTime},
		{5009, 5, "VB_POINT_HANDICAP", PeriodFullTime},
		{5010, 5, "VB_CORRECT_SET_SCORE", PeriodFullTime},
		{5011, 5, "VB_ODD_EVEN", PeriodFullTime},

		// Sport 6: MMA (4 markets: 6001..6004)
		{6001, 6, "MM_FIGHT_WINNER", PeriodFullTime},
		{6002, 6, "MM_METHOD_OF_VICTORY", PeriodFullTime},
		{6003, 6, "MM_TOTAL_ROUNDS", PeriodFullTime},
		{6004, 6, "MM_GOES_DISTANCE", PeriodFullTime},

		// Sport 7: Rugby (6 markets: 7001..7006)
		{7001, 7, "RB_1X2", PeriodFullTime},
		{7002, 7, "RB_MONEYLINE", PeriodFullTime},
		{7003, 7, "RB_HANDICAP", PeriodFullTime},
		{7004, 7, "RB_TOTAL_POINTS", PeriodFullTime},
		{7005, 7, "RB_HT_1X2", PeriodHalfTime},
		{7006, 7, "RB_TOTAL_TRIES", PeriodFullTime},

		// Sport 8: Cricket (7 markets: 8001..8007)
		{8001, 8, "CK_1X2", PeriodFullTime},
		{8002, 8, "CK_DNB", PeriodFullTime},
		{8003, 8, "CK_DOUBLE_CHANCE", PeriodFullTime},
		{8004, 8, "CK_MATCH_WINNER", PeriodFullTime},
		{8005, 8, "CK_TEAM_RUNS", PeriodFullTime},
		{8006, 8, "CK_MOST_SIXES", PeriodFullTime},
		{8007, 8, "CK_MOST_FOURS", PeriodFullTime},

		// Sport 9: American Football (14 markets: 9001..9014)
		{9001, 9, "AF_MONEYLINE", PeriodFullTime},
		{9002, 9, "AF_SPREAD", PeriodFullTime},
		{9003, 9, "AF_TOTAL_POINTS", PeriodFullTime},
		{9004, 9, "AF_QUARTER_WINNER", PeriodQuarter1},
		{9005, 9, "AF_TOTAL_POINTS", PeriodHalfTime},
		{9006, 9, "AF_QUARTER_WINNER", PeriodQuarter2},
		{9007, 9, "AF_QUARTER_WINNER", PeriodQuarter3},
		{9008, 9, "AF_QUARTER_WINNER", PeriodQuarter4},
		{9009, 9, "AF_1H_WINNER", PeriodHalfTime},
		{9010, 9, "AF_1H_SPREAD", PeriodHalfTime},
		{9011, 9, "AF_ODD_EVEN", PeriodFullTime},
		{9012, 9, "AF_TEAM_TOTALS", PeriodFullTime},
		{9013, 9, "AF_HOME_TOTALS", PeriodFullTime},
		{9014, 9, "AF_AWAY_TOTALS", PeriodFullTime},

		// Sport 10: Handball (15 markets: 10001..10015)
		{10001, 10, "HB_1X2", PeriodFullTime},
		{10002, 10, "HB_1X2", PeriodHalfTime},
		{10003, 10, "HB_MONEYLINE", PeriodFullTime},
		{10004, 10, "HB_HANDICAP", PeriodFullTime},
		{10005, 10, "HB_TOTAL_GOALS", PeriodFullTime},
		{10006, 10, "HB_TOTAL_GOALS", PeriodHalfTime},
		{10007, 10, "HB_HOME_TOTALS", PeriodHalfTime},
		{10008, 10, "HB_AWAY_TOTALS", PeriodHalfTime},
		{10009, 10, "HB_HT_1X2", PeriodHalfTime},
		{10010, 10, "HB_HOME_TOTALS", PeriodFullTime},
		{10011, 10, "HB_AWAY_TOTALS", PeriodFullTime},
		{10012, 10, "HB_DNB", PeriodFullTime},
		{10013, 10, "HB_DOUBLE_CHANCE", PeriodFullTime},
		{10014, 10, "HB_ODD_EVEN", PeriodFullTime},
		{10015, 10, "HB_WINNING_MARGIN", PeriodFullTime},

		// Sport 11: Baseball (7 markets: 11001..11007)
		{11001, 11, "BS_MONEYLINE", PeriodFullTime},
		{11002, 11, "BS_RUN_LINE", PeriodFullTime},
		{11003, 11, "BS_TOTAL_RUNS", PeriodFullTime},
		{11004, 11, "BS_F5_MONEYLINE", "F5"},
		{11005, 11, "BS_F5_TOTAL", "F5"},
		{11006, 11, "BS_ODD_EVEN", PeriodFullTime},
		{11007, 11, "BS_F5_RUN_LINE", "F5"},

		// Sport 13: Table Tennis (11 markets: 13001..13011)
		{13001, 13, "TT_MATCH_WINNER", PeriodFullTime},
		{13002, 13, "TT_GAME_WINNER", "GAME1"},
		{13003, 13, "TT_GAME_WINNER", "GAME2"},
		{13004, 13, "TT_GAME_WINNER", "GAME3"},
		{13005, 13, "TT_GAME_WINNER", "GAME4"},
		{13006, 13, "TT_GAME_WINNER", "GAME5"},
		{13007, 13, "TT_TOTAL_POINTS", PeriodFullTime},
		{13008, 13, "TT_POINT_HANDICAP", PeriodFullTime},
		{13009, 13, "TT_GAME_HANDICAP", PeriodFullTime},
		{13010, 13, "TT_CORRECT_SCORE", PeriodFullTime},
		{13011, 13, "TT_ODD_EVEN", PeriodFullTime},
	}

	all := ListCanonicalMarketCatalog(0)
	if len(all) != len(golden) {
		t.Fatalf("full golden snapshot drift: catalog has %d definitions, golden snapshot has %d (update snapshot only when adding new permanent IDs)", len(all), len(golden))
	}
	if len(canonicalMarketIDRegistry) != len(golden) {
		t.Fatalf("static registry drift: canonicalMarketIDRegistry has %d entries, golden snapshot has %d", len(canonicalMarketIDRegistry), len(golden))
	}

	for _, g := range golden {
		gotID, ok := LookupMarketID(g.sport, g.code, g.period)
		if !ok || gotID != g.id {
			t.Fatalf("IMMUTABILITY VIOLATION: LookupMarketID(%d, %s, %s) = (%d, %v), golden = %d", g.sport, g.code, g.period, gotID, ok, g.id)
		}
		def, ok := LookupMarketByID(g.id)
		if !ok || def.CanonicalMarketID != g.id || def.SportID != g.sport || def.MarketCode != g.code || def.Period != g.period {
			t.Fatalf("IMMUTABILITY VIOLATION: LookupMarketByID(%d) returned %+v", g.id, def)
		}
		catDef, ok := GetMarketDefinition(g.sport, g.code, g.period)
		if !ok || catDef.CanonicalMarketID != g.id {
			t.Fatalf("IMMUTABILITY VIOLATION: GetMarketDefinition(%d, %s, %s) has ID %d (ok=%v), golden = %d", g.sport, g.code, g.period, catDef.CanonicalMarketID, ok, g.id)
		}
	}

	// Prove FT, HT, and 2H Total Goals are distinct permanent IDs (cannot be confused)
	ftID, _ := LookupMarketID(1, "FB_TOTAL_GOALS", PeriodFullTime)
	htID, _ := LookupMarketID(1, "FB_TOTAL_GOALS", PeriodHalfTime)
	shID, _ := LookupMarketID(1, "FB_TOTAL_GOALS", PeriodSecondHalf)
	if ftID == htID || ftID == shID || htID == shID {
		t.Fatalf("FT (%d), HT (%d), and 2H (%d) FB_TOTAL_GOALS must have distinct permanent IDs", ftID, htID, shID)
	}

	// Prove alias "1H" resolves identically to "HT" (1012), never FT (1004)
	if aliasID, ok := LookupMarketID(1, "FB_TOTAL_GOALS", "1H"); !ok || aliasID != htID {
		t.Fatalf("expected 1H alias to resolve to HT ID %d, got %d (ok=%v)", htID, aliasID, ok)
	}
}

func TestCanonicalMarketIDs_RejectsMutationRemovalCollisionAndRetiredReuse(t *testing.T) {
	// 1. Re-registering an existing static market (FB_TOTAL_GOALS / FT = 1004) with a different ID MUST panic.
	assertPanics(t, "mutate static market ID", "cannot change or remove registered canonical_market_id", func() {
		RegisterDefinition(MarketDefinition{
			CanonicalMarketID: 1999,
			SportID:           1,
			MarketCode:        "FB_TOTAL_GOALS",
			MarketName:        "Total Goals",
			Period:            PeriodFullTime,
			Status:            MarketStatusActive,
		})
	})

	// 2. Re-registering an existing static market with ID 0 (attempting to remove/zero its ID) MUST panic.
	assertPanics(t, "remove static market ID", "cannot change or remove registered canonical_market_id", func() {
		RegisterDefinition(MarketDefinition{
			CanonicalMarketID: 0,
			SportID:           1,
			MarketCode:        "FB_TOTAL_GOALS",
			MarketName:        "Total Goals",
			Period:            PeriodFullTime,
			Status:            MarketStatusActive,
		})
	})

	// 3. Verify LookupMarketID, LookupMarketByID, and GetMarketDefinition STILL agree on 1004 (never split-brain).
	id, ok := LookupMarketID(1, "FB_TOTAL_GOALS", PeriodFullTime)
	if !ok || id != 1004 {
		t.Fatalf("expected LookupMarketID(1, FB_TOTAL_GOALS, FT) == 1004, got %d (ok=%v)", id, ok)
	}
	if _, leaked := LookupMarketByID(1999); leaked {
		t.Fatal("failed re-registration must not leak ID 1999 into LookupMarketByID")
	}
	catDef, ok := GetMarketDefinition(1, "FB_TOTAL_GOALS", PeriodFullTime)
	if !ok || catDef.CanonicalMarketID != 1004 {
		t.Fatalf("expected catalogue entry to remain 1004, got %+v", catDef)
	}

	// 4. Registering ANY market without a permanent entry in canonicalMarketIDRegistry MUST panic
	// (even if a positive CanonicalMarketID is passed).
	assertPanics(t, "unmanifested market registration", "without an explicit permanent entry in canonicalMarketIDRegistry", func() {
		RegisterDefinition(MarketDefinition{
			CanonicalMarketID: 1997,
			SportID:           1,
			MarketCode:        "FB_EPHEMERAL_OUTSIDE_MANIFEST",
			MarketName:        "Ephemeral Outside Manifest",
			Period:            PeriodFullTime,
			Status:            MarketStatusActive,
		})
	})

	// 5. Registering a manifest entry that collides with an already-assigned ID (1004) MUST panic.
	collideKey := defKey(1, "FB_COLLIDING_NEW_MARKET", PeriodFullTime)
	catalogueMu.Lock()
	canonicalMarketIDRegistry[collideKey] = 1004
	catalogueMu.Unlock()
	t.Cleanup(func() {
		catalogueMu.Lock()
		delete(canonicalMarketIDRegistry, collideKey)
		catalogueMu.Unlock()
	})
	assertPanics(t, "duplicate ID collision", "duplicate canonical_market_id 1004", func() {
		RegisterDefinition(MarketDefinition{
			CanonicalMarketID: 1004,
			SportID:           1,
			MarketCode:        "FB_COLLIDING_NEW_MARKET",
			MarketName:        "Colliding Market",
			Period:            PeriodFullTime,
			Status:            MarketStatusActive,
		})
	})

	// 6. Reusing a permanently retired ID MUST panic even if present in the manifest.
	retiredID := 1995
	retiredAttemptKey := defKey(1, "FB_REUSE_RETIRED_ATTEMPT", PeriodFullTime)
	catalogueMu.Lock()
	retiredCanonicalMarketIDs[retiredID] = "1:FB_RETIRED_LEGACY_TEST:FT"
	canonicalMarketIDRegistry[retiredAttemptKey] = retiredID
	catalogueMu.Unlock()
	t.Cleanup(func() {
		catalogueMu.Lock()
		delete(retiredCanonicalMarketIDs, retiredID)
		delete(canonicalMarketIDRegistry, retiredAttemptKey)
		catalogueMu.Unlock()
	})
	if !IsRetiredCanonicalMarketID(retiredID) {
		t.Fatalf("expected IsRetiredCanonicalMarketID(%d) == true", retiredID)
	}
	assertPanics(t, "reuse retired ID", "cannot reuse retired canonical_market_id 1995", func() {
		RegisterDefinition(MarketDefinition{
			CanonicalMarketID: retiredID,
			SportID:           1,
			MarketCode:        "FB_REUSE_RETIRED_ATTEMPT",
			MarketName:        "Reuse Retired Attempt",
			Period:            PeriodFullTime,
			Status:            MarketStatusActive,
		})
	})
}

func TestCanonicalMarketIDs_AddingNewDefinitionDoesNotRenumberExistingIDs(t *testing.T) {
	beforeFT, _ := LookupMarketID(1, "FB_TOTAL_GOALS", PeriodFullTime)
	beforeHT, _ := LookupMarketID(1, "FB_TOTAL_GOALS", PeriodHalfTime)

	// Simulate adding a brand-new manifest entry with a new explicit ID in the Football range
	testID := 1998
	testKey := defKey(1, "FB_TEST_IMMUTABILITY_TEMP", PeriodFullTime)
	catalogueMu.Lock()
	canonicalMarketIDRegistry[testKey] = testID
	catalogueMu.Unlock()
	RegisterDefinition(MarketDefinition{
		CanonicalMarketID: testID,
		SportID:           1,
		MarketCode:        "FB_TEST_IMMUTABILITY_TEMP",
		MarketName:        "Test Immutability Temp",
		Period:            PeriodFullTime,
		Status:            MarketStatusActive,
	})
	t.Cleanup(func() {
		catalogueMu.Lock()
		delete(canonicalMarketIDRegistry, testKey)
		delete(catalogue, testKey)
		delete(registeredIDToKey, testID)
		catalogueMu.Unlock()
	})

	afterFT, _ := LookupMarketID(1, "FB_TOTAL_GOALS", PeriodFullTime)
	afterHT, _ := LookupMarketID(1, "FB_TOTAL_GOALS", PeriodHalfTime)
	if beforeFT != afterFT || beforeHT != afterHT {
		t.Fatalf("adding a new definition changed existing IDs: FT %d->%d, HT %d->%d", beforeFT, afterFT, beforeHT, afterHT)
	}
}

func TestParseLineFromSpecifierAndExactComparison(t *testing.T) {
	l1, ok := ParseLineFromSpecifier("total=2.5")
	if !ok || l1 == nil || !LinesEqualExact(*l1, 2.5) {
		t.Fatalf("expected 2.5 from total=2.5, got %v (ok=%v)", l1, ok)
	}
	if LinesEqualExact(2.5, 1.5) {
		t.Fatal("expected 2.5 != 1.5")
	}
	if !LinesEqualExact(2.25, 2.25000) {
		t.Fatal("expected 2.25 == 2.25000")
	}
}
