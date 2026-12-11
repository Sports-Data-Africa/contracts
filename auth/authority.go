package auth

import (
	"strings"
)

const (
	ClientStatusActive     = "ACTIVE"
	ClientStatusSandbox    = "SANDBOX"
	ClientStatusSuspended  = "SUSPENDED"
	ClientStatusTerminated = "TERMINATED"
)

// AuthorityComplete reports whether auth-service supplied a full capability snapshot.
func (c *ClientAuthContext) AuthorityComplete() bool {
	if c == nil || !c.AuthorityPresent {
		return false
	}
	st := strings.ToUpper(strings.TrimSpace(c.ClientStatus))
	if st == "" {
		return false
	}
	if c.EntitlementVersion < 0 {
		return false
	}
	return true
}

// ClientIsActive returns true for ACTIVE or SANDBOX lifecycle states.
func (c *ClientAuthContext) ClientIsActive() bool {
	if c == nil {
		return false
	}
	st := strings.ToUpper(strings.TrimSpace(c.ClientStatus))
	if st == ClientStatusSuspended || st == ClientStatusTerminated {
		return false
	}
	return st == ClientStatusActive || st == ClientStatusSandbox
}

// HasProductCapability checks prematch/live/betting flags from auth (never inferred from plan label).
func (c *ClientAuthContext) HasProductCapability(requiredScope string) bool {
	if c == nil || !c.AuthorityComplete() || !c.ClientIsActive() {
		return false
	}
	switch strings.ToUpper(strings.TrimSpace(requiredScope)) {
	case ScopePrematchRead, "FEEDS_PREMATCH", "PREMATCH_FEED":
		return c.PrematchEnabled
	case ScopeLiveStream, "FEEDS_LIVE", "LIVE_FEED", "LIVE_ODDS":
		return c.LiveEnabled
	case ScopeBetPlacement, "BETS_PLACE", "BET_PLACEMENT":
		return c.BettingEnabled
	case "FEEDS_READ":
		return c.PrematchEnabled || c.LiveEnabled
	default:
		return c.HasScope(requiredScope)
	}
}