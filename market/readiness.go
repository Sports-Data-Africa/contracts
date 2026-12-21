package market

// Operator-agreed release readiness states for the all-sports expansion programme.
//
// Progression (operator mandate): MAPPED → INGESTION_VERIFIED → RESULT_DATA_READY →
// EVALUATOR_READY → SHADOW_VERIFIED → RELEASE_APPROVED, tracked independently for
// prematch and live. A definition is only releasable in a workflow when every prior
// stage is achieved in that workflow, OR when the readiness policy is LEGACY_REGISTRY
// (the current default), in which case only explicit operator denial is enforced —
// preserving today's catalogue behaviour until staging evidence switches the policy.
//
// This file is the single source of truth for release decisions:
// CanPlaceMarketCanonical resolves with the prematch workflow; callers that know
// they are operating the live phase must use CanPlaceMarketCanonicalWorkflow.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// Workflow identifies the betting phase readiness is tracked for.
type Workflow string

const (
	WorkflowPrematch Workflow = "prematch"
	WorkflowLive     Workflow = "live"
)

// ReadinessStage is one step of the operator progression.
type ReadinessStage string

const (
	StageMapped            ReadinessStage = "MAPPED"
	StageIngestionVerified ReadinessStage = "INGESTION_VERIFIED"
	StageResultDataReady   ReadinessStage = "RESULT_DATA_READY"
	StageEvaluatorReady    ReadinessStage = "EVALUATOR_READY"
	StageShadowVerified    ReadinessStage = "SHADOW_VERIFIED"
	StageReleaseApproved   ReadinessStage = "RELEASE_APPROVED"
)

var readinessStageOrder = []ReadinessStage{
	StageMapped, StageIngestionVerified, StageResultDataReady,
	StageEvaluatorReady, StageShadowVerified, StageReleaseApproved,
}

type readinessFlags struct {
	achieved map[ReadinessStage]bool
	notes    map[ReadinessStage]string
	// denial is an explicit operator decision that the definition must not be
	// released in this workflow regardless of stage achievements. Empty string
	// means not denied. It only ever changes via MarkReleaseDenied / an explicit
	// RELEASE_APPROVED achievement, never implicitly.
	denial string
}

type readinessEntry struct {
	sportID    int
	code       string
	period     string
	byWorkflow map[Workflow]*readinessFlags
}

var readinessMu sync.RWMutex
var readinessStore = map[string]*readinessEntry{}

func readinessKey(sportID int, code, period string) string {
	return fmt.Sprintf("%d:%s:%s", sportID, strings.ToUpper(strings.TrimSpace(code)), strings.ToUpper(strings.TrimSpace(period)))
}

func ensureReadiness(sportID int, code, period string, wf Workflow) *readinessFlags {
	key := readinessKey(sportID, code, period)
	e, ok := readinessStore[key]
	if !ok {
		e = &readinessEntry{sportID: sportID, code: strings.ToUpper(code), period: strings.ToUpper(period), byWorkflow: map[Workflow]*readinessFlags{}}
		readinessStore[key] = e
	}
	wfKey := wf
	if wf != WorkflowLive {
		wfKey = WorkflowPrematch
	}
	flags, ok := e.byWorkflow[wfKey]
	if !ok {
		flags = &readinessFlags{achieved: map[ReadinessStage]bool{}, notes: map[ReadinessStage]string{}}
		// Lazily derive the two stages the registry itself can prove.
		if _, hasDef := GetMarketDefinition(sportID, code, period); hasDef {
			flags.achieved[StageMapped] = true
		}
		if ruleVersion := ruleVersionFor(sportID, code, period); ruleVersion > 0 {
			if _, hasRule := Get(sportID, code, period, ruleVersion); hasRule {
				flags.achieved[StageEvaluatorReady] = true
			}
		}
		e.byWorkflow[wfKey] = flags
	}
	return flags
}

