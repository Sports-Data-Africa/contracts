package betbuilder

import (
	"fmt"
	"math"
)

// AnchorOdds captures authoritative Football prematch market odds used to fit
// the independent Poisson goal expectations (lambda_home, lambda_away) to current anchor prices.
type AnchorOdds struct {
	HomeWinOdds    float64
	DrawOdds       float64
	AwayWinOdds    float64
	TotalLine      float64 // Must be a .5 half-goal line (e.g. 2.5)
	TotalOverOdds  float64
	TotalUnderOdds float64
}

// PriceResult holds the reproducible output of PriceFootballSGM.
// Note: ModelVersion "fb-poisson-v1" uses independent Poisson marginals (no bivariate covariance
// parameter) fitted to prematch 1X2 and Total Goals (.5) anchor odds. Historical backtesting is
// required before enabling real-money stakes.
type PriceResult struct {
	CompositeOdds   float64 `json:"composite_odds"`
	FairProbability float64 `json:"fair_probability"`
	MarginApplied   float64 `json:"margin_applied"`
	LambdaHome      float64 `json:"lambda_home"`
	LambdaAway      float64 `json:"lambda_away"`
	FitResidual     float64 `json:"fit_residual"`
	TailBound       float64 `json:"tail_bound"`
	ModelVersion    string  `json:"pricing_model_version"`
}

// DeVigMultiplicative removes bookmaker overround using proportional multiplicative normalization.
// Returns an error if any odds <= 1.0 or implied overround is outside [1.00, 1.35].
func DeVigMultiplicative(odds []float64) ([]float64, error) {
	if len(odds) < 2 {
		return nil, fmt.Errorf("%w: need at least 2 outcomes to de-vig", ErrInsufficientAnchorOdds)
	}
	rawSum := 0.0
	probs := make([]float64, len(odds))
	for i, o := range odds {
		if math.IsNaN(o) || math.IsInf(o, 0) || o <= 1.0 {
			return nil, fmt.Errorf("%w: invalid anchor odd %.4f", ErrInsufficientAnchorOdds, o)
		}
		p := 1.0 / o
		probs[i] = p
		rawSum += p
	}
	if rawSum < 0.99 || rawSum > 1.35 {
		return nil, fmt.Errorf("%w: anchor overround %.4f outside [0.99, 1.35]", ErrInsufficientAnchorOdds, rawSum)
	}
	for i := range probs {
		probs[i] /= rawSum
	}
	return probs, nil
}

func adaptivePoissonCutoff(lamH, lamA float64) int {
	maxLam := lamH
	if lamA > maxLam {
		maxLam = lamA
	}
	if maxLam < 0 {
		maxLam = 0
	}
	k := int(math.Ceil(maxLam + 12.0*math.Sqrt(maxLam)))
	if k < 25 {
		k = 25
	}
	if k > 60 {
		k = 60
	}
	return k
}

// poissonPMFsAndTail returns exact Poisson PMF values on 0..maxK together with the exact
// upper-tail survival mass P(X > maxK) computed directly from the upper tail series.
func poissonPMFsAndTail(lambda float64, maxK int) ([]float64, float64) {
	pmf := make([]float64, maxK+1)
	if lambda <= 0 {
		pmf[0] = 1.0
		return pmf, 0.0
	}
	pmf[0] = math.Exp(-lambda)
	gridSum := pmf[0]
	for k := 1; k <= maxK; k++ {
		pmf[k] = pmf[k-1] * lambda / float64(k)
		gridSum += pmf[k]
	}

	// Direct tail summation preserves precision when tail mass is << 1e-16.
	tail := 0.0
	term := pmf[maxK] * lambda / float64(maxK+1)
	for i := 1; i <= 50; i++ {
		if term == 0 || math.IsNaN(term) {
			break
		}
		tail += term
		if term < 1e-30 {
			break
		}
		term = term * lambda / float64(maxK+1+i)
	}
	if rem := 1.0 - gridSum; rem > tail && rem > 0 {
		tail = rem
	}
	return pmf, tail
}

