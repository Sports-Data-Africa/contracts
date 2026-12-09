package betbuilder

import (
	"fmt"
	"math"
	"strings"
)

// ConflictResult summarizes exact set-theoretic validation over Z>=0 x Z>=0 scorelines.
type ConflictResult struct {
	Valid       bool   `json:"valid"`
	Code        string `json:"code,omitempty"`
	Reason      string `json:"reason,omitempty"`
	Conflicting []int  `json:"conflicting_indices,omitempty"`
}

var (
	approvedTotalLines = map[float64]bool{
		0.5: true, 1.5: true, 2.5: true, 3.5: true, 4.5: true, 5.5: true,
	}
	approvedTeamTotalLines = map[float64]bool{
		0.5: true, 1.5: true, 2.5: true, 3.5: true,
	}
)

// ApprovedMarkets returns a copy of the V1 Football Prematch allowlist metadata.
func ApprovedMarkets() map[string][]float64 {
	return map[string][]float64{
		"FB_1X2":           nil,
		"FB_DOUBLE_CHANCE": nil,
		"FB_TOTAL_GOALS":   {0.5, 1.5, 2.5, 3.5, 4.5, 5.5},
		"FB_BTTS":          nil,
		"FB_HOME_TOTALS":   {0.5, 1.5, 2.5, 3.5},
		"FB_AWAY_TOTALS":   {0.5, 1.5, 2.5, 3.5},
		"FB_CLEAN_SHEET":   nil,
		"FB_WIN_TO_NIL":    nil,
	}
}

// NormalizeSelectionCode maps accepted selection aliases to canonical codes
// matching contracts/market/rules_football.go. Returns ("", false) for unsupported selections.
func NormalizeSelectionCode(marketCode, rawSelection string) (string, bool) {
	mkt := strings.ToUpper(strings.TrimSpace(marketCode))
	sel := strings.ToUpper(strings.TrimSpace(rawSelection))

	switch mkt {
	case "FB_1X2":
		switch sel {
		case "1", "HOME":
			return "HOME", true
		case "X", "DRAW":
			return "DRAW", true
		case "2", "AWAY":
			return "AWAY", true
		}
	case "FB_DOUBLE_CHANCE":
		switch sel {
		case "1X", "HOME_OR_DRAW":
			return "1X", true
		case "12", "HOME_OR_AWAY":
			return "12", true
		case "X2", "DRAW_OR_AWAY":
			return "X2", true
		}
	case "FB_TOTAL_GOALS", "FB_HOME_TOTALS", "FB_AWAY_TOTALS":
		switch sel {
		case "OVER":
			return "OVER", true
		case "UNDER":
			return "UNDER", true
		default:
			if strings.HasPrefix(sel, "OVER") {
				return "OVER", true
			}
			if strings.HasPrefix(sel, "UNDER") {
				return "UNDER", true
			}
		}
	case "FB_BTTS":
		switch sel {
		case "YES", "GG":
			return "YES", true
		case "NO", "NG":
			return "NO", true
		}
	case "FB_CLEAN_SHEET":
		switch sel {
		case "1", "HOME", "HOME_YES", "YES_HOME":
			return "HOME", true
		case "2", "AWAY", "AWAY_YES", "YES_AWAY":
			return "AWAY", true
		}
	case "FB_WIN_TO_NIL":
		switch sel {
		case "1", "HOME", "HOME_YES", "YES_HOME":
			return "HOME", true
		case "2", "AWAY", "AWAY_YES", "YES_AWAY":
			return "AWAY", true
		}
	}
	return "", false
}

