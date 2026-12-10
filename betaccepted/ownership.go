package betaccepted

import (
	"fmt"
	"strings"
)

// ContractVersion is the persisted financial_ownership contract version on bet.accepted events.
const ContractVersion = "v1"

const (
	OwnershipPlatformFunded = "PLATFORM_FUNDED"
	OwnershipExternalFunded = "EXTERNAL_FUNDED"
	OwnershipSandbox        = "SANDBOX"
)

// FundingSignals is the normalized intake view of a bet.accepted financial envelope.
type FundingSignals struct {
	EventID               string
	BetID                 string
	ClientID              string
	ExternalBetID         string
	FinancialOwnership    string
	ContractVersion       string
	Origin                string
	AccountType           string
	IsUnfunded            bool
	IsTest                bool
	IsTestBet             bool
	CanonicalFixtureID    string
}

// ValidatedFunding is the authoritative settlement classification after validation.
type ValidatedFunding struct {
	Ownership     string
	IsUnfunded    bool
	IsSandboxTest bool
	Origin        string
	AccountType   string
}

func isAuthoritativeCanonicalFixtureID(id string) bool {
	id = strings.TrimSpace(id)
	return strings.HasPrefix(id, "SPD-")
}

// ValidateFinancialOwnership enforces the v1 ownership contract. Missing or unknown ownership fails closed.
func ValidateFinancialOwnership(in FundingSignals) (ValidatedFunding, error) {
	ownership := strings.ToUpper(strings.TrimSpace(in.FinancialOwnership))
	if ownership == "" {
		return ValidatedFunding{}, fmt.Errorf("missing financial_ownership")
	}
	switch ownership {
	case OwnershipPlatformFunded, OwnershipExternalFunded, OwnershipSandbox:
	default:
		return ValidatedFunding{}, fmt.Errorf("unknown financial_ownership %q", in.FinancialOwnership)
	}
	if v := strings.TrimSpace(in.ContractVersion); v != "" && v != ContractVersion {
		return ValidatedFunding{}, fmt.Errorf("unsupported financial_ownership_contract_version %q", in.ContractVersion)
	}
	if strings.TrimSpace(in.ClientID) == "" {
		return ValidatedFunding{}, fmt.Errorf("missing client_id")
	}
	if strings.TrimSpace(in.BetID) == "" {
		return ValidatedFunding{}, fmt.Errorf("missing bet_id")
	}

	origin := strings.TrimSpace(in.Origin)
	accountType := strings.TrimSpace(in.AccountType)
	isTest := in.IsTest || in.IsTestBet
	ext := strings.TrimSpace(in.ExternalBetID)
	canonical := strings.TrimSpace(in.CanonicalFixtureID)

	switch ownership {
	case OwnershipSandbox:
		if !isTest {
			return ValidatedFunding{}, fmt.Errorf("SANDBOX ownership requires is_test or is_test_bet")
		}
		if in.IsUnfunded {
			return ValidatedFunding{}, fmt.Errorf("SANDBOX ownership must not set is_unfunded")
		}
		if origin != "" && !strings.EqualFold(origin, "test_sandbox") {
			return ValidatedFunding{}, fmt.Errorf("SANDBOX ownership requires origin test_sandbox")
		}
		if accountType != "" && !strings.EqualFold(accountType, "SANDBOX") {
			return ValidatedFunding{}, fmt.Errorf("SANDBOX ownership requires account_type SANDBOX")
		}
		if ext != "" {
			return ValidatedFunding{}, fmt.Errorf("SANDBOX ownership must not include external_bet_id")
		}
		if origin == "" {
			origin = "test_sandbox"
		}
		if accountType == "" {
			accountType = "SANDBOX"
		}
		return ValidatedFunding{
			Ownership:     ownership,
			IsUnfunded:    false,
			IsSandboxTest: true,
			Origin:        origin,
			AccountType:   accountType,
		}, nil

	case OwnershipExternalFunded:
		if !in.IsUnfunded {
			return ValidatedFunding{}, fmt.Errorf("EXTERNAL_FUNDED ownership requires is_unfunded=true")
		}
		if isTest {
			return ValidatedFunding{}, fmt.Errorf("EXTERNAL_FUNDED ownership cannot be combined with test flags")
		}
		if ext == "" {
			return ValidatedFunding{}, fmt.Errorf("EXTERNAL_FUNDED ownership requires external_bet_id")
		}
		if ext == in.BetID {
			return ValidatedFunding{}, fmt.Errorf("external_bet_id must not equal bet_id")
		}
		if origin != "" && !strings.EqualFold(origin, "b2b_external") {
			return ValidatedFunding{}, fmt.Errorf("EXTERNAL_FUNDED ownership requires origin b2b_external")
		}
		if accountType != "" && !strings.EqualFold(accountType, "external_book") {
			return ValidatedFunding{}, fmt.Errorf("EXTERNAL_FUNDED ownership requires account_type external_book")
		}
		if !isAuthoritativeCanonicalFixtureID(canonical) {
			return ValidatedFunding{}, fmt.Errorf("EXTERNAL_FUNDED requires canonical_fixture_id SPD-* (got %q)", canonical)
		}
		if origin == "" {
			origin = "b2b_external"
		}
		if accountType == "" {
			accountType = "external_book"
		}
		return ValidatedFunding{
			Ownership:     ownership,
			IsUnfunded:    true,
			IsSandboxTest: false,
			Origin:        origin,
			AccountType:   accountType,
		}, nil

	case OwnershipPlatformFunded:
		if in.IsUnfunded {
			return ValidatedFunding{}, fmt.Errorf("PLATFORM_FUNDED ownership requires is_unfunded=false")
		}
		if isTest {
			return ValidatedFunding{}, fmt.Errorf("PLATFORM_FUNDED ownership cannot be combined with test flags")
		}
		if ext != "" {
			return ValidatedFunding{}, fmt.Errorf("PLATFORM_FUNDED ownership must not include external_bet_id")
		}
		if origin != "" && !strings.EqualFold(origin, "platform") {
			return ValidatedFunding{}, fmt.Errorf("PLATFORM_FUNDED ownership requires origin platform")
		}
		if accountType != "" && !strings.EqualFold(accountType, "platform") {
			return ValidatedFunding{}, fmt.Errorf("PLATFORM_FUNDED ownership requires account_type platform")
		}
		if strings.EqualFold(origin, "b2b_external") || strings.EqualFold(accountType, "external_book") {
			return ValidatedFunding{}, fmt.Errorf("PLATFORM_FUNDED contradicts external origin/account markers")
		}
		if !isAuthoritativeCanonicalFixtureID(canonical) {
			return ValidatedFunding{}, fmt.Errorf("PLATFORM_FUNDED requires canonical_fixture_id SPD-* (got %q)", canonical)
		}
		if origin == "" {
			origin = "platform"
		}
		if accountType == "" {
			accountType = "platform"
		}
		return ValidatedFunding{
			Ownership:     ownership,
			IsUnfunded:    false,
			IsSandboxTest: false,
			Origin:        origin,
			AccountType:   accountType,
		}, nil
	default:
		return ValidatedFunding{}, fmt.Errorf("unknown financial_ownership %q", ownership)
	}
}