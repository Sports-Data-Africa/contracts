package betbuilder

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Sports-Data-Africa/contracts/market"
)

const (
	// PricingModelVersion identifies the independent Poisson Football SGM pricer configuration
	// (fitted to prematch 1X2/Totals anchors; historical backtesting pending before real stakes).
	PricingModelVersion = "fb-poisson-v1"
	// CatalogueVersion identifies the V1 Football Prematch allowlist catalogue.
	CatalogueVersion = "fb-bb-v1"
	// RuleVersion ties quotes to the V1 canonical Football rule semantics.
	RuleVersion = 1

	// VoidPolicyVoidGroupOnAnyVoidLeg voids the SGM group (factor 1.0 in mixed accumulators,
	// full stake refund for standalone SGM) if any leg in the group is VOID or PUSH.
	VoidPolicyVoidGroupOnAnyVoidLeg = "VOID_GROUP_ON_ANY_VOID_LEG"

	// Server-derived account modes bound into signed quotes.
	AccountModeReal    = "REAL"
	AccountModeSandbox = "SANDBOX"

	// Priced unit types.
	UnitTypeOrdinary = "ORDINARY"
	UnitTypeSGMGroup = "SGM_GROUP"

	// Bet types.
	BetTypeSingle      = "SINGLE"
	BetTypeAccumulator = "ACCUMULATOR"
	BetTypeBetBuilder  = "BET_BUILDER"

	// Bounds for Bet Builder quotes.
	DefaultQuoteTTL  = 20 * time.Second
	MinLegsPerGroup  = 2
	MaxLegsPerGroup  = 8
	MinCompositeOdds = 1.05
	MaxCompositeOdds = 500.0
	DefaultMargin    = 0.10
)

var (
	ErrUnsupportedSport        = errors.New("BET_BUILDER_UNSUPPORTED_SPORT")
	ErrUnsupportedPeriod       = errors.New("BET_BUILDER_UNSUPPORTED_PERIOD")
	ErrUnsupportedMarket       = errors.New("BET_BUILDER_UNSUPPORTED_MARKET")
	ErrUnsupportedSelection    = errors.New("BET_BUILDER_UNSUPPORTED_SELECTION")
	ErrUnsupportedLine         = errors.New("BET_BUILDER_UNSUPPORTED_LINE")
	ErrInvalidLegCount         = errors.New("BET_BUILDER_INVALID_LEG_COUNT")
	ErrDuplicateSelection      = errors.New("DUPLICATE_SELECTION")
	ErrConflictingSelections   = errors.New("CONFLICTING_SELECTIONS")
	ErrRedundantSelection      = errors.New("REDUNDANT_SELECTION")
	ErrSameFixtureOutsideGroup = errors.New("SAME_FIXTURE_REQUIRES_BET_BUILDER")
	ErrInsufficientAnchorOdds  = errors.New("BET_BUILDER_INSUFFICIENT_ANCHOR_ODDS")
	ErrPricerFitOutOfTolerance = errors.New("BET_BUILDER_PRICER_FIT_FAILED")
	ErrCompositeOddsOutOfRange = errors.New("BET_BUILDER_ODDS_OUT_OF_RANGE")
	ErrQuoteInvalid            = errors.New("BET_BUILDER_QUOTE_INVALID")
	ErrQuoteExpired            = errors.New("BET_BUILDER_QUOTE_EXPIRED")
	ErrQuoteTenantMismatch     = errors.New("BET_BUILDER_QUOTE_TENANT_MISMATCH")
	ErrQuoteAccountMismatch    = errors.New("BET_BUILDER_QUOTE_ACCOUNT_MODE_MISMATCH")
	ErrQuoteLegsMismatch       = errors.New("BET_BUILDER_QUOTE_LEGS_MISMATCH")
	ErrVerifierNotConfigured   = errors.New("BET_BUILDER_VERIFIER_NOT_CONFIGURED")
)

// LegSpec defines the immutable canonical identity and snapshot metadata of a single Bet Builder leg.
// Internal provider IDs are strictly excluded from JSON serialization so base64-encoded Ed25519
// quote tokens never expose upstream provider market or selection identifiers.
type LegSpec struct {
	LegID               string   `json:"leg_id"`
	FixtureID           int64    `json:"fixture_id"`
	CanonicalFixtureID  string   `json:"canonical_fixture_id"`
	CanonicalMarketID   int      `json:"canonical_market_id,omitempty"`
	ProviderMarketID    int      `json:"-"`
	ProviderSelectionID int      `json:"-"`
	CanonicalMarketCode string   `json:"canonical_market_code"`
	Period              string   `json:"period"`
	LineValue           *float64 `json:"line_value,omitempty"`
	Specifier           string   `json:"specifier,omitempty"`
	SelectionCode       string   `json:"selection_code"`
	SelectionName       string   `json:"selection_name,omitempty"`
	MarketVersion       int64    `json:"market_version,omitempty"`
	SelectionVersion    int64    `json:"selection_version,omitempty"`
	OddsVersion         int64    `json:"odds_version,omitempty"`
	ContractVersion     int      `json:"contract_version,omitempty"`
	StandaloneOdds      float64  `json:"standalone_odds"`
}

