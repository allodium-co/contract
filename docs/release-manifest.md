# Signed release manifest

The canonical signed release manifest schema, root-signed revocation list, and
TUF target envelope shared by the release signing CLI, the release-trust
verifier, and the in-cluster updater. The Go definitions live in
[`release/`](../release), and the frozen golden fixtures (valid and rejection
cases) in `release/testdata/`.

The package is data and validation only: it carries no cryptographic signing or
TUF client logic. Parsing fails closed with a token pre-scan that rejects
duplicate JSON keys at every nesting level and requires every struct key to
match its canonical field name byte-for-byte (no case folding or Unicode
folding).

`release`'s `TestReleaseManifestDocMatchesTheTypes` keeps this page in step with
every exported struct's JSON fields and every enum's allowed values.

## Ordering, versioning, and security rules

- **Global, unique `sequence`:** `sequence` is a strictly positive integer
  that is global across all channels (`stable`, `beta`, `dev`) and unique — no
  two published releases share a sequence number. Manifests order strictly by
  `sequence` (`release.Compare`, `release.SortBySequence`), not by `version`,
  so anti-rollback holds across backports and re-cuts.
- **No build metadata in versions:** every semantic version field accepts
  `MAJOR.MINOR.PATCH[-prerelease]` with no leading `v` and forbids `+build`
  metadata so distinct version strings never tie under semver ordering.
- **Security releases:** `kind: "security"` is valid only on a non-prerelease
  patch version (`PATCH > 0`, no `-prerelease`) with zero declared migrations
  and zero `job` steps (preventing hidden migrations). Against a previous
  release (`Manifest.CheckSecurityAgainst`), a security release must stay on
  the same `channel`, carry a strictly higher `sequence`, stay on the same
  `MAJOR.MINOR` with a strictly higher `PATCH`, and must not raise any field in
  `requires` (`updater`, `module`, `crd_revision`, `config_schema`,
  `kubernetes`, or `upgrade_from_sequence`).
- **Fail-closed updater check:** `ParseManifestForUpdater(raw, runningUpdater)`
  reads `schema` and `requires.updater` first (after rejecting duplicate keys
  and folded keys) and returns `release.ErrUpdaterTooOld` before strict schema
  or unknown-field validation, so an older updater reports that it needs an
  upgrade rather than mistaking a newer manifest for tampering.
- **Relative artifact names:** every chart and image name is relative (no
  registry host, no tag, no `@digest`), and every digest is
  `sha256:<64 lowercase hex>`.

## `release.Manifest`

| Field | Required | Meaning |
|---|---|---|
| `schema` | yes | Schema version (`release.CurrentSchemaVersion`, currently `1`); unknown values fail closed |
| `version` | yes | Strict semantic version (`MAJOR.MINOR.PATCH[-prerelease]`, no leading `v`, no `+build`) |
| `sequence` | yes | Strictly positive integer, global across all channels and unique, that orders releases and enforces anti-rollback |
| `channel` | yes | Release channel (`release.Channel`) |
| `kind` | yes | Release kind (`release.Kind`) |
| `disruption` | no | Expected operational disruption (`release.Disruption`) |
| `advisories` | no | Advisory identifiers addressed by this release (unique, non-empty, no whitespace) |
| `summary` | no | Human-readable summary of the release |
| `source` | yes | Git source provenance (`release.Source`) |
| `requires` | yes | Minimum environment requirements (`release.Requirements`) |
| `components` | yes | Non-empty list of platform components (`release.Component`) |
| `modules` | no | Optional feature modules keyed by module name (`release.Module`); `base` is built-in and cannot be declared here |
| `steps` | no | Ordered rollout steps replacing Helm hooks (`release.Step`); `job` steps are forbidden when `kind` is `security` |
| `migrations` | no | Declared schema migrations (`release.Migration`); must be empty when `kind` is `security` |
| `rollout` | no | Optional staged rollout delays by ring (`release.Rollout`) |

## `release.Source`

| Field | Required | Meaning |
|---|---|---|
| `repo` | yes | Source repository in `owner/name` form |
| `tag` | yes | Git tag built for this release |
| `commit` | yes | 40- or 64-character lowercase hex Git commit SHA |

## `release.Requirements`

