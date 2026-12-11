# Data-plane token claims

The canonical claims, workspace audience format and data-plane role enum shared
by the data-plane token issuer and every data-plane verifier. The Go definitions
live in [`tokenclaims/`](../tokenclaims), and the frozen canonical payloads in
`tokenclaims/testdata/payload_*.json`.

The package is data only: it carries no signing or verification logic, and it
evolves additively so new claims or roles can be introduced without breaking
existing verifiers.

`tokenclaims`'s `TestTokenClaimsDocMatchesTheTypes` keeps this page in step
with `Payload`, `Confirmation`, the `typ` constants and `AllRoles()`.

## Workspace audience

Every data-plane access token is scoped to a single workspace:

- Format: `dataplane-<workspaceID>` (`tokenclaims.Audience(workspaceID)`), with
  prefix `tokenclaims.AudiencePrefix` (`dataplane-`).
- Valid shape: `^dataplane-ws-[A-Za-z0-9-]+$` (`tokenclaims.ValidAudience`),
  extractable with `tokenclaims.ParseAudience`.

## `tokenclaims.Payload`

| Claim | Values | Meaning |
|---|---|---|
| `iss` | | Token issuer URL |
| `sub` | | Stable subject identifier, used for query history ownership, replay quotas and tool session ownership |
| `aud` | | Single workspace audience formatted by `tokenclaims.Audience` |
| `exp` | | Expiry timestamp (Unix seconds) |
| `nbf` | | Optional not-before timestamp (Unix seconds) |
| `iat` | | Optional issued-at timestamp (Unix seconds) |
| `jti` | | Optional unique token identifier |
| `typ` | `DPoP`, `Bearer` | `DPoP` for browser and notebook-kernel DPoP-bound tokens; `Bearer` for unbound service-account tokens |
| `azp` | | Authorized party (client ID the token was minted for) |
| `cnf` | | Confirmation object (`tokenclaims.Confirmation`) carrying the DPoP key thumbprint on bound tokens |
| `preferred_username` | | Human-readable username (`current_user` in Trino and caller name in Spark access logs) |
| `groups` | | Allodium group names mapped to Polaris principal roles and OPA row/column rules |
| `allodium_roles` | | Data-plane roles (`tokenclaims.Role`) granted to the caller |
| `allodium_machine` | | JSON `true` on machine / service-account tokens; omitted on user tokens |

## `tokenclaims.Confirmation`

| Field | Meaning |
|---|---|
| `jkt` | RFC 7638 SHA-256 JWK thumbprint of the DPoP public key bound to the token |

## `tokenclaims.Role`

Every valid role in `allodium_roles`. `tokenclaims.ParseRole` accepts only these
exact strings (case-sensitive) and rejects everything else with
`tokenclaims.ErrUnknownRole`.

| Role | Meaning |
|---|---|
| `workspace:admin` | Full workspace administration, including compute and Spark access |
| `workspace:viewer` | Signed-in workspace access |
| `compute:manager` | Manage, monitor and use compute |
| `compute:monitor` | Read all users' query history without running queries |
| `compute:user` | Run queries on warehouses |
| `spark:user` | Run workloads on Spark Connect clusters |
| `catalog:admin` | Administer catalog grants and principal roles in Polaris |