// ValidateAllowlistLeg enforces the strict V1 Football Prematch allowlist, period, selection, and .5 line constraints.
func ValidateAllowlistLeg(sportID int, leg LegSpec) (LegSpec, error) {
	if sportID != 1 {
		return leg, fmt.Errorf("%w: V1 supports Football (sport_id=1) only, got %d", ErrUnsupportedSport, sportID)
	}
	cp := leg
	cp.CanonicalMarketCode = strings.ToUpper(strings.TrimSpace(leg.CanonicalMarketCode))
	cp.Period = strings.ToUpper(strings.TrimSpace(leg.Period))
	if cp.Period == "" {
		cp.Period = "FT"
	}
	if cp.Period != "FT" {
		return cp, fmt.Errorf("%w: V1 supports FT period only, got %q", ErrUnsupportedPeriod, cp.Period)
	}

	normSel, ok := NormalizeSelectionCode(cp.CanonicalMarketCode, leg.SelectionCode)
	if !ok {
		// Distinguish unsupported market from unsupported selection.
		if _, known := ApprovedMarkets()[cp.CanonicalMarketCode]; !known {
			return cp, fmt.Errorf("%w: market %q is not in V1 Bet Builder allowlist", ErrUnsupportedMarket, cp.CanonicalMarketCode)
		}
		return cp, fmt.Errorf("%w: selection %q is unsupported for market %s", ErrUnsupportedSelection, leg.SelectionCode, cp.CanonicalMarketCode)
	}
	cp.SelectionCode = normSel

	switch cp.CanonicalMarketCode {
	case "FB_TOTAL_GOALS":
		if cp.LineValue == nil {
			return cp, fmt.Errorf("%w: FB_TOTAL_GOALS requires explicit line_value", ErrUnsupportedLine)
		}
		line := math.Round(*cp.LineValue*100) / 100
		if !approvedTotalLines[line] {
			return cp, fmt.Errorf("%w: total line %.2f is not in approved half-goal lines", ErrUnsupportedLine, *cp.LineValue)
		}
		cp.LineValue = &line
	case "FB_HOME_TOTALS", "FB_AWAY_TOTALS":
		if cp.LineValue == nil {
			return cp, fmt.Errorf("%w: %s requires explicit line_value", ErrUnsupportedLine, cp.CanonicalMarketCode)
		}
		line := math.Round(*cp.LineValue*100) / 100
		if !approvedTeamTotalLines[line] {
			return cp, fmt.Errorf("%w: team total line %.2f is not in approved half-goal lines", ErrUnsupportedLine, *cp.LineValue)
		}
		cp.LineValue = &line
	}

	lineStr := FormatLineCanonical(cp.LineValue, cp.Specifier)
	cp.LegID = ComputeLegID(cp.CanonicalFixtureID, cp.CanonicalMarketCode, cp.Period, cp.Specifier, lineStr, cp.SelectionCode)
	return cp, nil
}

// EvalScorePredicate evaluates the exact canonical outcome predicate of leg on score (h, a) in Z>=0^2.
// Must remain 100% consistent with contracts/market/rules_football.go.
func EvalScorePredicate(leg LegSpec, h, a int) (bool, error) {
	if h < 0 || a < 0 {
		return false, nil
	}
	normSel, ok := NormalizeSelectionCode(leg.CanonicalMarketCode, leg.SelectionCode)
	if !ok {
		return false, fmt.Errorf("%w: %s/%s", ErrUnsupportedSelection, leg.CanonicalMarketCode, leg.SelectionCode)
	}
	mkt := strings.ToUpper(strings.TrimSpace(leg.CanonicalMarketCode))
	switch mkt {
	case "FB_1X2":
		switch normSel {
		case "HOME":
			return h > a, nil
		case "DRAW":
			return h == a, nil
		case "AWAY":
			return a > h, nil
		}
	case "FB_DOUBLE_CHANCE":
		switch normSel {
		case "1X":
			return h >= a, nil
		case "12":
			return h != a, nil
		case "X2":
			return a >= h, nil
		}
	case "FB_TOTAL_GOALS":
		if leg.LineValue == nil {
			return false, ErrUnsupportedLine
		}
		tot := float64(h + a)
		if normSel == "OVER" {
			return tot > *leg.LineValue, nil
		}
		return tot < *leg.LineValue, nil
	case "FB_BTTS":
		if normSel == "YES" {
			return h >= 1 && a >= 1, nil
		}
		return h == 0 || a == 0, nil
	case "FB_HOME_TOTALS":
		if leg.LineValue == nil {
			return false, ErrUnsupportedLine
		}
		if normSel == "OVER" {
			return float64(h) > *leg.LineValue, nil
		}
		return float64(h) < *leg.LineValue, nil
	case "FB_AWAY_TOTALS":
		if leg.LineValue == nil {
			return false, ErrUnsupportedLine
		}
		if normSel == "OVER" {
			return float64(a) > *leg.LineValue, nil
		}
		return float64(a) < *leg.LineValue, nil
	case "FB_CLEAN_SHEET":
		if normSel == "HOME" {
			return a == 0, nil
		}
		return h == 0, nil
	case "FB_WIN_TO_NIL":
		if normSel == "HOME" {
			return h > 0 && a == 0, nil
		}
		return a > 0 && h == 0, nil
	}
	return false, fmt.Errorf("%w: %s", ErrUnsupportedMarket, mkt)
}

