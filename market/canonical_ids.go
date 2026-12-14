package market

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// CanonicalMarketCatalogVersion identifies the immutable canonical market ID catalog release.
const CanonicalMarketCatalogVersion = "2026-12-14.v1"

var registeredIDToKey = make(map[int]string)

// retiredCanonicalMarketIDs permanently reserves any deprecated/removed canonical_market_id
// so it can never be reassigned to a different market definition.
var retiredCanonicalMarketIDs = map[int]string{}

// canonicalMarketIDRegistry is the EXPLICIT, PERMANENT, IMMUTABLE mapping of
// (sport_id, canonical_market_code, period) -> permanent G-Sports canonical_market_id.
//
// Rules:
//  1. IDs are assigned explicitly using sport-scoped ranges (sport_id * 1000 + slot).
//  2. IDs are NEVER derived from slice index, registration order, DB auto-increment, or upstream IDs.
//  3. Once assigned, an ID MUST NEVER be changed or reused (deprecated markets remain reserved forever).
//  4. All lines (e.g. Over/Under 0.5..6.5) under one (sport_id, market_code, period) share its ID.
var canonicalMarketIDRegistry = map[string]int{
	// Sport 1: Football (1001..1999)
	defKey(1, "FB_1X2", PeriodFullTime):                  1001,
	defKey(1, "FB_1X2_2UP", PeriodFullTime):              1002,
	defKey(1, "FB_1X2_1UP", PeriodFullTime):              1003,
	defKey(1, "FB_TOTAL_GOALS", PeriodFullTime):          1004,
	defKey(1, "FB_BTTS", PeriodFullTime):                 1005,
	defKey(1, "FB_DOUBLE_CHANCE", PeriodFullTime):        1006,
	defKey(1, "FB_DNB", PeriodFullTime):                  1007,
	defKey(1, "FB_ASIAN_HANDICAP", PeriodFullTime):       1008,
	defKey(1, "FB_EUROPEAN_HANDICAP", PeriodFullTime):    1009,
	defKey(1, "FB_CORRECT_SCORE", PeriodFullTime):        1010,
	defKey(1, "FB_HT_1X2", PeriodHalfTime):               1011,
	defKey(1, "FB_TOTAL_GOALS", PeriodHalfTime):          1012,
	defKey(1, "FB_2H_1X2", PeriodSecondHalf):             1013,
	defKey(1, "FB_TOTAL_GOALS", PeriodSecondHalf):        1014,
	defKey(1, "FB_HT_FT", PeriodFullTime):                1015,
	defKey(1, "FB_ODD_EVEN", PeriodFullTime):             1016,
	defKey(1, "FB_CLEAN_SHEET", PeriodFullTime):          1017,
	defKey(1, "FB_WIN_TO_NIL", PeriodFullTime):           1018,
	defKey(1, "FB_HOME_TOTALS", PeriodFullTime):          1019,
	defKey(1, "FB_AWAY_TOTALS", PeriodFullTime):          1020,
	defKey(1, "FB_HT_BTTS", PeriodHalfTime):              1021,
	defKey(1, "FB_HT_DOUBLE_CHANCE", PeriodHalfTime):     1022,
	defKey(1, "FB_HT_DNB", PeriodHalfTime):               1023,
	defKey(1, "FB_HT_ASIAN_HANDICAP", PeriodHalfTime):    1024,
	defKey(1, "FB_HT_EUROPEAN_HCP", PeriodHalfTime):      1025,
	defKey(1, "FB_HT_CORRECT_SCORE", PeriodHalfTime):     1026,
	defKey(1, "FB_HT_CLEAN_SHEET", PeriodHalfTime):       1027,
	defKey(1, "FB_HT_WIN_TO_NIL", PeriodHalfTime):        1028,
	defKey(1, "FB_HOME_TOTALS_HT", PeriodHalfTime):       1029,
	defKey(1, "FB_AWAY_TOTALS_HT", PeriodHalfTime):       1030,
	defKey(1, "FB_EXACT_GOALS", PeriodFullTime):          1031,
	defKey(1, "FB_EXACT_GOALS_HT", PeriodHalfTime):       1032,
	defKey(1, "FB_GOAL_RANGE", PeriodFullTime):           1033,
	defKey(1, "FB_GOAL_RANGE_HT", PeriodHalfTime):        1034,
	defKey(1, "FB_HOME_EXACT_GOALS", PeriodFullTime):     1035,
	defKey(1, "FB_AWAY_EXACT_GOALS", PeriodFullTime):     1036,
	defKey(1, "FB_HOME_ODD_EVEN", PeriodFullTime):        1037,
	defKey(1, "FB_AWAY_ODD_EVEN", PeriodFullTime):        1038,
	defKey(1, "FB_HT_ODD_EVEN", PeriodHalfTime):          1039,
	defKey(1, "FB_HIGHEST_SCORING_HALF", PeriodFullTime): 1040,
	defKey(1, "FB_HOME_HIGHEST_HALF", PeriodFullTime):    1041,
	defKey(1, "FB_AWAY_HIGHEST_HALF", PeriodFullTime):    1042,
	defKey(1, "FB_WIN_BOTH_HALVES", PeriodFullTime):      1043,
	defKey(1, "FB_SCORE_BOTH_HALVES", PeriodFullTime):    1044,
	defKey(1, "FB_TO_WIN_EITHER_HALF", PeriodFullTime):   1045,
	defKey(1, "FB_MULTI_GOALS", PeriodFullTime):          1046,
	defKey(1, "FB_RESULT_BTTS", PeriodFullTime):          1047,
	defKey(1, "FB_RESULT_TOTALS", PeriodFullTime):        1048,
	defKey(1, "FB_BTTS_TOTALS", PeriodFullTime):          1049,
	defKey(1, "FB_CORNERS_1X2", PeriodFullTime):          1050,
	defKey(1, "FB_CORNERS_TOTAL", PeriodFullTime):        1051,
	defKey(1, "FB_CARDS_TOTAL", PeriodFullTime):          1052,
	defKey(1, "FB_2H_BTTS", PeriodSecondHalf):            1053,
	defKey(1, "FB_CORNERS_ODD_EVEN", PeriodFullTime):     1054,
	defKey(1, "FB_CARDS_ODD_EVEN", PeriodFullTime):       1055,
	defKey(1, "FB_CARDS_1X2", PeriodFullTime):            1056,
	defKey(1, "FB_HT_CORNERS_TOTAL", PeriodHalfTime):     1057,

	// Sport 2: Basketball (2001..2999)
	defKey(2, "BB_MONEYLINE", PeriodFullTime):      2001,
	defKey(2, "BB_SPREAD", PeriodFullTime):         2002,
	defKey(2, "BB_TOTAL_POINTS", PeriodFullTime):   2003,
	defKey(2, "BB_TOTAL_POINTS", PeriodHalfTime):   2004,
	defKey(2, "BB_1H_WINNER", PeriodHalfTime):      2005,
	defKey(2, "BB_QUARTER_WINNER", PeriodQuarter1): 2006,
	defKey(2, "BB_QUARTER_WINNER", PeriodQuarter2): 2007,
	defKey(2, "BB_QUARTER_WINNER", PeriodQuarter3): 2008,
	defKey(2, "BB_QUARTER_WINNER", PeriodQuarter4): 2009,
	defKey(2, "BB_QUARTER_TOTALS", PeriodQuarter1): 2010,
	defKey(2, "BB_QUARTER_TOTALS", PeriodQuarter2): 2011,
	defKey(2, "BB_QUARTER_TOTALS", PeriodQuarter3): 2012,
	defKey(2, "BB_QUARTER_TOTALS", PeriodQuarter4): 2013,
	defKey(2, "BB_1H_SPREAD", PeriodHalfTime):      2014,
	defKey(2, "BB_ODD_EVEN", PeriodFullTime):       2015,
	defKey(2, "BB_QUARTER_SPREAD", PeriodQuarter1): 2016,
	defKey(2, "BB_QUARTER_SPREAD", PeriodQuarter2): 2017,
	defKey(2, "BB_QUARTER_SPREAD", PeriodQuarter3): 2018,
	defKey(2, "BB_QUARTER_SPREAD", PeriodQuarter4): 2019,

	// Sport 3: Tennis (3001..3999)
	defKey(3, "TN_MATCH_WINNER", PeriodFullTime):      3001,
	defKey(3, "TN_SET_WINNER", PeriodSet1):            3002,
	defKey(3, "TN_SET_WINNER", PeriodSet2):            3003,
	defKey(3, "TN_SET_WINNER", PeriodSet3):            3004,
	defKey(3, "TN_SET_WINNER", PeriodSet4):            3005,
	defKey(3, "TN_SET_WINNER", PeriodSet5):            3006,
	defKey(3, "TN_TOTAL_GAMES", PeriodFullTime):       3007,
	defKey(3, "TN_GAME_HANDICAP", PeriodFullTime):     3008,
	defKey(3, "TN_SET_HANDICAP", PeriodFullTime):      3009,
	defKey(3, "TN_CORRECT_SET_SCORE", PeriodFullTime): 3010,

	// Sport 4: Ice Hockey (4001..4999)
	defKey(4, "IH_REGULATION_1X2", PeriodFullTime):         4001,
	defKey(4, "IH_MONEYLINE", PeriodFullTime):              4002,
	defKey(4, "IH_PUCK_LINE", PeriodFullTime):              4003,
	defKey(4, "IH_TOTAL_GOALS", PeriodFullTime):            4004,
	defKey(4, "IH_PERIOD_1X2", PeriodPeriod1):              4005,
	defKey(4, "IH_PERIOD_TOTALS", PeriodPeriod1):           4006,
	defKey(4, "IH_PERIOD_1X2", PeriodPeriod2):              4007,
	defKey(4, "IH_PERIOD_1X2", PeriodPeriod3):              4008,
	defKey(4, "IH_PERIOD_TOTALS", PeriodPeriod2):           4009,
	defKey(4, "IH_PERIOD_TOTALS", PeriodPeriod3):           4010,
	defKey(4, "IH_ODD_EVEN", PeriodFullTime):               4011,
	defKey(4, "IH_TEAM_TOTALS", PeriodFullTime):            4012,
	defKey(4, "IH_HOME_TOTALS", PeriodFullTime):            4013,
	defKey(4, "IH_AWAY_TOTALS", PeriodFullTime):            4014,
	defKey(4, "IH_HIGHEST_SCORING_PERIOD", PeriodFullTime): 4015,

	// Sport 5: Volleyball (5001..5999)
	defKey(5, "VB_MATCH_WINNER", PeriodFullTime):      5001,
	defKey(5, "VB_SET_WINNER", PeriodSet1):            5002,
	defKey(5, "VB_SET_WINNER", PeriodSet2):            5003,
	defKey(5, "VB_SET_WINNER", PeriodSet3):            5004,
	defKey(5, "VB_SET_WINNER", PeriodSet4):            5005,
	defKey(5, "VB_SET_WINNER", PeriodSet5):            5006,
	defKey(5, "VB_TOTAL_POINTS", PeriodFullTime):      5007,
	defKey(5, "VB_SET_HANDICAP", PeriodFullTime):      5008,
	defKey(5, "VB_POINT_HANDICAP", PeriodFullTime):    5009,
	defKey(5, "VB_CORRECT_SET_SCORE", PeriodFullTime): 5010,
	defKey(5, "VB_ODD_EVEN", PeriodFullTime):          5011,

	// Sport 6: MMA (6001..6999)
	defKey(6, "MM_FIGHT_WINNER", PeriodFullTime):      6001,
	defKey(6, "MM_METHOD_OF_VICTORY", PeriodFullTime): 6002,
	defKey(6, "MM_TOTAL_ROUNDS", PeriodFullTime):      6003,
	defKey(6, "MM_GOES_DISTANCE", PeriodFullTime):     6004,

	// Sport 7: Rugby (7001..7999)
	defKey(7, "RB_1X2", PeriodFullTime):          7001,
	defKey(7, "RB_MONEYLINE", PeriodFullTime):    7002,
	defKey(7, "RB_HANDICAP", PeriodFullTime):     7003,
	defKey(7, "RB_TOTAL_POINTS", PeriodFullTime): 7004,
	defKey(7, "RB_HT_1X2", PeriodHalfTime):       7005,
	defKey(7, "RB_TOTAL_TRIES", PeriodFullTime):  7006,

	// Sport 8: Cricket (8001..8999)
	defKey(8, "CK_1X2", PeriodFullTime):           8001,
	defKey(8, "CK_DNB", PeriodFullTime):           8002,
	defKey(8, "CK_DOUBLE_CHANCE", PeriodFullTime): 8003,
	defKey(8, "CK_MATCH_WINNER", PeriodFullTime):  8004,
	defKey(8, "CK_TEAM_RUNS", PeriodFullTime):     8005,
	defKey(8, "CK_MOST_SIXES", PeriodFullTime):    8006,
	defKey(8, "CK_MOST_FOURS", PeriodFullTime):    8007,

	// Sport 9: American Football (9001..9999)
	defKey(9, "AF_MONEYLINE", PeriodFullTime):      9001,
	defKey(9, "AF_SPREAD", PeriodFullTime):         9002,
	defKey(9, "AF_TOTAL_POINTS", PeriodFullTime):   9003,
	defKey(9, "AF_QUARTER_WINNER", PeriodQuarter1): 9004,
	defKey(9, "AF_TOTAL_POINTS", PeriodHalfTime):   9005,
	defKey(9, "AF_QUARTER_WINNER", PeriodQuarter2): 9006,
	defKey(9, "AF_QUARTER_WINNER", PeriodQuarter3): 9007,
	defKey(9, "AF_QUARTER_WINNER", PeriodQuarter4): 9008,
	defKey(9, "AF_1H_WINNER", PeriodHalfTime):      9009,
	defKey(9, "AF_1H_SPREAD", PeriodHalfTime):      9010,
	defKey(9, "AF_ODD_EVEN", PeriodFullTime):       9011,
	defKey(9, "AF_TEAM_TOTALS", PeriodFullTime):    9012,
	defKey(9, "AF_HOME_TOTALS", PeriodFullTime):    9013,
	defKey(9, "AF_AWAY_TOTALS", PeriodFullTime):    9014,

	// Sport 10: Handball (10001..10999)
	defKey(10, "HB_1X2", PeriodFullTime):            10001,
	defKey(10, "HB_1X2", PeriodHalfTime):            10002,
	defKey(10, "HB_MONEYLINE", PeriodFullTime):      10003,
	defKey(10, "HB_HANDICAP", PeriodFullTime):       10004,
	defKey(10, "HB_TOTAL_GOALS", PeriodFullTime):    10005,
	defKey(10, "HB_TOTAL_GOALS", PeriodHalfTime):    10006,
	defKey(10, "HB_HOME_TOTALS", PeriodHalfTime):    10007,
	defKey(10, "HB_AWAY_TOTALS", PeriodHalfTime):    10008,
	defKey(10, "HB_HT_1X2", PeriodHalfTime):         10009,
	defKey(10, "HB_HOME_TOTALS", PeriodFullTime):    10010,
	defKey(10, "HB_AWAY_TOTALS", PeriodFullTime):    10011,
	defKey(10, "HB_DNB", PeriodFullTime):            10012,
	defKey(10, "HB_DOUBLE_CHANCE", PeriodFullTime):  10013,
	defKey(10, "HB_ODD_EVEN", PeriodFullTime):       10014,
	defKey(10, "HB_WINNING_MARGIN", PeriodFullTime): 10015,

	// Sport 11: Baseball (11001..11999)
	defKey(11, "BS_MONEYLINE", PeriodFullTime):  11001,
	defKey(11, "BS_RUN_LINE", PeriodFullTime):   11002,
	defKey(11, "BS_TOTAL_RUNS", PeriodFullTime): 11003,
	defKey(11, "BS_F5_MONEYLINE", "F5"):         11004,
	defKey(11, "BS_F5_TOTAL", "F5"):             11005,
	defKey(11, "BS_ODD_EVEN", PeriodFullTime):   11006,
	defKey(11, "BS_F5_RUN_LINE", "F5"):          11007,

	// Sport 13: Table Tennis (13001..13999)
	defKey(13, "TT_MATCH_WINNER", PeriodFullTime):   13001,
	defKey(13, "TT_GAME_WINNER", "GAME1"):           13002,
	defKey(13, "TT_GAME_WINNER", "GAME2"):           13003,
	defKey(13, "TT_GAME_WINNER", "GAME3"):           13004,
	defKey(13, "TT_GAME_WINNER", "GAME4"):           13005,
	defKey(13, "TT_GAME_WINNER", "GAME5"):           13006,
	defKey(13, "TT_TOTAL_POINTS", PeriodFullTime):   13007,
	defKey(13, "TT_POINT_HANDICAP", PeriodFullTime): 13008,
	defKey(13, "TT_GAME_HANDICAP", PeriodFullTime):  13009,
	defKey(13, "TT_CORRECT_SCORE", PeriodFullTime):  13010,
	defKey(13, "TT_ODD_EVEN", PeriodFullTime):       13011,
}

