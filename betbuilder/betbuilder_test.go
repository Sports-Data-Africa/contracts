package betbuilder

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/Sports-Data-Africa/contracts/b2b"
)

func ptrF(v float64) *float64 { return &v }

func TestAllowlistAndPredicateSemantics_ContradictionsRedundanciesAndTail(t *testing.T) {
	// 1. Non-Football rejected
	if _, err := ValidateAllowlistLeg(2, LegSpec{CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "HOME"}); !errors.Is(err, ErrUnsupportedSport) {
		t.Fatalf("expected ErrUnsupportedSport for basketball, got %v", err)
	}
	// 2. Non-FT period rejected
	if _, err := ValidateAllowlistLeg(1, LegSpec{CanonicalMarketCode: "FB_1X2", Period: "HT", SelectionCode: "HOME"}); !errors.Is(err, ErrUnsupportedPeriod) {
		t.Fatalf("expected ErrUnsupportedPeriod for HT, got %v", err)
	}
	// 3. Excluded markets (corners, cards, AH) rejected
	for _, mkt := range []string{"FB_CORNERS_TOTAL", "FB_CARDS_TOTAL", "FB_ASIAN_HANDICAP", "FB_DNB"} {
		if _, err := ValidateAllowlistLeg(1, LegSpec{CanonicalMarketCode: mkt, Period: "FT", LineValue: ptrF(2.5), SelectionCode: "OVER"}); !errors.Is(err, ErrUnsupportedMarket) {
			t.Fatalf("expected ErrUnsupportedMarket for %s, got %v", mkt, err)
		}
	}
	// 4. Integer push lines rejected
	if _, err := ValidateAllowlistLeg(1, LegSpec{CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(2.0), SelectionCode: "OVER"}); !errors.Is(err, ErrUnsupportedLine) {
		t.Fatalf("expected ErrUnsupportedLine for push line 2.0, got %v", err)
	}
	// 5. Ambiguous Clean Sheet selection (e.g. HOME_NO or YES) rejected
	for _, badSel := range []string{"HOME_NO", "YES", "NO"} {
		if _, err := ValidateAllowlistLeg(1, LegSpec{CanonicalMarketCode: "FB_CLEAN_SHEET", Period: "FT", SelectionCode: badSel}); !errors.Is(err, ErrUnsupportedSelection) {
			t.Fatalf("expected ErrUnsupportedSelection for %s on Clean Sheet, got %v", badSel, err)
		}
	}

	// 6. Contradictions
	contradictions := [][]LegSpec{
		{
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "HOME"},
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "AWAY"},
		},
		{
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_BTTS", Period: "FT", SelectionCode: "YES"},
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(1.5), SelectionCode: "UNDER"},
		},
		{
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_BTTS", Period: "FT", SelectionCode: "YES"},
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_CLEAN_SHEET", Period: "FT", SelectionCode: "HOME"},
		},
		{
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "DRAW"},
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_WIN_TO_NIL", Period: "FT", SelectionCode: "HOME"},
		},
	}
	for idx, combo := range contradictions {
		res, err := CheckConflictsAndRedundancy(1, combo)
		if !errors.Is(err, ErrConflictingSelections) || res.Code != "CONFLICTING_SELECTIONS" {
			t.Fatalf("case %d: expected CONFLICTING_SELECTIONS, got res=%+v err=%v", idx, res, err)
		}
	}

	// 7. Redundancies (set inclusion across Z>=0^2, including >10 goal tail)
	redundancies := [][]LegSpec{
		{
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "HOME"},
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_DOUBLE_CHANCE", Period: "FT", SelectionCode: "1X"},
		},
		{
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(2.5), SelectionCode: "OVER"},
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(1.5), SelectionCode: "OVER"},
		},
		{
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_WIN_TO_NIL", Period: "FT", SelectionCode: "HOME"},
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_CLEAN_SHEET", Period: "FT", SelectionCode: "HOME"},
		},
		{
			// Home Win (h > a) AND BTTS Yes (h >= 1, a >= 1) => min score 2-1 => h+a >= 3 => Over 2.5 is redundant!
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "HOME"},
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(2.5), SelectionCode: "OVER"},
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_BTTS", Period: "FT", SelectionCode: "YES"},
		},
	}
	for idx, combo := range redundancies {
		res, err := CheckConflictsAndRedundancy(1, combo)
		if !errors.Is(err, ErrRedundantSelection) || res.Code != "REDUNDANT_SELECTION" {
			t.Fatalf("redundancy case %d: expected REDUNDANT_SELECTION, got res=%+v err=%v", idx, res, err)
		}
	}

	// 8. Valid correlated non-redundant combinations
	validCombos := [][]LegSpec{
		{
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "HOME"},
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(3.5), SelectionCode: "OVER"},
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_BTTS", Period: "FT", SelectionCode: "YES"},
		},
		{
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "HOME"},
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(2.5), SelectionCode: "OVER"},
		},
		{
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "DRAW"},
			{CanonicalFixtureID: "SPD-FB-1", CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(3.5), SelectionCode: "OVER"},
		},
	}
	for idx, combo := range validCombos {
		if res, err := CheckConflictsAndRedundancy(1, combo); err != nil || !res.Valid {
			t.Fatalf("valid case %d failed: res=%+v err=%v", idx, res, err)
		}
	}

	// 9. Tail check: Over 5.5 + Home Win holds for 12-11 and 15-0
	over55 := LegSpec{CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(5.5), SelectionCode: "OVER"}
	homeWin := LegSpec{CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "HOME"}
	for _, sc := range [][2]int{{12, 11}, {15, 0}} {
		ok1, _ := EvalScorePredicate(over55, sc[0], sc[1])
		ok2, _ := EvalScorePredicate(homeWin, sc[0], sc[1])
		if !ok1 || !ok2 {
			t.Fatalf("expected predicates to hold for unbounded tail score %v", sc)
		}
	}
}

