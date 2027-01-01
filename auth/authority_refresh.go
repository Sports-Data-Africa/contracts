package auth

import (
	"context"
	"strings"

	authv1 "github.com/Sports-Data-Africa/contracts/auth/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ClientAuthorityRefresher reloads the authoritative capability snapshot for a client_id.
type ClientAuthorityRefresher interface {
	RefreshClientAuthority(ctx context.Context, clientID string) (*ClientAuthContext, error)
}

// RefreshClientAuthority loads the current capability snapshot via auth-service GetClientEntitlements.
func (g *GRPCAuthValidator) RefreshClientAuthority(ctx context.Context, clientID string) (*ClientAuthContext, error) {
	if g == nil || g.client == nil {
		return nil, ErrAuthDependencyUnavailable
	}
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return nil, ErrInvalidCredentials
	}
	resp, err := g.client.GetClientEntitlements(ctx, &authv1.GetClientEntitlementsRequest{ClientId: clientID})
	if err != nil {
		if mapped := mapGRPCError(err); mapped != nil {
			return nil, mapped
		}
		return nil, ErrAuthDependencyUnavailable
	}
	if resp == nil || resp.Authority == nil || !resp.Authority.AuthorityPresent {
		return nil, ErrAuthorityUnavailable
	}
	ac := &ClientAuthContext{
		ClientID:      resp.ClientId,
		ClientName:    resp.ClientId,
		Plan:          resp.Plan,
		Scopes:        resp.Scopes,
		AllowedSports: resp.AllowedSports,
		IPAllowlist:   append([]string(nil), resp.IpAllowlist...),
		RateLimitRPM:  int(resp.RateLimitRpm),
		AuthMethod:    "CLIENT_AUTHORITY_REFRESH",
	}
	applyAuthoritySnapshot(ac, resp.Authority)
	if !ac.AuthorityComplete() || !ac.ClientIsActive() {
		return nil, ErrAccountInactive
	}
	return ac, nil
}

func mapGRPCError(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return nil
	}
	switch st.Code() {
	case codes.Unauthenticated:
		return ErrInvalidCredentials
	case codes.PermissionDenied:
		return ErrEntitlementMissing
	case codes.FailedPrecondition:
		return ErrAccountInactive
	case codes.Unavailable, codes.DeadlineExceeded, codes.Aborted:
		return ErrAuthDependencyUnavailable
	case codes.Internal:
		return ErrAuthDependencyUnavailable
	default:
		return nil
	}
}