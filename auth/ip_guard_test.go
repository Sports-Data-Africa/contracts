package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExtractTrustedClientIP_AntiSpoofing(t *testing.T) {
	trusted := []string{"127.0.0.1/32", "172.16.0.0/12"}

	// 1. Untrusted external peer trying to spoof X-Forwarded-For and CF-Connecting-IP
	req := httptest.NewRequest(http.MethodGet, "/api/v1/client/fixtures", nil)
	req.RemoteAddr = "198.51.100.44:54321"
	req.Header.Set("X-Forwarded-For", "203.0.113.10")
	req.Header.Set("CF-Connecting-IP", "203.0.113.10")
	if got := ExtractTrustedClientIP(req, trusted); got != "198.51.100.44" {
		t.Fatalf("untrusted peer spoofed IP: got %q, want 198.51.100.44", got)
	}

	// 2. Trusted Docker proxy (Caddy) with client-prepended spoof + real edge IP
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/client/fixtures", nil)
	req2.RemoteAddr = "172.18.0.5:41234"
	req2.Header.Set("X-Forwarded-For", "1.2.3.4, 203.0.113.99, 172.18.0.2")
	if got := ExtractTrustedClientIP(req2, trusted); got != "203.0.113.99" {
		t.Fatalf("must pick rightmost non-proxy XFF IP: got %q, want 203.0.113.99", got)
	}

	// 3. Trusted proxy with CF-Connecting-IP
	req3 := httptest.NewRequest(http.MethodGet, "/api/v1/client/fixtures", nil)
	req3.RemoteAddr = "172.18.0.5:41234"
	req3.Header.Set("CF-Connecting-IP", "::ffff:203.0.113.77")
	if got := ExtractTrustedClientIP(req3, trusted); got != "203.0.113.77" {
		t.Fatalf("IPv4-mapped IPv6 must normalize: got %q, want 203.0.113.77", got)
	}
}

func TestCheckIPAllowlist_ProductionAndSandboxEdges(t *testing.T) {
	// Production: allowed exact IP & CIDR & IPv6 & IPv4-mapped IPv6
	allow := []string{"203.0.113.10/32", "198.51.100.0/24", "2001:db8::/32"}
	for _, ip := range []string{"203.0.113.10", "::ffff:203.0.113.10", "198.51.100.42", "2001:db8::1"} {
		if ok, reason := CheckIPAllowlist(ip, allow, true); !ok {
			t.Fatalf("expected %s allowed, got reason=%s", ip, reason)
		}
	}

	// Production: disallowed IP
	if ok, reason := CheckIPAllowlist("192.0.2.5", allow, true); ok || reason != "IP_NOT_IN_ALLOWLIST" {
		t.Fatalf("expected IP_NOT_IN_ALLOWLIST, got ok=%v reason=%s", ok, reason)
	}

	// Production: empty allowlist fails closed
	if ok, reason := CheckIPAllowlist("203.0.113.10", nil, true); ok || reason != "EMPTY_ALLOWLIST" {
		t.Fatalf("expected EMPTY_ALLOWLIST, got ok=%v reason=%s", ok, reason)
	}

	// Production: wildcard prohibited
	if ok, reason := CheckIPAllowlist("203.0.113.10", []string{"0.0.0.0/0"}, true); ok || reason != "WILDCARD_PROHIBITED" {
		t.Fatalf("expected WILDCARD_PROHIBITED, got ok=%v reason=%s", ok, reason)
	}

	// Production: malformed CIDR fails closed
	if ok, reason := CheckIPAllowlist("203.0.113.10", []string{"not-a-cidr/99"}, true); ok || reason != "MALFORMED_ALLOWLIST" {
		t.Fatalf("expected MALFORMED_ALLOWLIST, got ok=%v reason=%s", ok, reason)
	}

	// Sandbox: empty allowlist allowed
	if ok, _ := CheckIPAllowlist("192.0.2.5", nil, false); !ok {
		t.Fatal("sandbox with empty allowlist should be allowed")
	}
}

func TestEnforceIPPolicy_StagedObserveAndClientRollout(t *testing.T) {
	t.Setenv("IP_ALLOWLIST_ENFORCEMENT_MODE", "observe")
	t.Setenv("IP_ALLOWLIST_ENFORCE_CLIENTS", "CLIENT_ENFORCED")

	// Non-enrolled client in observe mode -> allowed=true, enforced=false, reason populated for audit log
	allowed, enforced, reason := EnforceIPPolicy("CLIENT_OBSERVE", "192.0.2.5", []string{"203.0.113.10/32"}, true)
	if !allowed || enforced || reason != "IP_NOT_IN_ALLOWLIST" {
		t.Fatalf("observe mode unexpected: allowed=%v enforced=%v reason=%s", allowed, enforced, reason)
	}

	// Enrolled client -> blocked with enforced=true
	allowed, enforced, reason = EnforceIPPolicy("CLIENT_ENFORCED", "192.0.2.5", []string{"203.0.113.10/32"}, true)
	if allowed || !enforced || reason != "IP_NOT_IN_ALLOWLIST" {
		t.Fatalf("per-client enforce unexpected: allowed=%v enforced=%v reason=%s", allowed, enforced, reason)
	}

	// Global enforce mode -> blocks all clients
	t.Setenv("IP_ALLOWLIST_ENFORCEMENT_MODE", "enforce")
	allowed, enforced, reason = EnforceIPPolicy("CLIENT_OBSERVE", "192.0.2.5", []string{"203.0.113.10/32"}, true)
	if allowed || !enforced || reason != "IP_NOT_IN_ALLOWLIST" {
		t.Fatalf("global enforce unexpected: allowed=%v enforced=%v reason=%s", allowed, enforced, reason)
	}
}

func TestIPGuardMode_ProductionDefaultsToEnforce(t *testing.T) {
	t.Setenv("IP_ALLOWLIST_ENFORCEMENT_MODE", "")
	t.Setenv("APP_ENV", "production")
	t.Setenv("ENVIRONMENT", "")
	t.Setenv("GO_ENV", "")

	if got := IPGuardMode(); got != "enforce" {
		t.Fatalf("production must default to enforce, got %q", got)
	}
	allowed, enforced, reason := EnforceIPPolicy("CLIENT_PROD", "192.0.2.5", []string{"203.0.113.10/32"}, true)
	if allowed || !enforced || reason != "IP_NOT_IN_ALLOWLIST" {
		t.Fatalf("production default enforce unexpected: allowed=%v enforced=%v reason=%s", allowed, enforced, reason)
	}

	// Explicit override to observe still works for controlled rollouts
	t.Setenv("IP_ALLOWLIST_ENFORCEMENT_MODE", "observe")
	if got := IPGuardMode(); got != "observe" {
		t.Fatalf("explicit observe override failed, got %q", got)
	}
}
