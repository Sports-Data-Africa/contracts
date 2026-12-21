package market

import (
	"fmt"
	"strings"
	"time"
)

func init() {
	// Register Table Tennis (SportID 13) Rules
	Register(&TableTennisMatchWinnerRule{})
	Register(&TableTennisGameWinnerRule{GameNumber: 1, Period: "GAME1", MarketCode: "TT_GAME_WINNER"})
	Register(&TableTennisGameWinnerRule{GameNumber: 1, Period: "GAME1", MarketCode: "TT_MATCH_WINNER"})
	Register(&TableTennisGameWinnerRule{GameNumber: 1, Period: "SET1", MarketCode: "TT_GAME_WINNER"})
	Register(&TableTennisGameWinnerRule{GameNumber: 1, Period: "SET1", MarketCode: "TT_MATCH_WINNER"})
	Register(&TableTennisGameWinnerRule{GameNumber: 2, Period: "GAME2", MarketCode: "TT_GAME_WINNER"})
	Register(&TableTennisGameWinnerRule{GameNumber: 3, Period: "GAME3", MarketCode: "TT_GAME_WINNER"})
	Register(&TableTennisGameWinnerRule{GameNumber: 4, Period: "GAME4", MarketCode: "TT_GAME_WINNER"})
	Register(&TableTennisGameWinnerRule{GameNumber: 5, Period: "GAME5", MarketCode: "TT_GAME_WINNER"})
	Register(&TableTennisTotalPointsRule{})
	Register(&TableTennisPointHandicapRule{})
	Register(&TableTennisGameHandicapRule{})
	Register(&TableTennisCorrectScoreRule{})
	Register(&TableTennisOddEvenRule{})
}

// Table Tennis Match Winner (EVENT_END)
type TableTennisMatchWinnerRule struct{}

func (r *TableTennisMatchWinnerRule) Key() MarketRuleKey {
	return MarketRuleKey{SportID: 13, MarketCode: "TT_MATCH_WINNER", Period: PeriodFullTime, RuleVersion: 1}
}
func (r *TableTennisMatchWinnerRule) RequiredDomain() string { return DomainGames }
func (r *TableTennisMatchWinnerRule) Timing() string         { return TimingEventEnd }

func (r *TableTennisMatchWinnerRule) Evaluate(state CanonicalEventState, bet BetSelection) SettlementResult {
	if !state.IsFinished {
		return SettlementResult{Status: BetStatusOpen, Settled: false, Timing: TimingEventEnd, RequiredDomain: DomainGames}
	}
	hGames, aGames := state.Score.Home, state.Score.Away
	sel := strings.ToUpper(strings.TrimSpace(bet.SelectionCode))

	won := (sel == "1" || sel == "HOME") && hGames > aGames || (sel == "2" || sel == "AWAY") && aGames > hGames
	if won {
		return SettlementResult{Status: BetStatusWon, PayoutFactor: 1.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainGames, EvaluatedAt: time.Now()}
	}
	return SettlementResult{Status: BetStatusLost, PayoutFactor: 0.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainGames, EvaluatedAt: time.Now()}
}

// Game Winner (Game 1..5) (PERIOD_END)
type TableTennisGameWinnerRule struct {
	GameNumber int
	Period     string
	MarketCode string
}

func (r *TableTennisGameWinnerRule) Key() MarketRuleKey {
	code := r.MarketCode
	if code == "" {
		code = "TT_GAME_WINNER"
	}
	p := r.Period
	if p == "" {
		p = fmt.Sprintf("GAME%d", r.GameNumber)
	}
	return MarketRuleKey{SportID: 13, MarketCode: code, Period: p, RuleVersion: 1}
}
func (r *TableTennisGameWinnerRule) RequiredDomain() string { return DomainPoints }
func (r *TableTennisGameWinnerRule) Timing() string         { return TimingPeriodEnd }

