package auth

import "context"

// FeedProjectionState is the result of comparing authoritative entitlement version with a local feed projection.
type FeedProjectionState int

const (
	FeedProjectionReady FeedProjectionState = iota
	FeedProjectionUnavailable
	FeedProjectionStale
)

// FeedProjectionReader reads the applied feed entitlement projection version for a client.
type FeedProjectionReader interface {
	GetFeedProjectionVersion(ctx context.Context, clientID string) (version int64, found bool, err error)
}

// EvaluateFeedProjection compares authoritative entitlement version with the local projection store.
// Sandbox callers may skip the check by passing requireProjection=false.
func EvaluateFeedProjection(ctx context.Context, reader FeedProjectionReader, clientID string, authoritativeVersion int64, requireProjection bool) (FeedProjectionState, int64, error) {
	if !requireProjection {
		return FeedProjectionReady, 0, nil
	}
	if authoritativeVersion <= 0 {
		return FeedProjectionUnavailable, 0, nil
	}
	if reader == nil {
		return FeedProjectionUnavailable, 0, nil
	}
	observed, found, err := reader.GetFeedProjectionVersion(ctx, clientID)
	if err != nil {
		return FeedProjectionUnavailable, observed, err
	}
	if !found {
		return FeedProjectionUnavailable, 0, nil
	}
	if observed < authoritativeVersion {
		return FeedProjectionStale, observed, nil
	}
	return FeedProjectionReady, observed, nil
}