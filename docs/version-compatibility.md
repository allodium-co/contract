# Agent ↔ Control-Plane Version Compatibility Policy

`controlplane` and `dataplane` ship on **independent cadences**. A customer
runs the data-plane agent inside their own environment and upgrades it on
their own schedule, while the control plane is a hosted service that upgrades
continuously. The gRPC stream between them therefore carries **version
skew**: a current control plane must keep talking to an older agent, and
(briefly, during a staged rollout) an older control plane must tolerate a
newer agent. This document is that policy.

## TL;DR

- **Wire is JSON, hand-written** — no protobuf/buf. The schema lives in this
  shared Go contract module.
- **The schema is additive-only.** Add fields; never remove, rename, renumber, or
  retype one. A breaking change requires the deprecation process below.
- **Support window: agent N, N-1, N-2.** The control plane supports the current
  agent minor release and the two behind it. The machine-readable floor is
  [`agentwire.MinSupportedAgentVersion`](../agentwire/version.go).
- **CI enforces backward-compat** with a golden round-trip test
  ([`agentwire/golden_test.go`](../agentwire/golden_test.go)),
  wired as [`.github/workflows/contract-compat.yml`](../.github/workflows/contract-compat.yml).
  It fails the build on any breaking wire change.

## What the agent reports

The agent already advertises its release version two ways, so the control plane
never has to guess:

