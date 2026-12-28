# SportsData Africa — Platform Contracts (`github.com/Sports-Data-Africa/contracts`)

**Current Version:** `v1.4.1` (see [`VERSION`](./VERSION))

The `contracts` module is the authoritative shared foundation across all SportsData Africa microservices (`prematch-service`, `live-service`, `auth-service`, `bets-service`, `settlement-service`, `results-service`, `wallet-service`). It enforces canonical identity invariants, market grading rules, B2B payload sanitization, gRPC authentication contracts, and cross-service domain events.

---

## 1. Core Architecture & Identity Layer Separation

SportsData Africa enforces a strict separation between **Fixture Identity**, **League/Competition Identity**, and **Market Identity**:

| Identity Layer | External B2B / Client Identifier | Internal Provider Alias | Authoritative Package |
| :--- | :--- | :--- | :--- |
| **Fixture ID** | SDA Canonical Fixture ID (`SPD-FB-100001` / 8-digit canonical ID) | Preserved in `fixture_aliases` (`provider` + `provider_fixture_id`) for live linking & settlement | `contracts/identity`, `contracts/canonical` |
| **League / Competition ID** | Unified Canonical Tournament ID (e.g. `17` Premier League, `18` La Liga, `7` UCL, `4512` FKF PL, `132` NBA) | Mapped via `provider_competition_mappings` (fail-closed on unverified third-party IDs) | Service `identity/competition_resolver` |
| **Market & Selection ID** | Permanent `canonical_market_id` (176-entry manifest) + `canonical_market_code` + `period` + `line`/`specifier` | Mapped internally via `contracts/market/provider_mapping.go` (never exposed on client wire) | `contracts/market` |

### Key Invariants
1. **Fixture Resolver Never Modifies League Identity**: [`identity.Engine.ResolveCanonicalID`](./identity/engine.go) resolves `provider_fixture_id -> CanonicalFixtureID` only. It never invents fixture IDs on a miss (`ErrAliasNotFound`) and never alters competition IDs.
2. **Prefix-Safe Alias Resolution**: [`identity.NormalizeProviderFixtureID`](./identity/engine.go) strips `sr:match:` and `sr:sport_event:` in any order (including repeated prefixes and whitespace), rejects bare prefixes without an underlying ID, and preserves both the original trimmed provider reference and the stripped ID in L1/L2 caches and MySQL.
3. **Database Authority Over Cache**: Cache writes in [`identity.TieredIdentityCache`](./identity/cache.go) occur only after authoritative repository writes succeed, and repository errors are never masked by cache misses.
4. **Zero Provider Leakage**: [`b2b`](./b2b) enforces that external B2B payloads and webhooks never expose internal upstream provider names.

---

## 2. Package Reference

- **`canonical/`** — Canonical fixture ID formatting/validation (`SPD-<SPORT>-<SEQ>`), natural match candidate cleaning (`NaturalCandidate`), team name normalization, and canonical provider code normalization (`NormalizeProvider`).
- **`identity/`** — Grade-A 3-tier fixture identity resolution engine (`Engine`, `L1Cache`, `TieredIdentityCache`, MySQL `Repository`), JIT live event matching (`ResolveJITLiveEvent`), and settleability gating (`EvaluateSettleability`).
- **`market/`** — Permanent, lifetime-immutable 176-entry G-Sports `canonical_market_id` manifest (`canonical_ids.go`, keyed by `(sport_id, canonical_market_code, period)` with retired-ID reservation), multi-sport settlement grading rules across all 12 released sports, and internal provider market mapping.
- **`betaccepted/`** — Shared `bet.accepted` financial ownership contract (`v1`) enforcing fail-closed separation between `PLATFORM_FUNDED` (`origin="platform"`, `account_type="platform"`, `is_unfunded=false`), `EXTERNAL_FUNDED` (`origin="b2b_external"`, `account_type="external_book"`, `is_unfunded=true`, non-empty `external_bet_id`), and `SANDBOX` (`origin="test_sandbox"`, `account_type="SANDBOX"`, `is_test=true`).
- **`betbuilder/`** — Football Prematch Same-Game Multi (SGM) allowlist, conflict/redundancy validator, independent Poisson pricer (`fb-poisson-v1`), and Ed25519 asymmetric quote signer/verifier (`BET_BUILDER_QUOTE_PRIVATE_KEY_B64`, `BET_BUILDER_QUOTE_PUBLIC_KEY_B64` / `BET_BUILDER_QUOTE_PUBLIC_KEYS`) emitting public-safe tokens with `canonical_market_id` and zero provider IDs.
- **`auth/` & `auth/v1/`** — Sovereign B2B authentication middleware, API key & HMAC signature verification, and gRPC token/entitlement validation (`auth.proto`).
- **`events/`** — Cross-service event schemas (`ClientEntitlementsChangedEvent`, settlement & result certification events).
- **`b2b/`** — B2B client data transfer models, Core-boundary public JSON sanitizer (`SanitizePublicJSON`), and provider-leakage regression checks (`CheckNoProviderLeakage`).
- **`errors/`** — Standardized platform error codes and HTTP/gRPC status mappings.