// PricedUnit represents an independent risk unit inside a ticket:
// either a standalone ordinary pick OR an SGM group with a single server-locked composite price.
type PricedUnit struct {
	UnitType            string    `json:"unit_type"`
	SGMGroupID          string    `json:"sgm_group_id,omitempty"`
	FixtureID           int64     `json:"fixture_id"`
	CanonicalFixtureID  string    `json:"canonical_fixture_id"`
	Legs                []LegSpec `json:"legs"`
	UnitOdds            float64   `json:"unit_odds"`
	QuoteID             string    `json:"quote_id,omitempty"`
	QuoteHash           string    `json:"quote_hash,omitempty"`
	VoidPolicy          string    `json:"void_policy,omitempty"`
	PricingModelVersion string    `json:"pricing_model_version,omitempty"`
}

// QuotePayload is the canonical signed payload bound to every Bet Builder quote.
type QuotePayload struct {
	QuoteID             string    `json:"quote_id"`
	KeyID               string    `json:"kid"`
	TenantID            string    `json:"tenant_id"`
	AccountMode         string    `json:"account_mode"`
	SportID             int       `json:"sport_id"`
	FixtureID           int64     `json:"fixture_id"`
	CanonicalFixtureID  string    `json:"canonical_fixture_id"`
	Legs                []LegSpec `json:"legs"`
	LegsHash            string    `json:"legs_hash"`
	CompositeOdds       float64   `json:"composite_odds"`
	FairProbability     float64   `json:"fair_probability"`
	MarginApplied       float64   `json:"margin_applied"`
	PricingModelVersion string    `json:"pricing_model_version"`
	CatalogueVersion    string    `json:"catalogue_version"`
	RuleVersion         int       `json:"rule_version"`
	FeedFreshnessUnix   int64     `json:"feed_freshness_unix"`
	VoidPolicy          string    `json:"void_policy"`
	IssuedAtUnix        int64     `json:"issued_at_unix"`
	ExpiresAtUnix       int64     `json:"expires_at_unix"`
}

// SignedQuote wraps a QuotePayload together with its Ed25519 signature and compact token.
type SignedQuote struct {
	Payload   QuotePayload `json:"payload"`
	Signature string       `json:"signature"`
	Token     string       `json:"token"`
	QuoteHash string       `json:"quote_hash"`
}

// RoundOdds2 conservatively floors odds to 2 decimal places so rounding never inflates payout liability.
func RoundOdds2(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0
	}
	return math.Floor(v*100.0+1e-9) / 100.0
}

// FormatLineCanonical formats a line pointer consistently (e.g. "2.5").
func FormatLineCanonical(line *float64, specifier string) string {
	if line != nil {
		return strconv.FormatFloat(*line, 'f', -1, 64)
	}
	s := strings.TrimSpace(specifier)
	if idx := strings.LastIndex(s, "="); idx >= 0 && idx+1 < len(s) {
		val := strings.TrimSpace(s[idx+1:])
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return strconv.FormatFloat(f, 'f', -1, 64)
		}
		return val
	}
	return s
}

// ComputeLegID returns a deterministic, collision-free leg identifier so distinct markets or lines
// on the same fixture never collide during storage or settlement status updates.
func ComputeLegID(canonicalFixtureID, marketCode, period, specifier, lineStr, selectionCode string) string {
	norm := strings.Join([]string{
		strings.ToUpper(strings.TrimSpace(canonicalFixtureID)),
		strings.ToUpper(strings.TrimSpace(marketCode)),
		strings.ToUpper(strings.TrimSpace(period)),
		strings.ToUpper(strings.TrimSpace(specifier)),
		strings.TrimSpace(lineStr),
		strings.ToUpper(strings.TrimSpace(selectionCode)),
	}, "|")
	sum := sha256.Sum256([]byte(norm))
	return "leg_" + hex.EncodeToString(sum[:12])
}

// NormalizeAndSortLegs canonically normalizes each leg, populates LegID if empty, and sorts
// the slice deterministically so hash & signature verification are order-independent.
func NormalizeAndSortLegs(legs []LegSpec) []LegSpec {
	out := make([]LegSpec, len(legs))
	for i, l := range legs {
		cp := l
		cp.CanonicalFixtureID = strings.TrimSpace(cp.CanonicalFixtureID)
		cp.CanonicalMarketCode = strings.ToUpper(strings.TrimSpace(cp.CanonicalMarketCode))
		cp.Period = strings.ToUpper(strings.TrimSpace(cp.Period))
		if cp.Period == "" {
			cp.Period = "FT"
		}
		cp.SelectionCode = strings.ToUpper(strings.TrimSpace(cp.SelectionCode))
		cp.Specifier = strings.TrimSpace(cp.Specifier)
		if cp.LineValue != nil {
			v := *cp.LineValue
			cp.LineValue = &v
		}
		if cp.CanonicalMarketID <= 0 && cp.CanonicalMarketCode != "" {
			if cid, ok := market.LookupMarketID(1, cp.CanonicalMarketCode, cp.Period); ok {
				cp.CanonicalMarketID = cid
			}
		}
		lineStr := FormatLineCanonical(cp.LineValue, cp.Specifier)
		cp.LegID = ComputeLegID(cp.CanonicalFixtureID, cp.CanonicalMarketCode, cp.Period, cp.Specifier, lineStr, cp.SelectionCode)
		out[i] = cp
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].LegID != out[j].LegID {
			return out[i].LegID < out[j].LegID
		}
		if out[i].CanonicalMarketID != out[j].CanonicalMarketID {
			return out[i].CanonicalMarketID < out[j].CanonicalMarketID
		}
		return out[i].SelectionCode < out[j].SelectionCode
	})
	return out
}