1. **gRPC metadata `agent-version`** at stream connect (set by the data-plane
   agent's connector) — read at handshake and persisted to the
   `agent_connections` row.
2. **`ClusterStatus.AgentVersion`** in the observed-status frames
   ([`clusterspec/status.go`](../clusterspec/status.go)).

The value is the data-plane **release semver** — the agent image tag / chart
`appVersion`, stamped by the data plane's release pipeline from the `v*.*.*`
release tag (`AGENT_VERSION` env in the agent Deployment). Dev builds report a
non-semver tag such as `latest`; the control plane classifies those as
`SupportUnknown` and admits them without a skew claim.

## The support window (N / N-1 / N-2)

The control plane supports the current agent release and the **two minor
releases** behind it:

| Reported agent version                | Classification    | Control-plane behaviour |
|----------------------------------------|-------------------|-------------------------|
| ≥ `MinSupportedAgentVersion`           | `SupportOK`       | Normal — inside the window. |
| Newer than the control plane           | `SupportOK`       | Accepted — additive-only schema makes a newer agent safe for an older control plane; unknown fields are ignored. |
| < `MinSupportedAgentVersion`           | `SupportTooOld`   | Admitted for MVP, but a `WARN` is logged at handshake so an operator sees the skew before it becomes a support case. |
| Unparseable (`latest`, git SHA, empty) | `SupportUnknown`  | Admitted; dev / BYO build — no skew guarantee. |

The window is expressed in code as two constants in the shared contract module
so control plane and agent cannot disagree:

- `MinSupportedAgentVersion` — the enforced floor (currently `0.2.0`).
- `SupportWindowMinors` — the descriptive width of the window (`2` = N-2).

Classification is a pure function, `agentwire.ClassifyAgentVersion(reported)`,
called at the control plane's agentserver handshake (private repo).

### Why `SupportTooOld` warns instead of rejecting (MVP)

Hard-rejecting an old agent would take down a customer's data plane the moment
the control plane rolls a release forward — the exact failure the support window
exists to *prevent*. For MVP the control plane therefore **admits** an
out-of-window agent and flags it (log/telemetry) so the customer can be nudged
to upgrade. Flipping `SupportTooOld` to a hard connection reject is a deliberate
future step, gated on: (a) a customer-facing upgrade-notice path, and (b)
confidence that no supported customer is pinned below the floor. Track it as a
follow-up before GA.

### The floor at `0.2.0`: agents that send without `json`

Agent 0.1.0 sends its JSON frames as `application/grpc`, relying on `agentpb`
replacing grpc-go's `proto` codec. Agent 0.2.0 is the first to send under the
`json` content-subtype ([wire-messages.md](wire-messages.md#the-wire)), and
`agentpb` no longer registers anything under `proto`. So a 0.1.0 agent can no
longer connect: the control plane admits its handshake as `SupportTooOld`, then
the stream fails on the first frame in either direction, because the control
plane encodes and decodes it as protobuf. Upgrading the agent to
0.2.0 or later is the only fix.

### Raising the floor

As a release ages out of the N-2 window, release engineering bumps
`MinSupportedAgentVersion` to the new floor in the same change that documents the
deprecation. The floor only ever moves **forward**. Because it is a compile-time
constant in the shared module, the bump is reviewed like any code change and is
covered by `TestMinSupportedIsParseable`.

## Additive-only schema discipline

The JSON message schema is the two type groups in this module:

- **`agentpb`** — the stream envelope and frames: `AgentMessage`, `ClusterStatus`
  (heartbeat), `UsageReport`, `WorkloadUsage`, `ResourceUsage`, `UsageAck`.
- **`clusterspec`** — desired state and observed status: `ClusterSpec`,
  `WarehouseSpec`, `SparkClusterSpec`, `ToolSessionSpec`, `ServiceAccountSpec`,
  `ServiceAccountSecret`, `ClusterStatus`, `WarehouseStatus`,
  `SparkClusterStatus`, `ToolSessionStatus`, `ServiceAccountStatus`, `JWKS`,
  `JWK`.

What each field means is in [wire-messages.md](wire-messages.md), which a
test keeps in step with these types.

**Allowed (additive, no version negotiation needed):**

- Add a new optional field (`,omitempty`) to any message.
- Add a new message type or a new `AgentMessage` payload variant.
- Add a new enum-like string value where the reader already tolerates unknowns
  (e.g. a new `ResourceType`). `worker_mode` is not one: an agent refuses a
  warehouse whose `worker_mode` it does not know.

**Forbidden (breaking — requires the deprecation process):**

- Removing a field, or changing its JSON tag (a rename on the wire).
- Changing a field's type (`int` → `string`, scalar → object, etc.).
- Changing the meaning/units of an existing field.
- Tightening a reader to reject a value it used to accept.
- Making a previously optional field required.

Every additive change **increments `agentwire.SchemaVersion` by one**. That
integer is published alongside the neutral JSON Schema so a
bring-your-own agent can tell which generation it targets.

### Schema generations

| Schema | Contract release | Adds |
|--------|------------------|------|
| 1 | v0.1.0 | Warehouses, Spark clusters, heartbeat, observed status, usage reports |
| 2 | v0.2.0 | Tool sessions in desired and observed state |
| 3 | v0.4.0 | Tool session idle timeout and idle stop reason |
| 4 | v0.5.0 | Unattributed pod count on usage reports |
| 5 | v0.6.0 | Usage ack |
| 6 | v0.7.0 | Service accounts in desired state; the gateway's public keys and service-account last use in observed state |
| 7 | v0.11.0 | Coordinator and worker vCPU fields on warehouses |

### Service accounts across versions (schema 6)

Machine access needs both planes on contract v0.7.0 or later.

- **New agent, older control plane.** The control plane sends no
  `serviceAccounts`, so the gateway accepts no machine credentials. The agent
  reports `gatewayKeys`, which the older control plane ignores.
- **Older agent, new control plane.** The agent ignores `serviceAccounts` and
  runs no gateway that accepts them, so nothing is accepted. It reports no
  `gatewayKeys`: that is how the control plane knows the workspace cannot
  serve service accounts yet.
- **Fail closed.** A missing `enabled` means disabled, a secret slot must say
  `expiresAt` or `neverExpires`, and an account that fails `Validate` or
  shares its `clientId` with another is treated as absent, which revokes it
  (`clusterspec.IndexServiceAccounts`). The control plane checks what comes
  up with `JWKS.Validate` and `ServiceAccountStatus.Validate` before storing
  it.

The secret format and the hash are in
[wire-messages.md](wire-messages.md#service-account-secrets), the known-answer
vector in `TestServiceAccountSecretVector`, and in Go as
`clusterspec.NewServiceAccountSecret`, `clusterspec.HashServiceAccountSecret`
and `ServiceAccountSpec.Accepts`.

## The CI backward-compatibility gate

There is no `buf breaking`; the equivalent gate is a **golden
round-trip test**. `agentwire/testdata/agentmessage_*.json`
are **frozen** samples of what an *older* peer emits, one per `AgentMessage`
payload variant, with every field of that generation populated. For each golden
the test:

1. decodes it into the **current** Go types,
2. re-encodes, and
3. asserts every key/value in the golden **survived** the round trip (a superset
   check).

That direction is exactly additive-only discipline:

- **Add a field** → the current types emit an extra key the golden lacks; the
  superset check ignores it → **PASS**.
- **Remove / rename / retype a field** → the golden's key/value no longer
  round-trips → **FAIL**, with the offending JSON path named.

### Rules for contributors

- **Never edit an existing golden to make a red test green.** That erases the
  historical baseline the gate depends on. A red gate means you made a breaking
  change — revert to additive, or run the deprecation process.
- **To land an additive change:** leave the existing goldens untouched (they
  pass). Optionally add a *new* golden that freezes the new field as a future
  baseline.

Run it locally with `go test ./...` from the repo root. In CI it is
[`contract-compat.yml`](../.github/workflows/contract-compat.yml), which runs on
every push and PR.

## Deprecation process (the only way to make a breaking change)

Removing or reshaping a wire field is a multi-release migration, never a single
edit:

1. **Add the replacement additively.** Introduce the new field/type/value
   alongside the old one; bump `SchemaVersion`. Both planes now populate and read
   both. Ship it.
2. **Migrate readers.** In a later release, switch the control plane and the
   agent to prefer the new field, falling back to the old one when only an older
   peer populated it.
3. **Wait out the window.** Keep the old field on the wire until every release
   that still emits it has aged past `MinSupportedAgentVersion` (N-2). Raise the
   floor as part of this step.
4. **Remove the old field.** Only now delete it and add a *new* golden reflecting
   the removal. This is the one change that legitimately turns the gate red
   against the *old* golden — so it is done deliberately, retiring that golden in
   the same commit, with this document cited in the PR.

A breaking change that skips steps 1–3 is the failure mode this policy exists to
prevent; the CI gate is what makes skipping it impossible by accident.

## Release versioning policy (git-tag semver)

The contract module's **release semver** (the `vX.Y.Z` git tag that
controlplane and dataplane pin as a Go-module dependency) is cut by
**release-please** driven by **Conventional Commits**. This replaces the old
fully-manual `git tag && git push --tags`.

### What triggers a release

- [`release-please.yml`](../.github/workflows/release-please.yml) runs on every
  push to `main` (`release-type: go`). It maintains a standing **release PR**
  that accumulates a `CHANGELOG.md` from the commits since the last release.
- The version bump is derived from the Conventional Commit types on `main`:
  - `feat:` → **minor** bump.
  - `fix:` → **patch** bump.
  - `feat!:` / `fix!:` / a `BREAKING CHANGE:` footer → **major** bump.
  - `docs:` / `chore:` (and `ci:`, `test:`, `style:`, `build:`, `refactor:`
    with no user-facing effect) → **no bump, no release PR**. A docs-only or
    chore-only merge deliberately does **not** cut a release.
- **Merging the release PR** is what actually creates the `vX.Y.Z` git tag and
  the GitHub release. Nothing is tagged until a human merges that PR.

### The commit-message / PR-title convention

This repo enables all three merge strategies (squash / merge / rebase) with no
fixed default, so we lint the **PR title** rather than every individual commit:
[`pr-title-lint.yml`](../.github/workflows/pr-title-lint.yml) validates that the
PR title follows Conventional Commits
(`type(optional-scope)!: subject`; types `feat` `fix` `docs` `chore` `ci`
`refactor` `test` `build` `perf` `style` `revert`).

**Contributors should squash-merge with a conventional-commit-style PR title**,
because on a squash-merge the PR title becomes the commit message that lands on
`main` — which is exactly what release-please parses. Examples:

```
feat(clusterspec): add worker autoscaling field
fix: correct AgentMessage envelope tag
docs: clarify support-window policy      # no release
```

(release-please's own repository uses this same squash-merge + conventional
PR-title pattern.)

### Bootstrap note

release-please tracks the last released version in
[`.release-please-manifest.json`](../.release-please-manifest.json), bootstrapped
to `0.1.0` to match the existing `v0.1.0` git tag (there is no corresponding
GitHub Release object yet, so the manifest is the source of truth that stops
release-please from starting over at `0.0.0`). Release type and changelog path
live in [`release-please-config.json`](../release-please-config.json).

### SchemaVersion is out of scope for this automation

[`agentwire.SchemaVersion`](../agentwire/version.go) is a **different axis** — the
additive-schema *generation* counter, not the release semver. It stays a
**manually reviewed const bump** (guarded by the golden round-trip gate and
`TestMinSupportedIsParseable`). release-please does **not** read or write it.
Likewise `MinSupportedAgentVersion` remains a manual, reviewed const bump. Only
the git tag is automated here.

## Ownership

This document, the contract module, and the compatibility gate live in the
standalone `contract` repo, with no control-plane or data-plane coupling.
