package betaccepted

import "testing"

func TestValidateFinancialOwnership_PlatformFunded(t *testing.T) {
	v, err := ValidateFinancialOwnership(FundingSignals{
		BetID:              "B1",
		ClientID:           "platform-a",
		FinancialOwnership: OwnershipPlatformFunded,
		ContractVersion:    ContractVersion,
		Origin:             "platform",
		AccountType:        "platform",
		IsUnfunded:         false,
		CanonicalFixtureID: "SPD-FB-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v.IsUnfunded || v.IsSandboxTest {
		t.Fatalf("expected wallet-funded platform profile, got %+v", v)
	}
}

func TestValidateFinancialOwnership_RejectsMissingOwnership(t *testing.T) {
	if _, err := ValidateFinancialOwnership(FundingSignals{
		BetID: "B1", ClientID: "c1", CanonicalFixtureID: "SPD-FB-1",
	}); err == nil {
		t.Fatal("expected error for missing ownership")
	}
}

func TestValidateFinancialOwnership_RejectsInferredPlatformWithoutOwnership(t *testing.T) {
	if _, err := ValidateFinancialOwnership(FundingSignals{
		BetID:              "B1",
		ClientID:           "c1",
		Origin:             "platform",
		AccountType:        "platform",
		IsUnfunded:         false,
		CanonicalFixtureID: "SPD-FB-1",
	}); err == nil {
		t.Fatal("must not infer PLATFORM_FUNDED without explicit ownership")
	}
}

func TestValidateFinancialOwnership_Sandbox(t *testing.T) {
	v, err := ValidateFinancialOwnership(FundingSignals{
		BetID:              "B1",
		ClientID:           "sandbox",
		FinancialOwnership: OwnershipSandbox,
		ContractVersion:    ContractVersion,
		Origin:             "test_sandbox",
		AccountType:        "SANDBOX",
		IsTestBet:          true,
		CanonicalFixtureID: "SPD-FB-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !v.IsSandboxTest || v.IsUnfunded {
		t.Fatalf("unexpected sandbox profile: %+v", v)
	}
}

func TestValidateFinancialOwnership_External(t *testing.T) {
	_, err := ValidateFinancialOwnership(FundingSignals{
		BetID:              "B1",
		ClientID:           "client-b",
		ExternalBetID:      "EXT-9",
		FinancialOwnership: OwnershipExternalFunded,
		ContractVersion:    ContractVersion,
		Origin:             "b2b_external",
		AccountType:        "external_book",
		IsUnfunded:         true,
		CanonicalFixtureID: "SPD-FB-9",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}