func TestFootballPoissonPricer_CorrelationAndFailureModes(t *testing.T) {
	anchor := AnchorOdds{
		HomeWinOdds:    2.05,
		DrawOdds:       3.40,
		AwayWinOdds:    3.60,
		TotalLine:      2.5,
		TotalOverOdds:  1.85,
		TotalUnderOdds: 1.95,
	}

	legs := []LegSpec{
		{FixtureID: 1011001, CanonicalFixtureID: "SPD-FB-1001", CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "HOME"},
		{FixtureID: 1011001, CanonicalFixtureID: "SPD-FB-1001", CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(3.5), SelectionCode: "OVER"},
		{FixtureID: 1011001, CanonicalFixtureID: "SPD-FB-1001", CanonicalMarketCode: "FB_BTTS", Period: "FT", SelectionCode: "YES"},
	}

	res, err := PriceFootballSGM(1, legs, anchor, DefaultMargin)
	if err != nil {
		t.Fatalf("PriceFootballSGM failed: %v", err)
	}
	if res.CompositeOdds < MinCompositeOdds || res.CompositeOdds > MaxCompositeOdds {
		t.Fatalf("composite odds out of bounds: %.2f", res.CompositeOdds)
	}
	// Correlated HOME + Over 3.5 + BTTS Yes (~4.5-6.5x) must be priced below naive independent product
	if res.CompositeOdds <= 2.05 || res.CompositeOdds >= 12.0 {
		t.Fatalf("expected correlated HOME+O3.5+BTTS price strictly between 2.05 and 12.0, got %.2f (prob=%.4f, lamH=%.3f, lamA=%.3f)",
			res.CompositeOdds, res.FairProbability, res.LambdaHome, res.LambdaAway)
	}

	// Bad/missing anchor must fail closed
	badAnchor := anchor
	badAnchor.HomeWinOdds = 0
	if _, err := PriceFootballSGM(1, legs, badAnchor, DefaultMargin); !errors.Is(err, ErrInsufficientAnchorOdds) {
		t.Fatalf("expected ErrInsufficientAnchorOdds, got %v", err)
	}
}