func (r *TableTennisGameWinnerRule) Evaluate(state CanonicalEventState, bet BetSelection) SettlementResult {
	gKey := fmt.Sprintf("G%d", r.GameNumber)
	gScore, ok := state.PeriodScores[gKey]
	if !ok {
		gScore, ok = state.PeriodScores[fmt.Sprintf("%d", r.GameNumber)]
	}
	if !ok {
		gScore, ok = state.PeriodScores[fmt.Sprintf("SET%d", r.GameNumber)]
	}

	isGameDone := state.IsPeriodFinished[r.Period] || state.IsPeriodFinished[fmt.Sprintf("GAME%d", r.GameNumber)] || state.IsFinished

	if !ok {
		// Fail-closed: missing Game N score must NEVER fallback to match sets score
		return SettlementResult{
			Status:         BetStatusSettlementHold,
			Settled:        false,
			Reason:         fmt.Sprintf("Missing Game %d period score data for Table Tennis game winner", r.GameNumber),
			Timing:         TimingPeriodEnd,
			RequiredDomain: DomainPoints,
		}
	}

	if !isGameDone {
		return SettlementResult{Status: BetStatusOpen, Settled: false, Timing: TimingPeriodEnd, RequiredDomain: DomainPoints}
	}

	h, a := gScore.Home, gScore.Away
	sel := strings.ToUpper(strings.TrimSpace(bet.SelectionCode))

	won := (sel == "1" || sel == "HOME") && h > a || (sel == "2" || sel == "AWAY") && a > h
	if won {
		return SettlementResult{Status: BetStatusWon, PayoutFactor: 1.0, Settled: true, Timing: TimingPeriodEnd, RequiredDomain: DomainPoints, EvaluatedAt: time.Now()}
	}
	return SettlementResult{Status: BetStatusLost, PayoutFactor: 0.0, Settled: true, Timing: TimingPeriodEnd, RequiredDomain: DomainPoints, EvaluatedAt: time.Now()}
}

// Total Match Points (INSTANT_IRREVERSIBLE)
type TableTennisTotalPointsRule struct{}

func (r *TableTennisTotalPointsRule) Key() MarketRuleKey {
	return MarketRuleKey{SportID: 13, MarketCode: "TT_TOTAL_POINTS", Period: PeriodFullTime, RuleVersion: 1}
}
func (r *TableTennisTotalPointsRule) RequiredDomain() string { return DomainPoints }
func (r *TableTennisTotalPointsRule) Timing() string         { return TimingInstantIrreversible }

func sumTableTennisGamePoints(periodScores map[string]ScoreData) (homePts, awayPts int, ok bool) {
	count := 0
	for k, g := range periodScores {
		key := strings.ToUpper(strings.TrimSpace(k))
		switch key {
		case "G1", "G2", "G3", "G4", "G5", "G6", "G7",
			"GAME1", "GAME2", "GAME3", "GAME4", "GAME5", "GAME6", "GAME7",
			"S1", "S2", "S3", "S4", "S5", "S6", "S7",
			"SET1", "SET2", "SET3", "SET4", "SET5", "SET6", "SET7",
			"1", "2", "3", "4", "5", "6", "7",
			"P1", "P2", "P3", "P4", "P5", "P6", "P7":
			homePts += g.Home
			awayPts += g.Away
			count++
		}
	}
	return homePts, awayPts, count > 0
}