func init() {
	seen := make(map[int]string, len(canonicalMarketIDRegistry))
	for key, id := range canonicalMarketIDRegistry {
		if id <= 0 {
			panic(fmt.Sprintf("invalid non-positive canonical_market_id %d for %s", id, key))
		}
		if retiredKey, isRetired := retiredCanonicalMarketIDs[id]; isRetired {
			panic(fmt.Sprintf("canonical_market_id %d for %s collides with retired ID reserved for %s", id, key, retiredKey))
		}
		if prev, exists := seen[id]; exists {
			panic(fmt.Sprintf("duplicate canonical_market_id %d for %s and %s", id, prev, key))
		}
		seen[id] = key
	}
}

// IsRetiredCanonicalMarketID reports whether canonicalMarketID is permanently retired and reserved.
func IsRetiredCanonicalMarketID(canonicalMarketID int) bool {
	if canonicalMarketID <= 0 {
		return false
	}
	catalogueMu.RLock()
	defer catalogueMu.RUnlock()
	_, ok := retiredCanonicalMarketIDs[canonicalMarketID]
	return ok
}

// NormalizeCanonicalPeriod normalizes common period aliases (e.g. "1H" -> "HT") for registry lookups.
func NormalizeCanonicalPeriod(period string) string {
	p := strings.ToUpper(strings.TrimSpace(period))
	switch p {
	case "", "FULL_TIME", "FULLTIME", "90M":
		return PeriodFullTime
	case "1H", "1HT", "HALF_TIME", "HALFTIME", "FIRST_HALF":
		return PeriodHalfTime
	case "2HT", "SECOND_HALF":
		return PeriodSecondHalf
	default:
		return p
	}
}

