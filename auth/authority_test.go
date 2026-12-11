package auth

import "testing"

func TestClientAuthContext_AuthorityComplete_FailClosed(t *testing.T) {
	ac := &ClientAuthContext{AuthorityPresent: false, ClientStatus: "ACTIVE", EntitlementVersion: 1}
	if ac.AuthorityComplete() {
		t.Fatal("expected incomplete authority when AuthorityPresent is false")
	}
	ac.AuthorityPresent = true
	ac.ClientStatus = ""
	if ac.AuthorityComplete() {
		t.Fatal("expected incomplete when status missing")
	}
	ac.ClientStatus = ClientStatusActive
	if !ac.AuthorityComplete() {
		t.Fatal("expected complete authority snapshot")
	}
}

func TestClientAuthContext_ClientIsActive_RejectsSuspendedEvenIfSandboxEnv(t *testing.T) {
	ac := &ClientAuthContext{
		AuthorityPresent: true,
		ClientStatus:     ClientStatusSuspended,
		EntitlementVersion: 1,
	}
	if ac.ClientIsActive() {
		t.Fatal("suspended client must not be active")
	}
}

func TestClientAuthContext_HasProductCapability(t *testing.T) {
	ac := &ClientAuthContext{
		AuthorityPresent: true,
		ClientStatus:     ClientStatusActive,
		EntitlementVersion: 1,
		PrematchEnabled:  true,
		LiveEnabled:      false,
	}
	if !ac.HasProductCapability(ScopePrematchRead) {
		t.Fatal("expected prematch capability")
	}
	if ac.HasProductCapability(ScopeLiveStream) {
		t.Fatal("live must remain disabled without flag")
	}
}