| Field | Required | Meaning |
|---|---|---|
| `updater` | yes | Minimum updater capability version (`>= 1`); older updaters fail closed with `ErrUpdaterTooOld` |
| `module` | no | Minimum Terraform module semantic version (no leading `v`, no `+build`) |
| `crd_revision` | no | Minimum cluster CRD schema revision (`>= 0`) |
| `config_schema` | no | Minimum install-config schema version (`>= 0`) |
| `kubernetes` | no | Minimum Kubernetes version (`MAJOR.MINOR` or `MAJOR.MINOR.PATCH`) |
| `upgrade_from_sequence` | no | Minimum previously installed sequence required for direct upgrade (`0 <= upgrade_from_sequence < sequence`) |

## `release.Module`

| Field | Required | Meaning |
|---|---|---|
| `entitlement` | no | Licence entitlement identifier that enables this module |

## `release.Component`

| Field | Required | Meaning |
|---|---|---|
| `name` | yes | Unique lowercase component identifier |
| `module` | yes | Owning module (`base` or a key declared in `Manifest.modules`) |
| `namespace` | yes | Logical platform namespace role (resolved per install by local config) |
| `chart` | no | OCI Helm chart reference (`release.Chart`) |
| `images` | no | Container images referenced by this component (`release.Image`); every component must declare a chart or at least one image |

## `release.Chart`

| Field | Required | Meaning |
|---|---|---|
| `name` | yes | Relative OCI chart name (no registry host, tag, or digest) |
| `version` | yes | Chart semantic version (no leading `v`, no `+build`) |
| `digest` | yes | OCI chart digest (`sha256:<64 lowercase hex>`) |

## `release.Image`

| Field | Required | Meaning |
|---|---|---|
| `name` | yes | Relative OCI image name (no registry host, tag, or digest); unique within its component |
| `digest` | yes | OCI image digest (`sha256:<64 lowercase hex>`) |
| `origin` | yes | Image provenance class (`release.ImageOrigin`) |
| `upstream` | no | Upstream image reference recorded for third-party images |
| `sbom` | no | Optional SPDX SBOM attestation digest (`sha256:<64 lowercase hex>`) |
| `provenance` | no | Optional SLSA provenance attestation digest (`sha256:<64 lowercase hex>`) |

## `release.Step`

| Field | Required | Meaning |
|---|---|---|
| `name` | yes | Unique step identifier for resumable apply state |
| `kind` | yes | Step action (`release.StepKind`) |
| `component` | yes | Component name declared in `Manifest.components` |
| `job` | conditional | Job name; required when `kind` is `job`, forbidden otherwise |
| `timeout_seconds` | no | Per-step timeout in seconds (`>= 0`; `0` uses the updater default) |

## `release.Migration`

| Field | Required | Meaning |
|---|---|---|
| `id` | yes | Unique migration identifier recorded in the schema ledger |
| `component` | yes | Component name declared in `Manifest.components` |
| `database` | no | Logical database identifier targeted by the migration |
| `job` | yes | Job name that executes the migration |
| `class` | yes | Compatibility and rollback class (`release.MigrationClass`) |
| `requires_from_version` | no | Minimum installed semantic version required before applying a `contract` migration (no leading `v`, no `+build`) |

## `release.Rollout`

| Field | Required | Meaning |
|---|---|---|
| `ring_delay_hours` | no | Non-negative soak delay in hours keyed by `release.Ring` |

## `release.RevocationList`

Root-signed payload listing revoked release manifest digests. Because a
revocation list sits outside TUF snapshot and timestamp freshness, it carries
its own monotonic `version` (checked via `CheckMinVersion` and `CheckUpdate`)
and `expires` timestamp (checked via `CheckFresh`) so a mirror cannot replay an
older or empty list.

Sequence anti-rollback stays intact during revocation recovery: an installation
running a revoked digest may only move to a non-revoked release whose
`sequence` is at least that revocation entry's `min_replacement_sequence`
(`RevocationList.MinSequenceFor`, `Revocation.AllowsReplacement`), preventing
rollback to older unrevoked releases.

| Field | Required | Meaning |
|---|---|---|
| `schema` | yes | Schema version (`release.CurrentSchemaVersion`) |
| `version` | yes | Monotonically increasing revocation list version (`>= 1`); may never decrease |
| `expires` | yes | RFC 3339 expiry timestamp after which the list is stale (`ErrRevocationExpired`) |
| `revoked` | yes | Array of revoked release entries (`release.Revocation`); may be empty (`[]`) |

## `release.Revocation`