func TestFootballPoissonPricer_ExactTailAndProbabilityConservation(t *testing.T) {
	// High-scoring mismatch anchor to stress upper tails.
	anchor := AnchorOdds{
		HomeWinOdds:    1.28,
		DrawOdds:       5.80,
		AwayWinOdds:    9.50,
		TotalLine:      3.5,
		TotalOverOdds:  1.80,
		TotalUnderOdds: 2.00,
	}

	// 1. Check TailBound is tiny (<1e-12) and mutually exclusive partition sums exactly.
	homeOver25 := []LegSpec{
		{CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "HOME"},
		{CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(2.5), SelectionCode: "OVER"},
	}
	drawOver25 := []LegSpec{
		{CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "DRAW"},
		{CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(2.5), SelectionCode: "OVER"},
	}
	awayOver25 := []LegSpec{
		{CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "AWAY"},
		{CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(2.5), SelectionCode: "OVER"},
	}
	rH, err := PriceFootballSGM(1, homeOver25, anchor, DefaultMargin)
	if err != nil {
		t.Fatalf("homeOver25 failed: %v", err)
	}
	rD, err := PriceFootballSGM(1, drawOver25, anchor, DefaultMargin)
	if err != nil {
		t.Fatalf("drawOver25 failed: %v", err)
	}
	rA, err := PriceFootballSGM(1, awayOver25, anchor, DefaultMargin)
	if err != nil {
		t.Fatalf("awayOver25 failed: %v", err)
	}
	if rH.TailBound >= 1e-12 || rD.TailBound >= 1e-12 || rA.TailBound >= 1e-12 {
		t.Fatalf("expected adaptive double tail bound < 1e-12, got %g %g %g", rH.TailBound, rD.TailBound, rA.TailBound)
	}

	// Independent Poisson sum of total goals H + A ~ Poisson(lamH + lamA):
	// P(H + A > 2.5) = 1 - P(T <= 2) must match P(Home&O2.5) + P(Draw&O2.5) + P(Away&O2.5) within TailBound + 1e-12.
	lamTotal := rH.LambdaHome + rH.LambdaAway
	exactOver25 := 1.0 - math.Exp(-lamTotal)*(1.0+lamTotal+0.5*lamTotal*lamTotal)
	sumPartition := rH.FairProbability + rD.FairProbability + rA.FairProbability
	if math.Abs(sumPartition-exactOver25) > 1e-12+rH.TailBound {
		t.Fatalf("probability conservation violated: sum=%.15f exactOver25=%.15f diff=%g", sumPartition, exactOver25, math.Abs(sumPartition-exactOver25))
	}

	// 2. Verify Region 2/3 orthogonal tail formula directly against closed-form P(H >= 6) * P(A == 0)
	// using Home Clean Sheet (A==0) + Over 5.5 (H >= 6 when A==0).
	cleanOver55 := []LegSpec{
		{CanonicalMarketCode: "FB_CLEAN_SHEET", Period: "FT", SelectionCode: "HOME"},
		{CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(5.5), SelectionCode: "OVER"},
	}
	rTail, err := PriceFootballSGM(1, cleanOver55, anchor, DefaultMargin)
	if err != nil {
		t.Fatalf("cleanOver55 failed: %v", err)
	}
	lamH, lamA := rTail.LambdaHome, rTail.LambdaAway
	pA0 := math.Exp(-lamA)
	pHLe5 := 0.0
	term := math.Exp(-lamH)
	for k := 0; k <= 5; k++ {
		if k > 0 {
			term = term * lamH / float64(k)
		}
		pHLe5 += term
	}
	exactCleanOver55 := (1.0 - pHLe5) * pA0
	if math.Abs(rTail.FairProbability-exactCleanOver55) > 1e-12 {
		t.Fatalf("Region 2 exact tail mismatch: got=%.15f want=%.15f diff=%g", rTail.FairProbability, exactCleanOver55, math.Abs(rTail.FairProbability-exactCleanOver55))
	}
}

