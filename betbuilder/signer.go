package betbuilder

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// QuoteSigner signs Bet Builder quotes using an Ed25519 private key held ONLY by prematch-service.
type QuoteSigner struct {
	keyID      string
	privateKey ed25519.PrivateKey
}

// QuoteVerifier verifies Bet Builder quote tokens using Ed25519 public keys (supporting key rotation via KeyID).
type QuoteVerifier struct {
	publicKeys map[string]ed25519.PublicKey
}

// NewQuoteSigner creates an Ed25519 quote signer from a key ID and 64-byte private key (or 32-byte seed).
func NewQuoteSigner(keyID string, rawKey []byte) (*QuoteSigner, error) {
	kid := strings.TrimSpace(keyID)
	if kid == "" {
		kid = "k1"
	}
	var priv ed25519.PrivateKey
	switch len(rawKey) {
	case ed25519.SeedSize:
		priv = ed25519.NewKeyFromSeed(rawKey)
	case ed25519.PrivateKeySize:
		priv = ed25519.PrivateKey(rawKey)
	default:
		return nil, fmt.Errorf("invalid Ed25519 private key length %d (expected %d or %d)", len(rawKey), ed25519.SeedSize, ed25519.PrivateKeySize)
	}
	return &QuoteSigner{keyID: kid, privateKey: priv}, nil
}

// NewQuoteVerifier creates a QuoteVerifier from a map of KeyID -> Ed25519 public key.
func NewQuoteVerifier(keys map[string]ed25519.PublicKey) (*QuoteVerifier, error) {
	if len(keys) == 0 {
		return nil, ErrVerifierNotConfigured
	}
	clean := make(map[string]ed25519.PublicKey, len(keys))
	for kid, pub := range keys {
		k := strings.TrimSpace(kid)
		if k == "" || len(pub) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("invalid Ed25519 public key for kid %q", kid)
		}
		cp := make(ed25519.PublicKey, ed25519.PublicKeySize)
		copy(cp, pub)
		clean[k] = cp
	}
	return &QuoteVerifier{publicKeys: clean}, nil
}

// NewQuoteSignerFromEnv loads the quote signing private key from BET_BUILDER_QUOTE_PRIVATE_KEY_B64.
// Supports 32-byte seed or 64-byte private key (base64 std or rawurl encoded).
func NewQuoteSignerFromEnv() (*QuoteSigner, error) {
	b64 := strings.TrimSpace(os.Getenv("BET_BUILDER_QUOTE_PRIVATE_KEY_B64"))
	if b64 == "" {
		return nil, ErrVerifierNotConfigured
	}
	raw, err := decodeBase64Flexible(b64)
	if err != nil {
		return nil, fmt.Errorf("invalid BET_BUILDER_QUOTE_PRIVATE_KEY_B64: %w", err)
	}
	kid := strings.TrimSpace(os.Getenv("BET_BUILDER_QUOTE_KEY_ID"))
	return NewQuoteSigner(kid, raw)
}

// NewQuoteVerifierFromEnv loads public keys from BET_BUILDER_QUOTE_PUBLIC_KEYS ("kid1:b64,kid2:b64")
// or single key BET_BUILDER_QUOTE_PUBLIC_KEY_B64 (+ optional BET_BUILDER_QUOTE_KEY_ID, default "k1").
func NewQuoteVerifierFromEnv() (*QuoteVerifier, error) {
	keys := make(map[string]ed25519.PublicKey)
	if multi := strings.TrimSpace(os.Getenv("BET_BUILDER_QUOTE_PUBLIC_KEYS")); multi != "" {
		for _, entry := range strings.Split(multi, ",") {
			kv := strings.SplitN(strings.TrimSpace(entry), ":", 2)
			if len(kv) != 2 {
				continue
			}
			raw, err := decodeBase64Flexible(kv[1])
			if err != nil || len(raw) != ed25519.PublicKeySize {
				return nil, fmt.Errorf("invalid Ed25519 public key for kid %q", kv[0])
			}
			keys[strings.TrimSpace(kv[0])] = ed25519.PublicKey(raw)
		}
	}
	if single := strings.TrimSpace(os.Getenv("BET_BUILDER_QUOTE_PUBLIC_KEY_B64")); single != "" {
		raw, err := decodeBase64Flexible(single)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("invalid BET_BUILDER_QUOTE_PUBLIC_KEY_B64")
		}
		kid := strings.TrimSpace(os.Getenv("BET_BUILDER_QUOTE_KEY_ID"))
		if kid == "" {
			kid = "k1"
		}
		keys[kid] = ed25519.PublicKey(raw)
	}
	if len(keys) == 0 {
		return nil, ErrVerifierNotConfigured
	}
	return NewQuoteVerifier(keys)
}

func decodeBase64Flexible(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if raw, err := base64.StdEncoding.DecodeString(s); err == nil {
		return raw, nil
	}
	return base64.RawURLEncoding.DecodeString(s)
}

