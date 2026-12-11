package auth

import (
	"fmt"
	"os"
	"strings"

	googlegrpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

// DialAuthService opens a gRPC client connection to auth-service.
// Production requires TLS (AUTH_GRPC_TLS / AUTH_GRPC_CA_CERT) or an explicit
// AUTH_GRPC_INSECURE=true acknowledgement for a trusted private network.
func DialAuthService(addr string, requireSecureTransport bool) (*googlegrpc.ClientConn, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return nil, fmt.Errorf("auth gRPC address is required")
	}

	caFile := strings.TrimSpace(os.Getenv("AUTH_GRPC_CA_CERT"))
	useTLS := strings.EqualFold(strings.TrimSpace(os.Getenv("AUTH_GRPC_TLS")), "true") || caFile != ""
	insecureOK := strings.EqualFold(strings.TrimSpace(os.Getenv("AUTH_GRPC_INSECURE")), "true")

	if requireSecureTransport && !useTLS && !insecureOK {
		return nil, fmt.Errorf("production auth gRPC requires AUTH_GRPC_TLS=true, AUTH_GRPC_CA_CERT, or explicit AUTH_GRPC_INSECURE=true on a trusted network")
	}

	var creds credentials.TransportCredentials
	if useTLS {
		if caFile != "" {
			tlsCreds, err := credentials.NewClientTLSFromFile(caFile, "")
			if err != nil {
				return nil, fmt.Errorf("load AUTH_GRPC_CA_CERT: %w", err)
			}
			creds = tlsCreds
		} else {
			creds = credentials.NewTLS(nil)
		}
	} else {
		creds = insecure.NewCredentials()
	}

	return googlegrpc.Dial(addr, googlegrpc.WithTransportCredentials(creds))
}