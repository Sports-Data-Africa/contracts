package auth

import (
	"net"
	"net/http"
	"os"
	"strings"
)

// DefaultTrustedProxyCIDRs covers ONLY loopback and standard Docker bridge subnets (where Caddy runs).
// Broad private ranges (10.0.0.0/8, 192.168.0.0/16) are intentionally NOT trusted by default.
// In production, set TRUSTED_PROXY_CIDRS explicitly to Caddy's exact IP/CIDR.
var DefaultTrustedProxyCIDRs = []string{
	"127.0.0.1/32",
	"::1/128",
	"172.17.0.0/16",
	"172.18.0.0/16",
}

// TrustedProxyCIDRsFromEnv returns explicitly configured trusted proxy CIDRs, or DefaultTrustedProxyCIDRs if unset.
// Setting TRUSTED_PROXY_CIDRS=none disables trusting any forwarding headers (always uses TCP RemoteAddr).
func TrustedProxyCIDRsFromEnv() []string {
	raw := strings.TrimSpace(os.Getenv("TRUSTED_PROXY_CIDRS"))
	if raw == "" {
		return DefaultTrustedProxyCIDRs
	}
	if strings.EqualFold(raw, "none") {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// NormalizeIP parses an IP string (stripping optional port/brackets) and normalizes IPv4-mapped IPv6
// addresses (e.g. ::ffff:203.0.113.10) into canonical 4-byte IPv4 form.
func NormalizeIP(raw string) net.IP {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	}
	s = strings.Trim(s, "[]")
	ip := net.ParseIP(s)
	if ip == nil {
		return nil
	}
	if v4 := ip.To4(); v4 != nil {
		return v4
	}
	return ip
}

func ipInCIDRs(ip net.IP, cidrs []string) bool {
	if ip == nil || len(cidrs) == 0 {
		return false
	}
	for _, raw := range cidrs {
		c := strings.TrimSpace(raw)
		if c == "" {
			continue
		}
		if strings.Contains(c, "/") {
			_, network, err := net.ParseCIDR(c)
			if err != nil {
				continue
			}
			if network.Contains(ip) {
				return true
			}
		} else {
			other := NormalizeIP(c)
			if other != nil && other.Equal(ip) {
				return true
			}
		}
	}
	return false
}

// ExtractTrustedClientIP determines the real caller IP safely:
//   - Always starts from the TCP peer IP (req.RemoteAddr).
//   - ONLY trusts forwarding headers (CF-Connecting-IP, X-Forwarded-For) when the direct TCP peer
//     belongs to trustedProxyCIDRs. Untrusted callers cannot spoof forwarding headers.
//   - For X-Forwarded-For, walks from right to left and returns the rightmost IP that is NOT a trusted proxy.
func ExtractTrustedClientIP(req *http.Request, trustedProxyCIDRs []string) string {
	if req == nil {
		return ""
	}
	peerIP := NormalizeIP(req.RemoteAddr)
	if peerIP == nil {
		return ""
	}
	if !ipInCIDRs(peerIP, trustedProxyCIDRs) {
		return peerIP.String()
	}

	// Cloudflare / edge-injected single-value header (only trusted because direct peer is a trusted proxy)
	if cf := NormalizeIP(req.Header.Get("CF-Connecting-IP")); cf != nil && !ipInCIDRs(cf, trustedProxyCIDRs) {
		return cf.String()
	}

	// Rightmost non-proxy hop in X-Forwarded-For (prevents client-prepended spoofing)
	if xff := strings.TrimSpace(req.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		for i := len(parts) - 1; i >= 0; i-- {
			cand := NormalizeIP(parts[i])
			if cand == nil {
				continue
			}
			if !ipInCIDRs(cand, trustedProxyCIDRs) {
				return cand.String()
			}
		}
	}
	return peerIP.String()
}

// CheckIPAllowlist evaluates whether clientIP is permitted by allowlist.
// In production:
//   - Empty allowlist fails closed (EMPTY_ALLOWLIST).
//   - Wildcards (0.0.0.0/0, ::/0, *) are rejected (WILDCARD_PROHIBITED).
//   - Malformed CIDR entries are rejected (MALFORMED_ALLOWLIST).
// In sandbox/non-production:
//   - Empty allowlist is allowed; explicit entries are still honored if configured.
func CheckIPAllowlist(clientIP string, allowlist []string, isProduction bool) (bool, string) {
	ip := NormalizeIP(clientIP)
	if ip == nil {
		if isProduction {
			return false, "INVALID_SOURCE_IP"
		}
		return true, ""
	}
	if len(allowlist) == 0 {
		if isProduction {
			return false, "EMPTY_ALLOWLIST"
		}
		return true, ""
	}

	matched := false
	for _, raw := range allowlist {
		entry := strings.TrimSpace(raw)
		if entry == "" {
			continue
		}
		if entry == "*" || entry == "0.0.0.0/0" || entry == "::/0" {
			if isProduction {
				return false, "WILDCARD_PROHIBITED"
			}
			matched = true
			continue
		}
		if strings.Contains(entry, "/") {
			_, network, err := net.ParseCIDR(entry)
			if err != nil {
				if isProduction {
					return false, "MALFORMED_ALLOWLIST"
				}
				continue
			}
			if network.Contains(ip) {
				matched = true
			}
		} else {
			allowedIP := NormalizeIP(entry)
			if allowedIP == nil {
				if isProduction {
					return false, "MALFORMED_ALLOWLIST"
				}
				continue
			}
			if allowedIP.Equal(ip) {
				matched = true
			}
		}
	}
	if matched {
		return true, ""
	}
	return false, "IP_NOT_IN_ALLOWLIST"
}

// IPGuardMode returns "enforce" or "observe".
// In production (APP_ENV/ENVIRONMENT/GO_ENV=production), it defaults to "enforce" (fail-closed)
// unless explicitly overridden with IP_ALLOWLIST_ENFORCEMENT_MODE=observe.
// In non-production environments, it defaults to "observe" unless set to "enforce".
func IPGuardMode() string {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("IP_ALLOWLIST_ENFORCEMENT_MODE"))) {
	case "enforce":
		return "enforce"
	case "observe":
		return "observe"
	}
	for _, envKey := range []string{"APP_ENV", "ENVIRONMENT", "GO_ENV"} {
		v := strings.ToLower(strings.TrimSpace(os.Getenv(envKey)))
		if v == "production" || v == "prod" {
			return "enforce"
		}
	}
	return "observe"
}

// ShouldEnforceIPForClient returns true when global mode is "enforce" OR clientID is explicitly listed
// in IP_ALLOWLIST_ENFORCE_CLIENTS (comma-separated) for client-by-client staged rollout.
func ShouldEnforceIPForClient(clientID string) bool {
	if IPGuardMode() == "enforce" {
		return true
	}
	cid := strings.TrimSpace(clientID)
	if cid == "" {
		return false
	}
	for _, entry := range strings.Split(os.Getenv("IP_ALLOWLIST_ENFORCE_CLIENTS"), ",") {
		if strings.EqualFold(strings.TrimSpace(entry), cid) {
			return true
		}
	}
	return false
}

// EnforceIPPolicy combines CheckIPAllowlist with staged observe/enforce rollout semantics.
// Returns (requestAllowed, wasEnforced, reason).
func EnforceIPPolicy(clientID, clientIP string, allowlist []string, isProduction bool) (bool, bool, string) {
	ok, reason := CheckIPAllowlist(clientIP, allowlist, isProduction)
	if ok {
		return true, false, ""
	}
	if ShouldEnforceIPForClient(clientID) {
		return false, true, reason
	}
	// Observe mode: allow request while surfacing reason for structured audit logging.
	return true, false, reason
}