---

## 3. Running Verification & Tests

```bash
cd contracts
go test -v ./...
go test ./openapi/...   # public OpenAPI paths vs prematch client router
```

### OpenAPI & published docs

- **Canonical spec:** `contracts/openapi/openapi.yaml` (B2B client surface; canonical bet identity on the wire).
- **Generate JSON + Postman:** `cd scripts/openapi && npm ci && npm run generate`
- **Published site:** `docs-service/public/` (generated downloads only — do not hand-edit `openapi.json` there).
- **Ownership:** `docs/CONTRACT_ARTIFACTS.md`

---

## 4. Changelog & Version History

### `v1.4.1` (2026-12-14)
- **`betbuilder/types.go` & `betbuilder/betbuilder_test.go`**:
  - Marked `LegSpec.ProviderMarketID` and `LegSpec.ProviderSelectionID` as `json:"-"` so base64-encoded Ed25519 `quote_token` payloads never leak internal provider IDs.
  - Added `CanonicalMarketID` to `LegSpec`, `NormalizeAndSortLegs`, and `ComputeLegsHash`, plus base64 token-decode leakage regression tests.
- **`VERSION` & `README.md`**:
  - Synchronized contract version metadata and package documentation with `v1.4.1`.

### `v1.4.0` (2026-12-14)
- **`market/canonical_ids.go`, `market/catalogue.go` & `market/canonical_ids_test.go`**:
  - Added explicit permanent integer `canonical_market_id` manifest covering all 176 `(sport_id, canonical_market_code, period)` definitions (`CanonicalMarketCatalogVersion = "2026-12-14.v1"`), bidirectional lookup helpers (`LookupMarketID`, `LookupMarketByID`, `ListCanonicalMarketCatalog`), retired-ID reservation (`retiredCanonicalMarketIDs`), strict manifest-only registration enforcement, and full 176-entry golden immutability snapshot test.
- **`b2b/sanitize.go` & `b2b/sanitize_test.go`**:
  - Added Core-boundary public JSON sanitizer (`SanitizePublicJSON`), `CheckNoProviderLeakage`, and `PublicBrandProvider = "G-Sports"` so upstream provider names and IDs never leave Core.

### `v1.3.0` (2026-12-10)
- **`betaccepted/ownership.go`**:
  - Added shared `bet.accepted` financial ownership contract (`v1`) enforcing fail-closed validation for `PLATFORM_FUNDED`, `EXTERNAL_FUNDED`, and `SANDBOX` wagers.

### `v1.2.0` (2026-10-30)
- **`identity/engine.go` & `identity/cache.go`**:
  - Added [`NormalizeProviderFixtureID`](./identity/engine.go) to centralize prefix stripping (`sr:match:`, `sr:sport_event:` in any order, repeated prefixes, whitespace trimming, and empty/bare-prefix rejection) while preserving both original and stripped candidate IDs.
  - Standardized `canonical.NormalizeProvider(provider)` across `ResolveCanonicalID`, `ResolveOrCreateFixture`, `AttachAlias`, `ResolveJITLiveEvent`, `L1Cache`, and `TieredIdentityCache`.
  - Ensured repository errors propagate immediately and never get masked by cache misses or fallback loops.
  - Documented and enforced strict separation between fixture identity resolution and league/competition identity.
- **`go.sum`**:
  - Added complete module checksums for `golang.org/x/net@v0.58.0`, `golang.org/x/sys@v0.48.0`, and `golang.org/x/text@v0.42.0`.

### `v1.1.0` (2026-10-29)
- **`events/events.go`**:
  - Added durable entitlement projection event contracts (`ClientEntitlementsChangedEvent`) supporting `ALL | SELECTED | NONE` league access policies and versioned outbox projection.
- **`market/`**:
  - Expanded multi-sport settlement rules and reconciliation test suites.

### `v1.0.0` (2026-10-07)
- Initial Grade-A canonical identity engine (`SPD-<SPORT>-<SEQ>`), 16-invariant E2E test suite, multi-sport market registry, and gRPC auth validator.

