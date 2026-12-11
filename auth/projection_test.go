package auth

import (
	"context"
	"testing"
)

type stubProjectionReader struct {
	version int64
	found   bool
	err     error
}

func (s stubProjectionReader) GetFeedProjectionVersion(ctx context.Context, clientID string) (int64, bool, error) {
	return s.version, s.found, s.err
}

func TestEvaluateFeedProjection_StaleAndUnavailable(t *testing.T) {
	ctx := context.Background()
	state, _, _ := EvaluateFeedProjection(ctx, stubProjectionReader{version: 1, found: true}, "CLIENT_1", 2, true)
	if state != FeedProjectionStale {
		t.Fatalf("expected stale, got %v", state)
	}
	state, _, _ = EvaluateFeedProjection(ctx, stubProjectionReader{found: false}, "CLIENT_1", 2, true)
	if state != FeedProjectionUnavailable {
		t.Fatalf("expected unavailable, got %v", state)
	}
	state, _, _ = EvaluateFeedProjection(ctx, stubProjectionReader{version: 3, found: true}, "CLIENT_1", 2, true)
	if state != FeedProjectionReady {
		t.Fatalf("expected ready, got %v", state)
	}
	state, _, _ = EvaluateFeedProjection(ctx, stubProjectionReader{version: 1, found: true}, "CLIENT_1", 0, true)
	if state != FeedProjectionUnavailable {
		t.Fatalf("expected unavailable for version 0, got %v", state)
	}
}