func TestEd25519QuoteSigningVerificationAndRotation(t *testing.T) {
	pub1, priv1, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub2, priv2, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	signer1, err := NewQuoteSigner("kid-v1", priv1)
	if err != nil {
		t.Fatal(err)
	}
	signer2, err := NewQuoteSigner("kid-v2", priv2)
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := NewQuoteVerifier(map[string]ed25519.PublicKey{
		"kid-v1": pub1,
		"kid-v2": pub2,
	})
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	basePayload := QuotePayload{
		QuoteID:            "q_12345",
		TenantID:           "dosika",
		AccountMode:        AccountModeReal,
		SportID:            1,
		FixtureID:          1011001,
		CanonicalFixtureID: "SPD-FB-1001",
		Legs: []LegSpec{
			{FixtureID: 1011001, CanonicalFixtureID: "SPD-FB-1001", ProviderMarketID: 1, ProviderSelectionID: 1, CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "HOME"},
			{FixtureID: 1011001, CanonicalFixtureID: "SPD-FB-1001", ProviderMarketID: 18, ProviderSelectionID: 12, CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(2.5), SelectionCode: "OVER"},
		},
		CompositeOdds:     3.20,
		FairProbability:   0.28,
		MarginApplied:     0.10,
		FeedFreshnessUnix: now.Unix(),
		IssuedAtUnix:      now.Unix(),
		ExpiresAtUnix:     now.Add(20 * time.Second).Unix(),
	}

	signed1, err := signer1.SignQuote(basePayload)
	if err != nil {
		t.Fatal(err)
	}
	verified1, err := verifier.VerifyQuote(signed1.Token, now.Add(5*time.Second), "dosika", AccountModeReal)
	if err != nil || verified1.QuoteID != "q_12345" {
		t.Fatalf("expected signed1 verification to succeed, got err=%v", err)
	}

	// Security regression: base64-decode quote_token payload and verify ZERO provider IDs or upstream leakage,
	// while permanent canonical_market_id (1001, 1004) IS preserved.
	tokenParts := strings.Split(signed1.Token, ".")
	if len(tokenParts) != 2 {
		t.Fatalf("expected 2-part token, got %d", len(tokenParts))
	}
	decodedTokenBytes, decErr := base64.RawURLEncoding.DecodeString(tokenParts[0])
	if decErr != nil {
		t.Fatalf("failed to base64-decode quote_token payload: %v", decErr)
	}
	if violations := b2b.CheckNoProviderLeakage(decodedTokenBytes); len(violations) > 0 {
		t.Fatalf("SECURITY VIOLATION: quote_token leaked internal provider fields: %v\npayload=%s", violations, string(decodedTokenBytes))
	}
	if strings.Contains(string(decodedTokenBytes), "provider_market_id") || strings.Contains(string(decodedTokenBytes), "provider_selection_id") {
		t.Fatalf("SECURITY VIOLATION: quote_token contains provider market/selection IDs: %s", string(decodedTokenBytes))
	}
	if len(verified1.Legs) != 2 || verified1.Legs[0].CanonicalMarketID <= 0 || verified1.Legs[1].CanonicalMarketID <= 0 {
		t.Fatalf("expected permanent canonical_market_id populated on verified quote legs, got %+v", verified1.Legs)
	}

	// Key rotation: kid-v2 verifies cleanly with same multi-key verifier
	signed2, err := signer2.SignQuote(basePayload)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verifier.VerifyQuote(signed2.Token, now.Add(5*time.Second), "dosika", AccountModeReal); err != nil {
		t.Fatalf("expected kid-v2 verification to succeed, got %v", err)
	}

	// Expired quote rejected
	if _, err := verifier.VerifyQuote(signed1.Token, now.Add(30*time.Second), "dosika", AccountModeReal); !errors.Is(err, ErrQuoteExpired) {
		t.Fatalf("expected ErrQuoteExpired, got %v", err)
	}
	// Cross-tenant rejected
	if _, err := verifier.VerifyQuote(signed1.Token, now.Add(5*time.Second), "other_client", AccountModeReal); !errors.Is(err, ErrQuoteTenantMismatch) {
		t.Fatalf("expected ErrQuoteTenantMismatch, got %v", err)
	}
	// Spoofing account mode rejected
	if _, err := verifier.VerifyQuote(signed1.Token, now.Add(5*time.Second), "dosika", AccountModeSandbox); !errors.Is(err, ErrQuoteAccountMismatch) {
		t.Fatalf("expected ErrQuoteAccountMismatch, got %v", err)
	}
	// Tampering rejected
	tampered := "A" + signed1.Token[1:]
	if _, err := verifier.VerifyQuote(tampered, now.Add(5*time.Second), "dosika", AccountModeReal); !errors.Is(err, ErrQuoteInvalid) {
		t.Fatalf("expected ErrQuoteInvalid for tampered token, got %v", err)
	}
}

func TestValidateTicketPricedUnits_FixtureIsolation(t *testing.T) {
	sgmUnit := PricedUnit{
		UnitType:           UnitTypeSGMGroup,
		SGMGroupID:         "sgm-fix-1",
		FixtureID:          1011001,
		CanonicalFixtureID: "SPD-FB-1001",
		UnitOdds:           3.10,
		Legs: []LegSpec{
			{FixtureID: 1011001, CanonicalFixtureID: "SPD-FB-1001", CanonicalMarketCode: "FB_1X2", Period: "FT", SelectionCode: "HOME"},
			{FixtureID: 1011001, CanonicalFixtureID: "SPD-FB-1001", CanonicalMarketCode: "FB_TOTAL_GOALS", Period: "FT", LineValue: ptrF(2.5), SelectionCode: "OVER"},
		},
	}
	ordOtherFix := PricedUnit{
		UnitType:           UnitTypeOrdinary,
		FixtureID:          1011002,
		CanonicalFixtureID: "SPD-FB-1002",
		UnitOdds:           2.00,
		Legs:               []LegSpec{{FixtureID: 1011002, CanonicalFixtureID: "SPD-FB-1002"}},
	}
	total, err := ValidateTicketPricedUnits([]PricedUnit{sgmUnit, ordOtherFix})
	if err != nil || total != 6.20 {
		t.Fatalf("expected mixed ticket total 6.20, got %.2f err=%v", total, err)
	}

	// Adding another pick from same fixture outside the SGM group MUST fail
	ordSameFix := PricedUnit{
		UnitType:           UnitTypeOrdinary,
		FixtureID:          1011001,
		CanonicalFixtureID: "SPD-FB-1001",
		UnitOdds:           1.50,
		Legs:               []LegSpec{{FixtureID: 1011001, CanonicalFixtureID: "SPD-FB-1001"}},
	}
	if _, err := ValidateTicketPricedUnits([]PricedUnit{sgmUnit, ordSameFix}); !errors.Is(err, ErrSameFixtureOutsideGroup) {
		t.Fatalf("expected ErrSameFixtureOutsideGroup, got %v", err)
	}
}