// buildSymbolicScorePartition constructs an exact finite quotient of the entire infinite
// scoreline domain Z>=0 x Z>=0. Because all V1 allowlisted thresholds satisfy threshold <= 5.5
// and all 1X2/DC comparisons depend only on sign(h - a), every cell above finiteBound (8)
// falls into one of these exact invariant equivalence classes:
//   - concrete (h, a) for 0 <= h <= 8, 0 <= a <= 8 (all exact scorelines including draws 0..8 and thresholds 0..5.5)
//   - tail rays along one fixed side: (h = 100, a = 0..8) and (h = 0..8, a = 100)
//   - tail rays where both teams exceed threshold: (h = 100, a = 99) -> h>a, (h = 100, a = 100) -> h==a, (h = 99, a = 100) -> h<a.
// Every V1 predicate is invariant within each equivalence class, so satisfaction across
// this finite set is mathematically equivalent to satisfaction over all of Z>=0 x Z>=0.
func buildSymbolicScorePartition() [][2]int {
	const finiteBound = 8
	const tailHigh = 100
	const tailMid = 99

	pts := make([][2]int, 0, (finiteBound+1)*(finiteBound+1)+2*(finiteBound+1)+3)
	for h := 0; h <= finiteBound; h++ {
		for a := 0; a <= finiteBound; a++ {
			pts = append(pts, [2]int{h, a})
		}
	}
	for a := 0; a <= finiteBound; a++ {
		pts = append(pts, [2]int{tailHigh, a})
	}
	for h := 0; h <= finiteBound; h++ {
		pts = append(pts, [2]int{h, tailHigh})
	}
	pts = append(pts,
		[2]int{tailHigh, tailMid},
		[2]int{tailHigh, tailHigh},
		[2]int{tailMid, tailHigh},
	)
	return pts
}

var symbolicPartition = buildSymbolicScorePartition()