func (r *TableTennisTotalPointsRule) Evaluate(state CanonicalEventState, bet BetSelection) SettlementResult {
	hPts, aPts, hasGamePoints := sumTableTennisGamePoints(state.PeriodScores)
	if !hasGamePoints {
		if state.IsFinished {
			return SettlementResult{
				Status:         BetStatusManualReview,
				Settled:        false,
				Timing:         TimingEventEnd,
				Reason:         "Missing authoritative Table Tennis game point scores (fail-closed; FT game count excluded)",
				RequiredDomain: DomainPoints,
				EvaluatedAt:    time.Now(),
			}
		}
		return SettlementResult{Status: BetStatusOpen, Settled: false, Timing: TimingInstantIrreversible, RequiredDomain: DomainPoints}
	}
	totalPts := hPts + aPts

	line := 74.5
	if bet.Line != nil {
		line = *bet.Line
	}
	sel := strings.ToUpper(strings.TrimSpace(bet.SelectionCode))

	if sel == "OVER" && float64(totalPts) > line {
		return SettlementResult{Status: BetStatusWon, PayoutFactor: 1.0, Settled: true, Timing: TimingInstantIrreversible, Reason: fmt.Sprintf("Table Tennis points (%d) exceeded line (%.1f)", totalPts, line), RequiredDomain: DomainPoints, EvaluatedAt: time.Now()}
	}
	if sel == "UNDER" && float64(totalPts) > line {
		return SettlementResult{Status: BetStatusLost, PayoutFactor: 0.0, Settled: true, Timing: TimingInstantIrreversible, Reason: fmt.Sprintf("Table Tennis points (%d) exceeded line (%.1f)", totalPts, line), RequiredDomain: DomainPoints, EvaluatedAt: time.Now()}
	}

	if state.IsFinished {
		switch sel {
		case "OVER":
			if float64(totalPts) > line {
				return SettlementResult{Status: BetStatusWon, PayoutFactor: 1.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainPoints, EvaluatedAt: time.Now()}
			}
			return SettlementResult{Status: BetStatusLost, PayoutFactor: 0.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainPoints, EvaluatedAt: time.Now()}
		case "UNDER":
			if float64(totalPts) < line {
				return SettlementResult{Status: BetStatusWon, PayoutFactor: 1.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainPoints, EvaluatedAt: time.Now()}
			}
			return SettlementResult{Status: BetStatusLost, PayoutFactor: 0.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainPoints, EvaluatedAt: time.Now()}
		}
	}

	return SettlementResult{Status: BetStatusOpen, Settled: false, Timing: TimingInstantIrreversible, RequiredDomain: DomainPoints}
}

// Point Handicap (EVENT_END)
type TableTennisPointHandicapRule struct{}

func (r *TableTennisPointHandicapRule) Key() MarketRuleKey {
	return MarketRuleKey{SportID: 13, MarketCode: "TT_POINT_HANDICAP", Period: PeriodFullTime, RuleVersion: 1}
}
func (r *TableTennisPointHandicapRule) RequiredDomain() string { return DomainPoints }
func (r *TableTennisPointHandicapRule) Timing() string         { return TimingEventEnd }

func (r *TableTennisPointHandicapRule) Evaluate(state CanonicalEventState, bet BetSelection) SettlementResult {
	if !state.IsFinished {
		return SettlementResult{Status: BetStatusOpen, Settled: false, Timing: TimingEventEnd, RequiredDomain: DomainPoints}
	}
	hPts, aPts, hasGamePoints := sumTableTennisGamePoints(state.PeriodScores)
	if !hasGamePoints {
		return SettlementResult{
			Status:         BetStatusManualReview,
			Settled:        false,
			Timing:         TimingEventEnd,
			Reason:         "Missing authoritative Table Tennis game point scores for point handicap (fail-closed)",
			RequiredDomain: DomainPoints,
			EvaluatedAt:    time.Now(),
		}
	}

	spread := 0.0
	if bet.Line != nil {
		spread = *bet.Line
	}
	sel := strings.ToUpper(strings.TrimSpace(bet.SelectionCode))

	var diff float64
	if sel == "1" || sel == "HOME" {
		diff = (float64(hPts) + spread) - float64(aPts)
	} else {
		diff = (float64(aPts) + spread) - float64(hPts)
	}

	if diff > 0 {
		return SettlementResult{Status: BetStatusWon, PayoutFactor: 1.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainPoints, EvaluatedAt: time.Now()}
	} else if diff == 0 {
		return SettlementResult{Status: BetStatusPush, PayoutFactor: 1.0, Settled: true, Timing: TimingEventEnd, Reason: "Point handicap push", RequiredDomain: DomainPoints, EvaluatedAt: time.Now()}
	}
	return SettlementResult{Status: BetStatusLost, PayoutFactor: 0.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainPoints, EvaluatedAt: time.Now()}
}

// Game Handicap (EVENT_END)
type TableTennisGameHandicapRule struct{}

func (r *TableTennisGameHandicapRule) Key() MarketRuleKey {
	return MarketRuleKey{SportID: 13, MarketCode: "TT_GAME_HANDICAP", Period: PeriodFullTime, RuleVersion: 1}
}
func (r *TableTennisGameHandicapRule) RequiredDomain() string { return DomainGames }
func (r *TableTennisGameHandicapRule) Timing() string         { return TimingEventEnd }