// ComputeLegsHash computes an immutable SHA-256 digest binding the exact sorted legs,
// permanent canonical market IDs, periods, lines, specifiers, selections, and feed/catalogue versions.
func ComputeLegsHash(legs []LegSpec) string {
	sorted := NormalizeAndSortLegs(legs)
	var b strings.Builder
	for i, l := range sorted {
		if i > 0 {
			b.WriteByte(';')
		}
		fmt.Fprintf(&b, "%s:%d:%s:%d:%s:%s:%s:%s:%s:%d:%d:%d:%d",
			l.LegID,
			l.FixtureID,
			l.CanonicalFixtureID,
			l.CanonicalMarketID,
			l.CanonicalMarketCode,
			l.Period,
			FormatLineCanonical(l.LineValue, l.Specifier),
			l.Specifier,
			l.SelectionCode,
			l.MarketVersion,
			l.SelectionVersion,
			l.OddsVersion,
			l.ContractVersion,
		)
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

// ValidateTicketPricedUnits enforces fixture isolation across independent priced units:
// - Ordinary selections must never share a fixture with another ordinary selection or an SGM group.
// - Each SGM group must contain MinLegsPerGroup..MaxLegsPerGroup legs all targeting the same fixture.
// - Returns the composite ticket odds (product of distinct-fixture unit odds, floored to 2 decimals).
func ValidateTicketPricedUnits(units []PricedUnit) (float64, error) {
	if len(units) == 0 {
		return 0, ErrInvalidLegCount
	}
	seenFixIDs := make(map[int64]bool, len(units))
	seenCanonIDs := make(map[string]bool, len(units))
	totalOdds := 1.0

	for _, u := range units {
		if math.IsNaN(u.UnitOdds) || math.IsInf(u.UnitOdds, 0) || u.UnitOdds <= 1.0 {
			return 0, fmt.Errorf("%w: invalid unit odds %.4f", ErrCompositeOddsOutOfRange, u.UnitOdds)
		}
		if u.FixtureID > 0 {
			if seenFixIDs[u.FixtureID] {
				return 0, fmt.Errorf("%w: fixture_id %d appears in multiple priced units", ErrSameFixtureOutsideGroup, u.FixtureID)
			}
			seenFixIDs[u.FixtureID] = true
		}
		canon := strings.ToUpper(strings.TrimSpace(u.CanonicalFixtureID))
		if canon != "" {
			if seenCanonIDs[canon] {
				return 0, fmt.Errorf("%w: canonical_fixture_id %s appears in multiple priced units", ErrSameFixtureOutsideGroup, canon)
			}
			seenCanonIDs[canon] = true
		}

		switch u.UnitType {
		case UnitTypeOrdinary:
			if len(u.Legs) != 1 {
				return 0, fmt.Errorf("%w: ordinary unit must contain exactly 1 leg", ErrInvalidLegCount)
			}
		case UnitTypeSGMGroup:
			if strings.TrimSpace(u.SGMGroupID) == "" {
				return 0, fmt.Errorf("%w: sgm_group_id is required", ErrQuoteInvalid)
			}
			if len(u.Legs) < MinLegsPerGroup || len(u.Legs) > MaxLegsPerGroup {
				return 0, fmt.Errorf("%w: SGM group requires %d-%d legs, got %d", ErrInvalidLegCount, MinLegsPerGroup, MaxLegsPerGroup, len(u.Legs))
			}
			for _, l := range u.Legs {
				if u.FixtureID > 0 && l.FixtureID > 0 && l.FixtureID != u.FixtureID {
					return 0, fmt.Errorf("%w: leg fixture_id %d does not match SGM group fixture_id %d", ErrQuoteLegsMismatch, l.FixtureID, u.FixtureID)
				}
				lCanon := strings.ToUpper(strings.TrimSpace(l.CanonicalFixtureID))
				if canon != "" && lCanon != "" && lCanon != canon {
					return 0, fmt.Errorf("%w: leg canonical_fixture_id %s does not match SGM group %s", ErrQuoteLegsMismatch, lCanon, canon)
				}
			}
		default:
			return 0, fmt.Errorf("%w: unknown unit_type %q", ErrQuoteInvalid, u.UnitType)
		}
		totalOdds *= u.UnitOdds
	}

	return RoundOdds2(totalOdds), nil
}