// LookupMarketID returns the permanent G-Sports canonical_market_id for (sportID, marketCode, period).
// Period is required to disambiguate markets like FB_TOTAL_GOALS across FT, HT, and 2H.
func LookupMarketID(sportID int, marketCode, period string) (int, bool) {
	if sportID <= 0 || strings.TrimSpace(marketCode) == "" {
		return 0, false
	}
	normPeriod := NormalizeCanonicalPeriod(period)
	key := defKey(sportID, marketCode, normPeriod)
	if id, ok := canonicalMarketIDRegistry[key]; ok {
		return id, true
	}
	catalogueMu.RLock()
	defer catalogueMu.RUnlock()
	if def, ok := catalogue[key]; ok && def.CanonicalMarketID > 0 {
		return def.CanonicalMarketID, true
	}
	return 0, false
}

// LookupMarketByID resolves a permanent G-Sports canonical_market_id back to its MarketDefinition.
func LookupMarketByID(canonicalMarketID int) (MarketDefinition, bool) {
	if canonicalMarketID <= 0 {
		return MarketDefinition{}, false
	}
	catalogueMu.RLock()
	defer catalogueMu.RUnlock()
	key, ok := registeredIDToKey[canonicalMarketID]
	if !ok {
		return MarketDefinition{}, false
	}
	def, found := catalogue[key]
	return def, found
}