// ComputeQuoteHash returns a stable SHA-256 hex digest of a signed quote token.
func ComputeQuoteHash(token string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(token)))
	return hex.EncodeToString(sum[:])
}

// SignQuote canonicalizes the quote payload, populates LegsHash and KeyID, and signs with Ed25519.
func (s *QuoteSigner) SignQuote(payload QuotePayload) (SignedQuote, error) {
	if s == nil || len(s.privateKey) != ed25519.PrivateKeySize {
		return SignedQuote{}, ErrVerifierNotConfigured
	}
	p := payload
	p.KeyID = s.keyID
	p.Legs = NormalizeAndSortLegs(p.Legs)
	p.LegsHash = ComputeLegsHash(p.Legs)
	p.CompositeOdds = RoundOdds2(p.CompositeOdds)
	if p.PricingModelVersion == "" {
		p.PricingModelVersion = PricingModelVersion
	}
	if p.CatalogueVersion == "" {
		p.CatalogueVersion = CatalogueVersion
	}
	if p.RuleVersion == 0 {
		p.RuleVersion = RuleVersion
	}
	if p.VoidPolicy == "" {
		p.VoidPolicy = VoidPolicyVoidGroupOnAnyVoidLeg
	}

	payloadBytes, err := json.Marshal(p)
	if err != nil {
		return SignedQuote{}, err
	}
	sigBytes := ed25519.Sign(s.privateKey, payloadBytes)
	encodedPayload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	encodedSig := base64.RawURLEncoding.EncodeToString(sigBytes)
	token := encodedPayload + "." + encodedSig

	return SignedQuote{
		Payload:   p,
		Signature: encodedSig,
		Token:     token,
		QuoteHash: ComputeQuoteHash(token),
	}, nil
}

// VerifyQuote verifies the Ed25519 signature, expiration, tenant binding, server-derived account mode,
// SportID, allowlist validity, and canonical legs hash integrity.
func (v *QuoteVerifier) VerifyQuote(token string, now time.Time, expectedTenantID, expectedAccountMode string) (*QuotePayload, error) {
	if v == nil || len(v.publicKeys) == 0 {
		return nil, ErrVerifierNotConfigured
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}

	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return nil, fmt.Errorf("%w: malformed quote token", ErrQuoteInvalid)
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("%w: invalid payload encoding", ErrQuoteInvalid)
	}
	sigBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		return nil, fmt.Errorf("%w: invalid signature encoding", ErrQuoteInvalid)
	}

	var p QuotePayload
	if err := json.Unmarshal(payloadBytes, &p); err != nil {
		return nil, fmt.Errorf("%w: malformed quote payload", ErrQuoteInvalid)
	}

	pub, ok := v.publicKeys[strings.TrimSpace(p.KeyID)]
	if !ok || !ed25519.Verify(pub, payloadBytes, sigBytes) {
		return nil, fmt.Errorf("%w: signature verification failed", ErrQuoteInvalid)
	}

	nowUnix := now.UTC().Unix()
	if p.ExpiresAtUnix <= 0 || nowUnix > p.ExpiresAtUnix {
		return nil, fmt.Errorf("%w: quote expired at %d (now %d)", ErrQuoteExpired, p.ExpiresAtUnix, nowUnix)
	}
	if p.IssuedAtUnix > nowUnix+5 {
		return nil, fmt.Errorf("%w: quote issued in the future", ErrQuoteInvalid)
	}

	if expTenant := strings.TrimSpace(expectedTenantID); expTenant != "" && !strings.EqualFold(strings.TrimSpace(p.TenantID), expTenant) {
		return nil, fmt.Errorf("%w: expected %s got %s", ErrQuoteTenantMismatch, expTenant, p.TenantID)
	}
	if expMode := strings.ToUpper(strings.TrimSpace(expectedAccountMode)); expMode != "" && strings.ToUpper(strings.TrimSpace(p.AccountMode)) != expMode {
		return nil, fmt.Errorf("%w: expected %s got %s", ErrQuoteAccountMismatch, expMode, p.AccountMode)
	}

	if p.SportID != 1 {
		return nil, ErrUnsupportedSport
	}
	if p.VoidPolicy != VoidPolicyVoidGroupOnAnyVoidLeg {
		return nil, fmt.Errorf("%w: unsupported void policy %q", ErrQuoteInvalid, p.VoidPolicy)
	}
	if p.CompositeOdds < MinCompositeOdds || p.CompositeOdds > MaxCompositeOdds {
		return nil, ErrCompositeOddsOutOfRange
	}
	if len(p.Legs) < MinLegsPerGroup || len(p.Legs) > MaxLegsPerGroup {
		return nil, ErrInvalidLegCount
	}
	recomputedHash := ComputeLegsHash(p.Legs)
	if recomputedHash != p.LegsHash {
		return nil, fmt.Errorf("%w: legs hash mismatch", ErrQuoteLegsMismatch)
	}
	if _, err := CheckConflictsAndRedundancy(p.SportID, p.Legs); err != nil {
		return nil, err
	}

	return &p, nil
}