// SetReadinessAchieved records (or revokes) a stage achievement with an evidence note.
// Pipeline tools call this as staging evidence accumulates; it is never inferred from
// registry existence alone. Explicitly achieving RELEASE_APPROVED clears an operator
// denial (an approval supersedes a stale block).
//
// When MARKET_READINESS_LEDGER is configured the transition is persisted, with the
// current rule version stamped on evaluator/shadow achievements so a later rule or
// mapping upgrade can invalidate stale downstream readiness automatically.
func SetReadinessAchieved(sportID int, code, period string, wf Workflow, stage ReadinessStage, achieved bool, note string) {
	ensureLedgerReplayed()

	readinessMu.Lock()
	flags := ensureReadiness(sportID, code, period, wf)
	flags.achieved[stage] = achieved
	if achieved && stage == StageReleaseApproved {
		flags.denial = ""
	}
	if note == "" {
		delete(flags.notes, stage)
	} else {
		flags.notes[stage] = note
	}
	readinessMu.Unlock()

	rec := evidenceRecord{
		SportID: sportID, Code: strings.ToUpper(code), Period: strings.ToUpper(period),
		Workflow: string(wf), Stage: string(stage), Achieved: achieved, Note: note,
		Source: "readiness.go",
	}
	if stage == StageEvaluatorReady || stage == StageShadowVerified {
		rec.RuleVersion = ruleVersionFor(sportID, code, period)
	}
	appendReadinessLedger(rec)
}

// ReadinessEffectiveStage returns the first unmet stage in the operator progression,
// i.e. the blocking stage, for the workflow. RELEASE_APPROVED means fully releasable.
func ReadinessEffectiveStage(sportID int, code, period string, wf Workflow) (ReadinessStage, string) {
	ensureLedgerReplayed()
	readinessMu.RLock()
	flags := ensureReadiness(sportID, code, period, wf)
	readinessMu.RUnlock()
	for _, stage := range readinessStageOrder {
		if !flags.achieved[stage] {
			return stage, flags.notes[stage]
		}
	}
	return StageReleaseApproved, ""
}

// ReadinessPolicy selects how release decisions treat unachieved stages.
//   - LEGACY_REGISTRY (default): today's behaviour — registry-active definitions with
//     rules are releasable, except where the operator has explicitly denied release.
//   - EVIDENCE_GATED: the full operator progression must be achieved in the workflow.
func ReadinessPolicy() string {
	p := strings.ToUpper(strings.TrimSpace(os.Getenv("MARKET_READINESS_POLICY")))
	if p == "EVIDENCE_GATED" {
		return p
	}
	return "LEGACY_REGISTRY"
}

func releaseDecision(sportID int, code, period string, wf Workflow) (bool, string) {
	ensureLedgerReplayed()

	readinessMu.RLock()
	flags := ensureReadiness(sportID, code, period, wf)
	denial := flags.denial
	readinessMu.RUnlock()

	// Explicit operator denial dominates every stage achievement.
	if denial != "" {
		return false, "MARKET_RELEASE_BLOCKED: " + denial
	}

	if ReadinessPolicy() == "EVIDENCE_GATED" {
		stage, note := ReadinessEffectiveStage(sportID, code, period, wf)
		if stage != StageReleaseApproved {
			if note != "" {
				return false, fmt.Sprintf("MARKET_RELEASE_NOT_APPROVED: blocking stage %s: %s", stage, note)
			}
			return false, fmt.Sprintf("MARKET_RELEASE_NOT_APPROVED: blocking stage %s (workflow %s)", stage, wf)
		}
	}
	return true, ""
}

// MarkReleaseDenied records an explicit operator decision that a definition must not
// be released in the given workflow (list from Reports/market_release_readiness.md).
func MarkReleaseDenied(sportID int, code, period string, wf Workflow, reason string) {
	ensureLedgerReplayed()
	readinessMu.Lock()
	defer readinessMu.Unlock()
	flags := ensureReadiness(sportID, code, period, wf)
	flags.achieved[StageReleaseApproved] = false
	flags.denial = reason
	appendReadinessLedger(evidenceRecord{
		Timestamp: time.Now().UTC(), SportID: sportID, Code: strings.ToUpper(code),
		Period: strings.ToUpper(period), Workflow: string(wf),
		Stage: string(StageReleaseApproved), Achieved: false,
		Note: "OPERATOR_DENIAL: " + reason, Source: "readiness.go",
	})
}

// resultVersionLoss is called when a result source loses availability so that
// RESULT_DATA_READY is revoked explicitly (never left stale-approved) and the
// reason is recorded. Under EVIDENCE_GATED this lowers the effective stage; under
// LEGACY_REGISTRY it is recorded for diagnostics and audit.
func MarkResultDataLost(sportID int, code, period string, wf Workflow, reason, source string) {
	SetReadinessAchieved(sportID, code, period, wf, StageResultDataReady, false,
		"RESULT_DATA_LOST: "+reason+" (source: "+source+")")
}