// modelAnchorLoss computes SSE between independent Poisson (lambdaH, lambdaA) probabilities
// partitioned exactly across Z>=0^2 (body + orthogonal tails) and de-vigged (pH, pD, pA, pOver).
func modelAnchorLoss(lamH, lamA, pH, pD, pA, totalLine, pOver float64) (float64, float64, float64, float64, float64) {
	maxK := adaptivePoissonCutoff(lamH, lamA)
	pmfH, tailH := poissonPMFsAndTail(lamH, maxK)
	pmfA, tailA := poissonPMFsAndTail(lamA, maxK)

	var mH, mD, mA, mOver float64
	// Region 1: 0 <= h <= maxK, 0 <= a <= maxK
	for h := 0; h <= maxK; h++ {
		for a := 0; a <= maxK; a++ {
			p := pmfH[h] * pmfA[a]
			switch {
			case h > a:
				mH += p
			case h == a:
				mD += p
			default:
				mA += p
			}
			if float64(h+a) > totalLine {
				mOver += p
			}
		}
	}
	// Region 2: h > maxK, 0 <= a <= maxK => h > a and h+a > 5.5 (since maxK >= 25).
	if tailH > 0 {
		for a := 0; a <= maxK; a++ {
			p := tailH * pmfA[a]
			mH += p
			mOver += p
		}
	}
	// Region 3: 0 <= h <= maxK, a > maxK => a > h and h+a > 5.5.
	if tailA > 0 {
		for h := 0; h <= maxK; h++ {
			p := pmfH[h] * tailA
			mA += p
			mOver += p
		}
	}
	// Region 4: h > maxK, a > maxK => guaranteed h+a > totalLine; attribute any 1X2 tie/edge conservatively to Over.
	if tailH > 0 && tailA > 0 {
		mOver += tailH * tailA
	}
	d1 := mH - pH
	d2 := mD - pD
	d3 := mA - pA
	d4 := mOver - pOver
	return d1*d1 + d2*d2 + d3*d3 + d4*d4, mH, mD, mA, mOver
}

// FitPoissonLambdas fits deterministic expected goals (lambdaH, lambdaA) from de-vigged
// 1X2 and Total Goals (.5) anchor odds using coarse grid search + coordinate refinement.
func FitPoissonLambdas(anchor AnchorOdds) (lamH float64, lamA float64, residual float64, err error) {
	if !approvedTotalLines[math.Round(anchor.TotalLine*100)/100] {
		return 0, 0, 0, fmt.Errorf("%w: anchor total line %.2f must be an approved .5 line", ErrInsufficientAnchorOdds, anchor.TotalLine)
	}
	probs1X2, err := DeVigMultiplicative([]float64{anchor.HomeWinOdds, anchor.DrawOdds, anchor.AwayWinOdds})
	if err != nil {
		return 0, 0, 0, err
	}
	probsOU, err := DeVigMultiplicative([]float64{anchor.TotalOverOdds, anchor.TotalUnderOdds})
	if err != nil {
		return 0, 0, 0, err
	}
	pH, pD, pA := probs1X2[0], probs1X2[1], probs1X2[2]
	pOver := probsOU[0]

	bestLoss := math.MaxFloat64
	bestH, bestA := 1.25, 1.25

	// Coarse grid search across [0.10, 4.50].
	for h := 0.15; h <= 4.50; h += 0.15 {
		for a := 0.15; a <= 4.50; a += 0.15 {
			loss, _, _, _, _ := modelAnchorLoss(h, a, pH, pD, pA, anchor.TotalLine, pOver)
			if loss < bestLoss {
				bestLoss = loss
				bestH = h
				bestA = a
			}
		}
	}

	// Deterministic coordinate-descent refinement down to 1e-4 step.
	for _, step := range []float64{0.05, 0.01, 0.002, 0.0005} {
		improved := true
		for improved {
			improved = false
			for _, dh := range []float64{-step, 0, step} {
				for _, da := range []float64{-step, 0, step} {
					if dh == 0 && da == 0 {
						continue
					}
					ch := bestH + dh
					ca := bestA + da
					if ch < 0.05 || ch > 6.0 || ca < 0.05 || ca > 6.0 {
						continue
					}
					loss, _, _, _, _ := modelAnchorLoss(ch, ca, pH, pD, pA, anchor.TotalLine, pOver)
					if loss < bestLoss-1e-12 {
						bestLoss = loss
						bestH = ch
						bestA = ca
						improved = true
					}
				}
			}
		}
	}

	rmse := math.Sqrt(bestLoss / 4.0)
	if rmse > 0.08 {
		return 0, 0, rmse, fmt.Errorf("%w: anchor odds inconsistent with Poisson model (rmse=%.4f)", ErrPricerFitOutOfTolerance, rmse)
	}
	return bestH, bestA, rmse, nil
}