// ListCanonicalMarketCatalog returns all registered canonical market definitions (optionally filtered
// by sportID > 0), deterministically ordered by CanonicalMarketID.
func ListCanonicalMarketCatalog(sportID int) []MarketDefinition {
	catalogueMu.RLock()
	defer catalogueMu.RUnlock()
	out := make([]MarketDefinition, 0, len(catalogue))
	for _, def := range catalogue {
		if sportID > 0 && def.SportID != sportID {
			continue
		}
		if def.CanonicalMarketID <= 0 {
			continue
		}
		out = append(out, def)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CanonicalMarketID < out[j].CanonicalMarketID
	})
	return out
}

// ParseLineFromSpecifier extracts a deterministic numeric line from normalized specifiers
// such as "total=2.5", "hcp=-1.5", "line=0.5". Returns (nil, false) if no line token is present.
func ParseLineFromSpecifier(specifier string) (*float64, bool) {
	spec := strings.TrimSpace(specifier)
	if spec == "" {
		return nil, false
	}
	for _, part := range strings.Split(spec, "|") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(kv[0]))
		if k == "total" || k == "hcp" || k == "handicap" || k == "line" || k == "spread" {
			v, err := strconv.ParseFloat(strings.TrimSpace(kv[1]), 64)
			if err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
				return &v, true
			}
		}
	}
	return nil, false
}

// LinesEqualExact compares two sportsbook line values using integer 1/10000th ticks
// to avoid floating-point representation drift while rejecting any genuine line mismatch.
func LinesEqualExact(a, b float64) bool {
	if math.IsNaN(a) || math.IsNaN(b) || math.IsInf(a, 0) || math.IsInf(b, 0) {
		return false
	}
	return math.Round(a*10000) == math.Round(b*10000)
}