// ---------------- durable evidence ledger ----------------
//
// The readiness store is authoritative only if evidence survives service restarts
// and deployments. When MARKET_READINESS_LEDGER is configured (an append-only
// JSON Lines file on shared storage), every stage transition is persisted with a
// timestamp, source and rule version, and replayed on process start. Corrupt lines
// are skipped, never fatal. Deployment: mount the same file for every service that
// resolves release decisions.

type evidenceRecord struct {
	Timestamp   time.Time `json:"ts"`
	SportID     int       `json:"sport_id"`
	Code        string    `json:"code"`
	Period      string    `json:"period"`
	Workflow    string    `json:"workflow"`
	Stage       string    `json:"stage"`
	Achieved    bool      `json:"achieved"`
	Note        string    `json:"note,omitempty"`
	RuleVersion int       `json:"rule_version,omitempty"`
	Source      string    `json:"source,omitempty"`
}

var readinessLedgerPath string
var readinessLedgerLoaded bool

// SetReadinessLedgerPath configures the durable evidence file. Safe to call before
// any readiness mutation; call again with "" to disable persistence (tests).
func SetReadinessLedgerPath(path string) {
	readinessMu.Lock()
	readinessLedgerPath = path
	readinessLedgerLoaded = path == ""
	readinessMu.Unlock()
}

func ledgerPathConfigured() string {
	if readinessLedgerPath != "" {
		return readinessLedgerPath
	}
	return strings.TrimSpace(os.Getenv("MARKET_READINESS_LEDGER"))
}

func ensureLedgerReplayed() {
	path := ledgerPathConfigured()
	if path == "" || readinessLedgerLoaded {
		return
	}
	readinessMu.Lock()
	defer readinessMu.Unlock()
	if readinessLedgerLoaded {
		return
	}
	readinessLedgerLoaded = true

	// NOTE: caller holds readinessMu for the whole replay; the record appliers below
	// must therefore never take the lock themselves.

	f, err := os.Open(path)
	if err != nil {
		return // no ledger yet; first write creates it
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.HasPrefix(line, "{") {
			continue // tolerate corrupt/truncated partial lines
		}
		var rec evidenceRecord
		if json.Unmarshal([]byte(line), &rec) != nil {
			continue
		}
		replayLedgerRecord(rec)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "readiness: ledger replay scan error: %v\n", err)
	}
}

func replayLedgerRecord(rec evidenceRecord) {
	// Precondition: readinessMu is already held by the caller (ensureLedgerReplayed).
	stage := ReadinessStage(rec.Stage)
	var wf Workflow
	if strings.EqualFold(rec.Workflow, string(WorkflowLive)) {
		wf = WorkflowLive
	} else {
		wf = WorkflowPrematch
	}

	// Stale-evidence invalidation: evaluator/shadow achievements recorded against
	// an older rule version must not survive a rule/mapping upgrade.
	if stage == StageEvaluatorReady || stage == StageShadowVerified {
		if rec.RuleVersion > 0 && rec.RuleVersion != ruleVersionFor(rec.SportID, rec.Code, rec.Period) {
			flags := ensureReadiness(rec.SportID, rec.Code, rec.Period, wf)
			flags.achieved[stage] = false
			flags.notes[stage] = fmt.Sprintf("STALE: rule version changed %d -> %d since evidence was recorded",
				rec.RuleVersion, ruleVersionFor(rec.SportID, rec.Code, rec.Period))
			return
		}
	}

	flags := ensureReadiness(rec.SportID, rec.Code, rec.Period, wf)
	if rec.Stage == string(StageReleaseApproved) && !rec.Achieved {
		// Operator denial replay: authoritative, evidence cannot clear it silently.
		flags.achieved[StageReleaseApproved] = false
		flags.denial = rec.Note
		return
	}
	flags.achieved[stage] = rec.Achieved
	if rec.Achieved && stage == StageReleaseApproved {
		flags.denial = ""
	}
	if rec.Note == "" {
		delete(flags.notes, stage)
	} else {
		flags.notes[stage] = rec.Note
	}
}