// CheckConflictsAndRedundancy validates a Football Prematch Bet Builder leg list using exact
// symbolic outcome-set intersection and set-inclusion (redundancy) checks over Z>=0^2.
func CheckConflictsAndRedundancy(sportID int, legs []LegSpec) (ConflictResult, error) {
	if len(legs) < MinLegsPerGroup || len(legs) > MaxLegsPerGroup {
		return ConflictResult{
			Valid:  false,
			Code:   ErrInvalidLegCount.Error(),
			Reason: fmt.Sprintf("Bet Builder requires %d-%d selections", MinLegsPerGroup, MaxLegsPerGroup),
		}, fmt.Errorf("%w: got %d", ErrInvalidLegCount, len(legs))
	}

	normalized := make([]LegSpec, len(legs))
	seen := make(map[string]int, len(legs))
	for i, l := range legs {
		nl, err := ValidateAllowlistLeg(sportID, l)
		if err != nil {
			return ConflictResult{Valid: false, Code: "UNSUPPORTED_SELECTION", Reason: err.Error(), Conflicting: []int{i}}, err
		}
		if prevIdx, dup := seen[nl.LegID]; dup {
			return ConflictResult{
				Valid:       false,
				Code:        "DUPLICATE_SELECTION",
				Reason:      fmt.Sprintf("duplicate selection %s/%s", nl.CanonicalMarketCode, nl.SelectionCode),
				Conflicting: []int{prevIdx, i},
			}, fmt.Errorf("%w: %s", ErrDuplicateSelection, nl.LegID)
		}
		seen[nl.LegID] = i
		normalized[i] = nl
	}

	// Build truth table across the exact Z>=0^2 quotient.
	truth := make([][]bool, len(normalized))
	for i, nl := range normalized {
		row := make([]bool, len(symbolicPartition))
		for pIdx, pt := range symbolicPartition {
			ok, err := EvalScorePredicate(nl, pt[0], pt[1])
			if err != nil {
				return ConflictResult{Valid: false, Code: "UNSUPPORTED_SELECTION", Reason: err.Error(), Conflicting: []int{i}}, err
			}
			row[pIdx] = ok
		}
		truth[i] = row
	}

	// 1. Contradiction check: intersection of all legs' winning sets must be non-empty.
	jointNonEmpty := false
	for pIdx := range symbolicPartition {
		allTrue := true
		for i := range normalized {
			if !truth[i][pIdx] {
				allTrue = false
				break
			}
		}
		if allTrue {
			jointNonEmpty = true
			break
		}
	}
	if !jointNonEmpty {
		return ConflictResult{
			Valid:  false,
			Code:   "CONFLICTING_SELECTIONS",
			Reason: "Selected outcomes cannot all occur together in any valid final scoreline",
		}, ErrConflictingSelections
	}

	// 2. Redundancy check (set inclusion): if (intersect_{j != i} W_j) subseteq W_i, then leg i is implied
	// by the other legs (e.g. Home Win + 1X, or Over 2.5 + Over 1.5, or Home Win to Nil + Clean Sheet Home).
	for i := range normalized {
		implied := true
		for pIdx := range symbolicPartition {
			othersTrue := true
			for j := range normalized {
				if j == i {
					continue
				}
				if !truth[j][pIdx] {
					othersTrue = false
					break
				}
			}
			if othersTrue && !truth[i][pIdx] {
				implied = false
				break
			}
		}
		if implied {
			return ConflictResult{
				Valid:       false,
				Code:        "REDUNDANT_SELECTION",
				Reason:      fmt.Sprintf("Selection %s (%s) is already implied by your other selections", normalized[i].CanonicalMarketCode, normalized[i].SelectionCode),
				Conflicting: []int{i},
			}, ErrRedundantSelection
		}
	}

	return ConflictResult{Valid: true}, nil
}

// ComputeDisabledCandidates evaluates each candidate selection against already-selected legs
// and returns a map of candidate LegID -> rejection code ("DUPLICATE_SELECTION", "CONFLICTING_SELECTIONS", "REDUNDANT_SELECTION").
func ComputeDisabledCandidates(sportID int, selected []LegSpec, candidates []LegSpec) map[string]string {
	disabled := make(map[string]string)
	if len(selected) == 0 {
		for _, c := range candidates {
			nc, err := ValidateAllowlistLeg(sportID, c)
			if err != nil {
				disabled[nc.LegID] = "UNSUPPORTED_SELECTION"
			}
		}
		return disabled
	}

	normSelected := make([]LegSpec, 0, len(selected))
	for _, s := range selected {
		ns, err := ValidateAllowlistLeg(sportID, s)
		if err != nil {
			continue
		}
		normSelected = append(normSelected, ns)
	}
	if len(normSelected) == 0 {
		return disabled
	}

	for _, c := range candidates {
		nc, err := ValidateAllowlistLeg(sportID, c)
		if err != nil {
			disabled[nc.LegID] = "UNSUPPORTED_SELECTION"
			continue
		}
		testLegs := append(append([]LegSpec(nil), normSelected...), nc)
		res, checkErr := CheckConflictsAndRedundancy(sportID, testLegs)
		if checkErr != nil && res.Code != "" {
			disabled[nc.LegID] = res.Code
		}
	}
	return disabled
}