// PriceFootballSGM computes a Football Prematch SGM composite price using independent
// Poisson goal distributions fitted to current 1X2 and Total Goals (.5) anchor odds.
// It fails closed on conflicts, redundancies, bad/inconsistent anchor odds, or out-of-range odds.
func PriceFootballSGM(sportID int, legs []LegSpec, anchor AnchorOdds, margin float64) (PriceResult, error) {
	if _, err := CheckConflictsAndRedundancy(sportID, legs); err != nil {
		return PriceResult{}, err
	}
	if margin <= 0 || margin >= 0.50 {
		margin = DefaultMargin
	}

	normLegs := make([]LegSpec, len(legs))
	for i, l := range legs {
		nl, err := ValidateAllowlistLeg(sportID, l)
		if err != nil {
			return PriceResult{}, err
		}
		normLegs[i] = nl
	}

	lamH, lamA, rmse, err := FitPoissonLambdas(anchor)
	if err != nil {
		return PriceResult{}, err
	}

	maxK := adaptivePoissonCutoff(lamH, lamA)
	pmfH, tailH := poissonPMFsAndTail(lamH, maxK)
	pmfA, tailA := poissonPMFsAndTail(lamA, maxK)

	allWinAt := func(h, a int) (bool, error) {
		for _, nl := range normLegs {
			ok, pErr := EvalScorePredicate(nl, h, a)
			if pErr != nil {
				return false, pErr
			}
			if !ok {
				return false, nil
			}
		}
		return true, nil
	}

	jointProb := 0.0

	// Region 1: bounded grid 0..maxK x 0..maxK.
	for h := 0; h <= maxK; h++ {
		for a := 0; a <= maxK; a++ {
			ok, pErr := allWinAt(h, a)
			if pErr != nil {
				return PriceResult{}, pErr
			}
			if ok {
				jointProb += pmfH[h] * pmfA[a]
			}
		}
	}

	// Region 2: h > maxK, 0 <= a <= maxK (all predicates constant for h >= maxK+1).
	if tailH > 0 {
		for a := 0; a <= maxK; a++ {
			ok, pErr := allWinAt(maxK+1, a)
			if pErr != nil {
				return PriceResult{}, pErr
			}
			if ok {
				jointProb += tailH * pmfA[a]
			}
		}
	}

	// Region 3: 0 <= h <= maxK, a > maxK (all predicates constant for a >= maxK+1).
	if tailA > 0 {
		for h := 0; h <= maxK; h++ {
			ok, pErr := allWinAt(h, maxK+1)
			if pErr != nil {
				return PriceResult{}, pErr
			}
			if ok {
				jointProb += pmfH[h] * tailA
			}
		}
	}

	// Region 4: double upper tail (h > maxK, a > maxK). Upper-bound any winning ordering
	// conservatively with tailH*tailA so composite odds can never be inflated.
	doubleTail := tailH * tailA
	if doubleTail > 0 {
		region4Pts := [][2]int{{maxK + 2, maxK + 1}, {maxK + 1, maxK + 1}, {maxK + 1, maxK + 2}}
		for _, pt := range region4Pts {
			ok, pErr := allWinAt(pt[0], pt[1])
			if pErr != nil {
				return PriceResult{}, pErr
			}
			if ok {
				jointProb += doubleTail
				break
			}
		}
	}

	if jointProb <= 0 || math.IsNaN(jointProb) {
		return PriceResult{}, ErrConflictingSelections
	}
	if jointProb >= 0.99 {
		return PriceResult{}, fmt.Errorf("%w: composite fair probability %.4f too close to 1.0", ErrCompositeOddsOutOfRange, jointProb)
	}

	fairOdds := 1.0 / jointProb
	// Apply overround margin and cap cleanly, flooring to 2 decimals.
	withMargin := fairOdds / (1.0 + margin)
	if withMargin > MaxCompositeOdds {
		withMargin = MaxCompositeOdds
	}
	compositeOdds := RoundOdds2(withMargin)
	if compositeOdds < MinCompositeOdds {
		return PriceResult{}, fmt.Errorf("%w: priced composite odds %.2f below minimum %.2f", ErrCompositeOddsOutOfRange, compositeOdds, MinCompositeOdds)
	}

	return PriceResult{
		CompositeOdds:   compositeOdds,
		FairProbability: jointProb,
		MarginApplied:   margin,
		LambdaHome:      lamH,
		LambdaAway:      lamA,
		FitResidual:     rmse,
		TailBound:       doubleTail,
		ModelVersion:    PricingModelVersion,
	}, nil
}