func appendReadinessLedger(rec evidenceRecord) {
	path := ledgerPathConfigured()
	if path == "" {
		return
	}
	rec.Timestamp = time.Now().UTC()
	if f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		defer f.Close()
		if b, mErr := json.Marshal(rec); mErr == nil {
			_, _ = f.Write(append(b, '\n'))
		}
	}
}

// blockedEverywhere: no provider mapping path / no evidenced result source.
// liveBlockedOnly: result-data evidence pending for the live workflow.
var releaseDenialSeeds = []struct {
	sportID  int
	code     string
	period   string
	liveOnly bool
	reason   string
}{
	{7, "RB_TOTAL_TRIES", PeriodFullTime, false,
		"mapRugby deliberately excludes try/tries markets (provider_mapping.go) and tries result ingestion is not evidenced"},
	{8, "CK_MOST_FOURS", PeriodFullTime, false,
		"fours aggregates result source is not evidenced in the pipeline"},
	{8, "CK_MOST_SIXES", PeriodFullTime, false,
		"sixes aggregates result source is not evidenced in the pipeline"},
	{1, "FB_CORNERS_TOTAL", PeriodFullTime, false,
		"corners result ingestion and provider settlement semantics are not certified; wagering disabled for prematch and live"},
	{1, "FB_CORNERS_1X2", PeriodFullTime, false,
		"corners result ingestion and provider settlement semantics are not certified; wagering disabled for prematch and live"},
	{1, "FB_CORNERS_ODD_EVEN", PeriodFullTime, false,
		"corners result ingestion and provider settlement semantics are not certified; wagering disabled for prematch and live"},
	{1, "FB_HT_CORNERS_TOTAL", PeriodHalfTime, false,
		"half-time corners result ingestion and provider settlement semantics are not certified; wagering disabled for prematch and live"},
	{1, "FB_CARDS_TOTAL", PeriodFullTime, false,
		"card counting and provider settlement semantics are not certified; wagering disabled for prematch and live"},
	{1, "FB_CARDS_1X2", PeriodFullTime, false,
		"card counting and provider settlement semantics are not certified; wagering disabled for prematch and live"},
	{1, "FB_CARDS_ODD_EVEN", PeriodFullTime, false,
		"card counting and provider settlement semantics are not certified; wagering disabled for prematch and live"},

	// Football early payout markets require goal timeline data not carried by CertifiedResultPayload
	{1, "FB_1X2_1UP", PeriodFullTime, false,
		"1UP early payout requires goal timeline data not carried by terminal CertifiedResultPayload"},
	{1, "FB_1X2_2UP", PeriodFullTime, false,
		"2UP early payout requires goal timeline data not carried by terminal CertifiedResultPayload"},

	// Basketball HT & quarter markets require authoritative period scores not carried by Odibets/CertifiedResultPayload
	{2, "BB_TOTAL_POINTS", PeriodHalfTime, false,
		"basketball HT totals require corroborated 1H/HT or Q1+Q2 period scores not guaranteed in terminal payload"},
	{2, "BB_1H_WINNER", PeriodHalfTime, false,
		"basketball 1H winner requires corroborated 1H/HT period scores"},
	{2, "BB_1H_SPREAD", PeriodHalfTime, false,
		"basketball 1H spread requires corroborated 1H/HT period scores"},
	{2, "BB_QUARTER_WINNER", PeriodQuarter1, false, "basketball Q1 period scores not carried by terminal payload"},
	{2, "BB_QUARTER_WINNER", PeriodQuarter2, false, "basketball Q2 period scores not carried by terminal payload"},
	{2, "BB_QUARTER_WINNER", PeriodQuarter3, false, "basketball Q3 period scores not carried by terminal payload"},
	{2, "BB_QUARTER_WINNER", PeriodQuarter4, false, "basketball Q4 period scores not carried by terminal payload"},
	{2, "BB_QUARTER_TOTALS", PeriodQuarter1, false, "basketball Q1 period scores not carried by terminal payload"},
	{2, "BB_QUARTER_TOTALS", PeriodQuarter2, false, "basketball Q2 period scores not carried by terminal payload"},
	{2, "BB_QUARTER_TOTALS", PeriodQuarter3, false, "basketball Q3 period scores not carried by terminal payload"},
	{2, "BB_QUARTER_TOTALS", PeriodQuarter4, false, "basketball Q4 period scores not carried by terminal payload"},
	{2, "BB_QUARTER_SPREAD", PeriodQuarter1, false, "basketball Q1 period scores not carried by terminal payload"},
	{2, "BB_QUARTER_SPREAD", PeriodQuarter2, false, "basketball Q2 period scores not carried by terminal payload"},
	{2, "BB_QUARTER_SPREAD", PeriodQuarter3, false, "basketball Q3 period scores not carried by terminal payload"},
	{2, "BB_QUARTER_SPREAD", PeriodQuarter4, false, "basketball Q4 period scores not carried by terminal payload"},

	// Tennis game/set markets require TennisSets[] not carried by CertifiedResultPayload
	{3, "TN_TOTAL_GAMES", PeriodFullTime, false, "tennis total games requires TennisSets[] not carried by terminal payload"},
	{3, "TN_GAME_HANDICAP", PeriodFullTime, false, "tennis game handicap requires TennisSets[] not carried by terminal payload"},
	{3, "TN_SET_WINNER", PeriodSet1, false, "tennis set winner requires TennisSets[] not carried by terminal payload"},
	{3, "TN_SET_WINNER", PeriodSet2, false, "tennis set winner requires TennisSets[] not carried by terminal payload"},
	{3, "TN_SET_WINNER", PeriodSet3, false, "tennis set winner requires TennisSets[] not carried by terminal payload"},
	{3, "TN_SET_WINNER", PeriodSet4, false, "tennis set winner requires TennisSets[] not carried by terminal payload"},
	{3, "TN_SET_WINNER", PeriodSet5, false, "tennis set winner requires TennisSets[] not carried by terminal payload"},

	// Ice Hockey regulation & period markets require P1-P3 / ExtraTime data not carried by CertifiedResultPayload
	{4, "IH_REGULATION_1X2", PeriodFullTime, false, "ice hockey regulation 1X2 requires P1-P3 period scores or overtime flag"},
	{4, "IH_PERIOD_1X2", PeriodPeriod1, false, "ice hockey P1 period scores not carried by terminal payload"},
	{4, "IH_PERIOD_1X2", PeriodPeriod2, false, "ice hockey P2 period scores not carried by terminal payload"},
	{4, "IH_PERIOD_1X2", PeriodPeriod3, false, "ice hockey P3 period scores not carried by terminal payload"},
	{4, "IH_PERIOD_TOTALS", PeriodPeriod1, false, "ice hockey P1 period scores not carried by terminal payload"},
	{4, "IH_PERIOD_TOTALS", PeriodPeriod2, false, "ice hockey P2 period scores not carried by terminal payload"},
	{4, "IH_PERIOD_TOTALS", PeriodPeriod3, false, "ice hockey P3 period scores not carried by terminal payload"},
	{4, "IH_HIGHEST_SCORING_PERIOD", PeriodFullTime, false, "ice hockey P1-P3 period scores not carried by terminal payload"},

	// Volleyball point & individual set markets require set point scores not carried by CertifiedResultPayload
	{5, "VB_TOTAL_POINTS", PeriodFullTime, false, "volleyball total points requires per-set point scores not carried by terminal payload"},
	{5, "VB_POINT_HANDICAP", PeriodFullTime, false, "volleyball point handicap requires per-set point scores not carried by terminal payload"},
	{5, "VB_ODD_EVEN", PeriodFullTime, false, "volleyball point odd/even requires per-set point scores not carried by terminal payload"},
	{5, "VB_SET_WINNER", PeriodSet1, false, "volleyball S1 set scores not carried by terminal payload"},
	{5, "VB_SET_WINNER", PeriodSet2, false, "volleyball S2 set scores not carried by terminal payload"},
	{5, "VB_SET_WINNER", PeriodSet3, false, "volleyball S3 set scores not carried by terminal payload"},
	{5, "VB_SET_WINNER", PeriodSet4, false, "volleyball S4 set scores not carried by terminal payload"},
	{5, "VB_SET_WINNER", PeriodSet5, false, "volleyball S5 set scores not carried by terminal payload"},

	// MMA round/method markets require state.MMA not carried by CertifiedResultPayload
	{6, "MM_METHOD_OF_VICTORY", PeriodFullTime, false, "MMA method of victory requires MMA result state not carried by terminal payload"},
	{6, "MM_TOTAL_ROUNDS", PeriodFullTime, false, "MMA total rounds requires MMA result state not carried by terminal payload"},
	{6, "MM_GOES_DISTANCE", PeriodFullTime, false, "MMA goes distance requires MMA result state not carried by terminal payload"},

	// Rugby HT markets depend on live-captured HT ticks not guaranteed in terminal payload
	{7, "RB_HT_1X2", PeriodHalfTime, false, "rugby HT period scores not guaranteed in terminal payload"},

	// American Football HT & quarter markets require period scores not carried by terminal payload
	{9, "AF_TOTAL_POINTS", PeriodHalfTime, false, "american football HT totals require period scores not carried by terminal payload"},
	{9, "AF_1H_WINNER", PeriodHalfTime, false, "american football 1H winner requires period scores not carried by terminal payload"},
	{9, "AF_1H_SPREAD", PeriodHalfTime, false, "american football 1H spread requires period scores not carried by terminal payload"},
	{9, "AF_QUARTER_WINNER", PeriodQuarter1, false, "american football Q1 period scores not carried by terminal payload"},
	{9, "AF_QUARTER_WINNER", PeriodQuarter2, false, "american football Q2 period scores not carried by terminal payload"},
	{9, "AF_QUARTER_WINNER", PeriodQuarter3, false, "american football Q3 period scores not carried by terminal payload"},
	{9, "AF_QUARTER_WINNER", PeriodQuarter4, false, "american football Q4 period scores not carried by terminal payload"},

	// Handball HT markets depend on live-captured HT ticks not guaranteed in terminal payload
	{10, "HB_1X2", PeriodHalfTime, false, "handball HT period scores not guaranteed in terminal payload"},
	{10, "HB_HT_1X2", PeriodHalfTime, false, "handball HT period scores not guaranteed in terminal payload"},
	{10, "HB_TOTAL_GOALS", PeriodHalfTime, false, "handball HT period scores not guaranteed in terminal payload"},
	{10, "HB_HOME_TOTALS", PeriodHalfTime, false, "handball HT period scores not guaranteed in terminal payload"},
	{10, "HB_AWAY_TOTALS", PeriodHalfTime, false, "handball HT period scores not guaranteed in terminal payload"},

	// Baseball F5 markets require Baseball.Innings[] not carried by CertifiedResultPayload
	{11, "BS_F5_MONEYLINE", "F5", false, "baseball F5 moneyline requires innings data not carried by terminal payload"},
	{11, "BS_F5_TOTAL", "F5", false, "baseball F5 total requires innings data not carried by terminal payload"},
	{11, "BS_F5_RUN_LINE", "F5", false, "baseball F5 run line requires innings data not carried by terminal payload"},

	// Table Tennis point & individual game markets require per-game point scores not carried by CertifiedResultPayload
	{13, "TT_TOTAL_POINTS", PeriodFullTime, false, "table tennis total points requires per-game point scores not carried by terminal payload"},
	{13, "TT_POINT_HANDICAP", PeriodFullTime, false, "table tennis point handicap requires per-game point scores not carried by terminal payload"},
	{13, "TT_GAME_WINNER", "GAME1", false, "table tennis G1 game scores not carried by terminal payload"},
	{13, "TT_GAME_WINNER", "GAME2", false, "table tennis G2 game scores not carried by terminal payload"},
	{13, "TT_GAME_WINNER", "GAME3", false, "table tennis G3 game scores not carried by terminal payload"},
	{13, "TT_GAME_WINNER", "GAME4", false, "table tennis G4 game scores not carried by terminal payload"},
	{13, "TT_GAME_WINNER", "GAME5", false, "table tennis G5 game scores not carried by terminal payload"},
}

func init() {
	applyReleaseDenialSeeds()
}

// applyReleaseDenialSeeds mirrors a production restart: the operator denial list is
// re-applied to every fresh process (and after test-store wipes).
func applyReleaseDenialSeeds() {
	for _, s := range releaseDenialSeeds {
		if s.liveOnly {
			MarkReleaseDenied(s.sportID, s.code, s.period, WorkflowLive, s.reason)
			continue
		}
		MarkReleaseDenied(s.sportID, s.code, s.period, WorkflowPrematch, s.reason)
		MarkReleaseDenied(s.sportID, s.code, s.period, WorkflowLive, s.reason)
	}
}
func ruleVersionFor(sportID int, code, period string) int {
	def, ok := GetMarketDefinition(sportID, code, period)
	if !ok {
		return 0
	}
	if def.RuleVersion <= 0 {
		return 1
	}
	return def.RuleVersion
}