func (r *TableTennisGameHandicapRule) Evaluate(state CanonicalEventState, bet BetSelection) SettlementResult {
	if !state.IsFinished {
		return SettlementResult{Status: BetStatusOpen, Settled: false, Timing: TimingEventEnd, RequiredDomain: DomainGames}
	}
	spread := 0.0
	if bet.Line != nil {
		spread = *bet.Line
	}
	h, a := float64(state.Score.Home), float64(state.Score.Away)
	sel := strings.ToUpper(strings.TrimSpace(bet.SelectionCode))

	var diff float64
	if sel == "1" || sel == "HOME" {
		diff = (h + spread) - a
	} else {
		diff = (a + spread) - h
	}

	if diff > 0 {
		return SettlementResult{Status: BetStatusWon, PayoutFactor: 1.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainGames, EvaluatedAt: time.Now()}
	} else if diff == 0 {
		return SettlementResult{Status: BetStatusPush, PayoutFactor: 1.0, Settled: true, Timing: TimingEventEnd, Reason: "Game handicap push", RequiredDomain: DomainGames, EvaluatedAt: time.Now()}
	}
	return SettlementResult{Status: BetStatusLost, PayoutFactor: 0.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainGames, EvaluatedAt: time.Now()}
}

// Correct Score (EVENT_END)
type TableTennisCorrectScoreRule struct{}

func (r *TableTennisCorrectScoreRule) Key() MarketRuleKey {
	return MarketRuleKey{SportID: 13, MarketCode: "TT_CORRECT_SCORE", Period: PeriodFullTime, RuleVersion: 1}
}
func (r *TableTennisCorrectScoreRule) RequiredDomain() string { return DomainGames }
func (r *TableTennisCorrectScoreRule) Timing() string         { return TimingEventEnd }

func (r *TableTennisCorrectScoreRule) Evaluate(state CanonicalEventState, bet BetSelection) SettlementResult {
	if !state.IsFinished {
		return SettlementResult{Status: BetStatusOpen, Settled: false, Timing: TimingEventEnd, RequiredDomain: DomainGames}
	}
	target := strings.TrimSpace(bet.SelectionCode)
	actualColon := fmt.Sprintf("%d:%d", state.Score.Home, state.Score.Away)
	actualHyphen := fmt.Sprintf("%d-%d", state.Score.Home, state.Score.Away)

	if target == actualColon || target == actualHyphen {
		return SettlementResult{Status: BetStatusWon, PayoutFactor: 1.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainGames, EvaluatedAt: time.Now()}
	}
	return SettlementResult{Status: BetStatusLost, PayoutFactor: 0.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainGames, EvaluatedAt: time.Now()}
}

// Odd/Even Total Games (EVENT_END)
type TableTennisOddEvenRule struct{}

func (r *TableTennisOddEvenRule) Key() MarketRuleKey {
	return MarketRuleKey{SportID: 13, MarketCode: "TT_ODD_EVEN", Period: PeriodFullTime, RuleVersion: 1}
}
func (r *TableTennisOddEvenRule) RequiredDomain() string { return DomainGames }
func (r *TableTennisOddEvenRule) Timing() string         { return TimingEventEnd }

func (r *TableTennisOddEvenRule) Evaluate(state CanonicalEventState, bet BetSelection) SettlementResult {
	if !state.IsFinished {
		return SettlementResult{Status: BetStatusOpen, Settled: false, Timing: TimingEventEnd, RequiredDomain: DomainGames}
	}
	tot := state.Score.Home + state.Score.Away
	sel := strings.ToUpper(strings.TrimSpace(bet.SelectionCode))
	isEven := tot%2 == 0
	won := (isEven && (sel == "EVEN" || sel == "E")) || (!isEven && (sel == "ODD" || sel == "O"))
	if won {
		return SettlementResult{Status: BetStatusWon, PayoutFactor: 1.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainGames, EvaluatedAt: time.Now()}
	}
	return SettlementResult{Status: BetStatusLost, PayoutFactor: 0.0, Settled: true, Timing: TimingEventEnd, RequiredDomain: DomainGames, EvaluatedAt: time.Now()}
}
