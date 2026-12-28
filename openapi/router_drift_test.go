package openapi_test

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// Public B2B paths documented in openapi.yaml must be registered on prematch-service clientAuth routes.
func TestPublicOpenAPIPathsRegisteredInPrematchRouter(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))
	openapiPath := filepath.Join(repoRoot, "contracts", "openapi", "openapi.yaml")
	routerPath := filepath.Join(repoRoot, "prematch-service", "app", "router", "router.go")

	openapiBytes, err := os.ReadFile(openapiPath)
	if err != nil {
		t.Fatalf("read openapi: %v", err)
	}
	routerBytes, err := os.ReadFile(routerPath)
	if err != nil {
		t.Fatalf("read router: %v", err)
	}

	docPaths := extractOpenAPIPaths(string(openapiBytes))
	if len(docPaths) == 0 {
		t.Fatal("no paths extracted from openapi.yaml")
	}

	registered := extractClientAuthRoutes(string(routerBytes))

	for _, p := range docPaths {
		norm := normalizeOpenAPIPath(p)
		if !registered[norm] {
			t.Errorf("documented OpenAPI path %q (norm %q) is not registered on clientAuth in prematch router", p, norm)
		}
	}

	// Bet contract must not require provider IDs on the public schema.
	if strings.Contains(string(openapiBytes), "required: [fixture_id, provider_market_id") {
		t.Error("openapi bet leg must not require provider_market_id on public contract")
	}
	if !strings.Contains(string(openapiBytes), "canonical_market_id") {
		t.Error("openapi bet leg must document canonical_market_id")
	}

	// Unregistered sandbox generator must stay out of the public contract.
	if strings.Contains(string(openapiBytes), "/client/sandbox/generate") {
		t.Error("public openapi must not document /client/sandbox/generate (route not registered)")
	}
}

var pathLineRe = regexp.MustCompile(`(?m)^  (/client/[\w/{}\-]+):`)

func extractOpenAPIPaths(yaml string) []string {
	matches := pathLineRe.FindAllStringSubmatch(yaml, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m[1])
	}
	return out
}

var clientAuthRouteRe = regexp.MustCompile(`clientAuth\.(GET|POST|PUT|DELETE|PATCH)\("([^"]+)"`)

func extractClientAuthRoutes(routerGo string) map[string]bool {
	out := make(map[string]bool)
	for _, m := range clientAuthRouteRe.FindAllStringSubmatch(routerGo, -1) {
		segment := m[2]
		if !strings.HasPrefix(segment, "/") {
			segment = "/" + segment
		}
		out["/client"+segment] = true
	}
	return out
}

func normalizeOpenAPIPath(p string) string {
	s := strings.ReplaceAll(p, "{", ":")
	return strings.ReplaceAll(s, "}", "")
}