| Field | Required | Meaning |
|---|---|---|
| `digest` | yes | SHA-256 digest of the revoked manifest bytes (`sha256:<64 lowercase hex>`); unique in the list |
| `version` | no | Semantic version of the revoked release, for human display (no leading `v`, no `+build`) |
| `sequence` | no | Sequence number of the revoked release, for human display |
| `min_replacement_sequence` | yes | Lowest release `sequence` (`>= 1`) permitted to replace this revoked release, keeping sequence anti-rollback intact |
| `reason` | yes | Non-empty reason explaining why the release was revoked |
| `revoked_at` | yes | RFC 3339 timestamp when the revocation was recorded |

## `release.Target`

TUF target envelope for a release manifest. `WrapTarget` wraps validated raw
manifest JSON bytes into a canonical `Target`, and `Target.Unwrap` verifies the
byte length, SHA-256 (and optional SHA-512) hashes, strict manifest schema, and
consistency with `custom` (including `requires_updater`).

The outer `Target` object (`path`, `length`, `hashes`, `custom`) rejects
unknown fields strictly. `TargetCustom` allows unknown additive fields so
deployed verifiers can continue reading `targets.json` when future releases add
custom metadata, while still rejecting duplicate keys at every nesting level
and rejecting any case-folded or Unicode-folded variant of a known field.
`ParseTargetForUpdater` and `ParseTargetCustomForUpdater` check
`requires_updater` before `schema`, letting an older verifier skip releases
that require a newer updater without downloading the manifest.

Canonical target path: `releases/<channel>/<version>.json` (`release.TargetPath`).
Canonical Sigsum proof path: `releases/<channel>/<version>.json.proof`
(`release.SigsumProofPath`).

| Field | Required | Meaning |
|---|---|---|
| `path` | yes | Canonical TUF target path (`releases/<channel>/<version>.json`) |
| `length` | yes | Exact byte length of the serialized manifest JSON (`>= 1`) |
| `hashes` | yes | Map of hash algorithm (`sha256` required, optional `sha512`) to lowercase hex digest |
| `custom` | yes | Release summary metadata carried in TUF target custom metadata (`release.TargetCustom`) |

## `release.TargetCustom`

| Field | Required | Meaning |
|---|---|---|
| `schema` | yes | Manifest schema version (`release.CurrentSchemaVersion`) |
| `version` | yes | Manifest semantic version (no leading `v`, no `+build`) |
| `sequence` | yes | Manifest sequence (`>= 1`, global across channels and unique) |
| `channel` | yes | Manifest channel (`release.Channel`) |
| `kind` | yes | Manifest kind (`release.Kind`) |
| `requires_updater` | yes | Minimum updater capability version (`>= 1`), matching `Manifest.requires.updater` |
| `sigsum_proof` | no | Clean relative repository path to the Sigsum inclusion proof shipped beside the manifest |

## `release.Channel`

| Value | Meaning |
|---|---|
| `stable` | Production release channel |
| `beta` | Pre-production release channel for early adopters and pilots |
| `dev` | Local and development-root release channel |

## `release.Kind`

| Value | Meaning |
|---|---|
| `feature` | Ordinary release (minor, major, or patch with migrations or feature changes) |
| `security` | Security patch release (patch version only, no migrations, no `job` steps, never raises `requires`) |

## `release.Disruption`

| Value | Meaning |
|---|---|
| `none` | No expected user-visible interruption |
| `sign-in` | Brief authentication or session interruption |
| `queries` | Running compute workloads or warehouses may restart |

## `release.ImageOrigin`

| Value | Meaning |
|---|---|
| `first-party` | Built and attested by Allodium |
| `third-party` | Upstream image mirrored by digest |

## `release.StepKind`

| Value | Meaning |
|---|---|
| `apply` | Server-side apply the component's rendered manifests |
| `job` | Run a versioned Kubernetes Job to completion |
| `wait` | Wait for the component's workloads to report ready |

## `release.MigrationClass`

| Value | Meaning |
|---|---|
| `expand` | Additive change compatible with the previous release; rollback allowed |
| `contract` | Removes schema no longer used by the previous release; raises the rollback floor |
| `irreversible` | Incompatible with the previous release; never automatic and cannot roll back |

## `release.Ring`

| Value | Meaning |
|---|---|
| `early` | Canary and internal installations |
| `standard` | Default customer rollout ring |
| `late` | Delayed customer rollout ring |
