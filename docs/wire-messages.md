# Wire messages

What each message on the agent stream means, and the rules both planes keep.
The Go types in `agentpb` and `clusterspec` are the schema; the allowed values
are constants (`agentpb/values.go`, `clusterspec.Phase` and the constants next
to each `clusterspec` type); the golden files in `agentwire/testdata` are what
goes over the wire. Schema evolution is in
[version-compatibility.md](version-compatibility.md).

`agentwire`'s `TestWireMessagesDocMatchesTheTypes` keeps this page honest. It
walks every struct type reachable from `agentpb.AgentMessage`, and fails when
a type has no section here (headed by its Go name), when a JSON field has no
row in its type's section, when a row or section names something that is not
on the wire, or when a field's listed values differ from its constants.

## The wire

`agentpb` and `clusterspec` are hand-written: there is no protoc and no
generated code. Every frame is `encoding/json`, never the protobuf wire format.
Both planes import the same packages. JSON tags are stable and the schema only
grows by adding fields.

`agentpb` registers its JSON codec under `json` (`agentpb.ContentSubtype`), and
the stream announces `application/grpc+json`. An agent asks for it with
`grpc.WithDefaultCallOptions(grpc.CallContentSubtype(agentpb.ContentSubtype))`.
Importing `agentpb` leaves grpc-go's `proto` codec alone, so a frame sent
without the `json` content-subtype is decoded as protobuf and the stream fails.

Field names are the JSON tags, and their case is not uniform: `agentpb` and
`clusterspec.WarehouseSpec` use snake_case, the rest of `clusterspec`
camelCase, and `clusterspec.SparkClusterSpec` mixes both. A timestamp typed
`time.Time` in Go is an RFC 3339 string, with fractional seconds when it has
them. A `[]byte` is standard base64 with padding.

The agent is the gRPC client and the control plane the server, on one
bidirectional stream, `AgentService/StreamCommands`. Every frame is an
`AgentMessage`. A frame may carry several payloads, and the control plane
handles each one independently.

The control plane attributes everything an agent sends to the workspace its
stream authenticated as, never to an ID inside a frame.

## `agentpb.AgentMessage`

| Field | Direction | Meaning |
|---|---|---|
| `desired` | control plane → agent | The full desired state, a `clusterspec.ClusterSpec`, read from the control plane's Postgres. The agent applies it to its `ClusterSpec` custom resource. The control plane never touches the data-plane Kubernetes API itself |
| `usage_ack` | control plane → agent | An `agentpb.UsageAck` |
| `status` | agent → control plane | An `agentpb.ClusterStatus` heartbeat |
| `observed` | agent → control plane | The full observed state, a `clusterspec.ClusterStatus`: the agent forwards the `.status` the in-cluster operator writes on the `ClusterSpec` resource. Sent periodically and on every (re)connect; the last one wins |
| `usage` | agent → control plane | An `agentpb.UsageReport` |

Any `status`, `observed` or `usage` frame marks the agent alive.

## `agentpb.UsageAck`

Tells the agent that the control plane has committed a usage sample, so the
agent may delete it from its buffer.

- Only a commit is acknowledged. A sample the control plane failed to store
  gets no ack, and the agent sends it again after a timeout or on reconnect.
  The stream stays open.
- Storing a sample is idempotent on `sample_id`, so a resend after a lost ack
  is harmless.
- The ack may arrive before the agent's send of that sample has returned, so
  an agent records a sample as in flight before sending it.
- A control plane older than `UsageAck` never acks, and an agent older than
  it ignores the frame.

| Field | Meaning |
|---|---|
| `sample_id` | The `sample_id` of the committed `UsageReport` |

## `agentpb.ClusterStatus`

The agent's keepalive, which tells a quiet but live agent from a dead one. The
control plane logs it.

| Field | Values | Meaning |
|---|---|---|
| `phase` | `heartbeat` | The only value agents send |
| `timestamp` | | The agent's clock when it sent the frame |
| `command_id` | | Unused: agents leave it empty |
| `message` | | Unused: agents leave it empty |

## `agentpb.UsageReport`

A periodic resource-usage sample, about one a minute. It is metadata only:
counts, quantities and timestamps, never query data. Frames are size-limited,
so a workload with many resource lines is split across reports.

| Field | Meaning |
|---|---|
| `sample_id` | Stable for a given sample, so ingestion is idempotent across a buffered replay after a connection gap |
| `agent_id` | The reporting agent, as configured. Informational: the stream's identity decides attribution |
| `workspace_id` | The agent's workspace, as configured. Informational, as above |
| `region` | Geography plus vendor code, for example `eu-se-1` |
| `observed_at` | The agent's clock at sample time |
| `interval_secs` | The window this sample attributes: snapshot × interval |
| `workloads` | One `WorkloadUsage` per running workload component |
| `unattributed_pods` | Running compute pods the agent could not attribute to any workload, for example a Spark executor with no owner or a foreign owner. They are never billed, so the count should be zero; the control plane alerts when it is not. A count only: never pod names, labels or owners. An agent that predates the field reads as zero |

## `agentpb.WorkloadUsage`

One running workload, broken down per component, so a coordinator and its
workers (different sizes and, for KEDA workers, different replica counts) are
separate lines.

| Field | Values | Meaning |
|---|---|---|
| `workload_id` | | The warehouse ID for Trino; the cluster's ID for Spark |
| `workload_kind` | `trino`, `spark` | |
| `component` | `coordinator`, `worker`, `driver`, `executor` | `coordinator` and `worker` for Trino, `driver` and `executor` for Spark |
| `resources` | | One `ResourceUsage` per metered resource |

## `agentpb.ResourceUsage`

One metered resource for a component, on a reserved-capacity model.

| Field | Values | Meaning |
|---|---|---|
| `resource_type` | `CPU`, `MEMORY`, `GPU` | An open set, so a new resource needs no wire change. `GPU` is reserved: no agent sends it yet |
| `sku` | | The GPU model; empty for CPU and memory |
| `quantity` | | Per-replica capacity of the primary workload container: CPU limit in vCPUs (falling back to request when no limit is set), or memory request in GiB |
| `unit` | `vcpu`, `gib`, `gpu` | `vcpu` for CPU, `gib` for memory, `gpu` for GPU |
| `replica_count` | | Pods observed Running and Ready: never the desired or declared count, nor KEDA min or max |

## `clusterspec.ClusterSpec`

The desired state of one workspace, which the control plane builds from its
Postgres on every send. It holds compute shape, the identity-provider subject
that owns each tool session, and the service accounts the gateway accepts as
client IDs, display names and secret hashes. Never table, schema or query
fields, results, secrets or other credentials.

The agent validates each entry before it builds Kubernetes objects from it:
`Validate` on `WarehouseSpec`, `SparkClusterSpec` and `ToolSessionSpec`, and
`IndexServiceAccounts` on the service accounts. A refused warehouse, Spark
cluster or tool session is reported back with phase `error` and the reason as
its message.

| Field | Meaning |
|---|---|
| `warehouses` | The Trino warehouses that should run. The control plane lists only those whose desired status is running; the agent stops every warehouse it runs that is not listed |
| `sparkClusters` | The Spark Connect clusters that should run, on the same rule |
| `toolSessions` | The workspace's open tool sessions. The agent stops every session it runs that is not listed |
| `serviceAccounts` | Every service account of the workspace, enabled or not, with its secret slots that have not expired. Removing an account revokes it. None: the gateway accepts no machine credentials |

## `clusterspec.WarehouseSpec`

One Trino warehouse. The control plane resolves the size the user picked to
the concrete numbers below before it sends them.

| Field | Values | Meaning |
|---|---|---|
| `id` | | Required. The warehouse's ID, which names its Kubernetes objects and its usage lines |
| `tenant_id` | | Optional, and the control plane leaves it empty. When both it and the agent's own tenant ID are set and they differ, the agent refuses the warehouse |
| `name` | | Required. The name users gave the warehouse |
| `profile` | | The size the user picked, or `custom`. A label only: the agent does not read it |
| `heap_size_gb` | | The coordinator's JVM heap in GiB. Required, at least 1 |
| `vcpus` | | The coordinator's vCPUs. Optional, non-negative; 0 means a legacy spec whose CPU limit the agent derives from `heap_size_gb` |
| `max_query_memory_per_node` | | Trino's `query.max-memory-per-node` on every node: a Trino data size, a number with an optional fraction and one of the units B, kB, MB, GB, TB or PB, such as 768MB. Empty means 768MB |
| `max_total_memory_per_node` | | A Trino data size, as above. The agent does not read it |
| `heap_headroom` | | Trino's `memory.heap-headroom-per-node` on every node, a Trino data size. Empty means 512MB |
| `worker_mode` | `none`, `static`, `keda` | `none`, or empty, runs the coordinator alone, which also runs the queries. `static` adds a worker Deployment of `worker_max_replicas` pods (1 when that is 0). `keda` adds workers that KEDA scales from `worker_min_replicas` to `worker_max_replicas` (3 when that is 0) on active queries. Any other value is refused |
| `worker_profile` | | The size the user picked for the workers. A label only: the agent does not read it |
| `worker_heap_size_gb` | | Each worker's JVM heap in GiB. At least 1 when `worker_mode` is `static` or `keda` |
| `worker_vcpus` | | Each worker's vCPUs. Optional, non-negative; 0 means a legacy spec whose CPU limit the agent derives from `worker_heap_size_gb` |
| `worker_min_replicas` | | The fewest workers under `keda`. Not negative, and not above `worker_max_replicas` when that is set |
| `worker_max_replicas` | | The worker count under `static`, the most workers under `keda`. Not negative |
| `idle_timeout_mins` | | The idle timeout the user set, in minutes. Not negative. Neither plane acts on it |

## `clusterspec.SparkClusterSpec`

One Spark Connect cluster: a driver and its executors.

| Field | Meaning |
|---|---|
| `id` | Required. The cluster's ID, which names its Kubernetes objects and its usage lines |
| `tenant_id` | Optional, and the control plane leaves it empty. When both it and the agent's own tenant ID are set and they differ, the agent refuses the cluster |
| `name` | The name users gave the cluster |
| `executorInstances` | How many executors the cluster asks for. 0 means 1 |
| `executorMemory` | Each executor's memory, a JVM byte string as Spark parses it: a whole number, bare or with a unit letter of either case and an optional b, such as 4g. Empty means 1g |
| `executorCores` | Each executor's CPU cores. 0 means 1 |
| `driverVCPUs` | The driver's vCPUs. 0 means 1 |
| `driverMemoryGB` | The driver's memory in GiB. 0 means 2 |
| `packages` | Maven coordinates, `groupId:artifactId:version`, that Spark resolves into the session. Each part starts with a letter or digit and holds only letters, digits, `.`, `_` and `-`. A JAR URL is refused |

## `clusterspec.ToolSessionSpec`

One user's tool session, such as a marimo notebook server. It never carries a
token, key or other credential, a notebook path, a repository URL, an image
reference or any notebook content: the data plane resolves `tool` and `size`
against its own catalog, which pins each tool's image, so the control plane
cannot choose what runs.

| Field | Values | Meaning |
|---|---|---|
| `id` | | The session's ID: a lowercase RFC 1123 label of 26 to 61 characters, so `t-<id>` is still one DNS label. The gateway serves the session at `t-<id>.<domain>`. `NewToolSessionID` makes one from 128 random bits |
| `ownerSub` | | The owner's subject (`sub`) at the workspace's identity provider: 1 to 255 printable ASCII characters, no spaces. The gateway lets only this user reach the session |
| `tool` | | A key into the data plane's tool catalog, such as `marimo`: a lowercase RFC 1123 label. A key the catalog lacks is refused when the session starts |
| `size` | | A key into the sizes the catalog defines for `tool`, in the same form |
| `desiredPhase` | `running`, `stopped` | Any other value is refused. A stopped session keeps the user's storage and releases its compute. The control plane sends only `running`, and ends a session by leaving it out |
| `idleTimeoutMins` | | Minutes without activity before the data plane stops the session. The data plane clamps it to 15–480 and reads 0 or a missing field as 60, so a session never runs forever (`ToolSessionSpec.IdleTimeout`). The control plane always sends a value in 15–480 |

## `clusterspec.ServiceAccountSpec`

One machine identity that authenticates at the data plane's gateway with
`Authorization: Basic base64(<clientId>:<secret>)` (RFC 7617). It carries no
secret, only the hashes the gateway checks a secret against, and no network
restriction.

An account that fails `Validate`, or whose `clientId` appears more than once,
is treated as absent, so it is revoked (`IndexServiceAccounts`). The gateway
accepts a secret when the account is valid and enabled, the secret is
well-formed, and it matches a slot that has not expired
(`ServiceAccountSpec.Accepts`). A missing field never widens access.

| Field | Meaning |
|---|---|
| `clientId` | `svc-` followed by a lowercase RFC 1123 label, 63 characters at most in all. It is also the account's Keycloak client ID and the user-id of its Basic credentials |
| `displayName` | The name people gave the account, for logs and audit: valid UTF-8, 1 to 128 characters, none of them a control, format, line separator or paragraph separator character |
| `enabled` | Must be true for the gateway to accept the account's secrets. Missing means disabled |
| `secrets` | At most 2 slots: the current secret and the one it is rotating to, so a rotation needs no downtime. A secret that matches any slot that has not expired is accepted |

## `clusterspec.ServiceAccountSecret`

One secret slot: how to check a secret, never the secret.

| Field | Values | Meaning |
|---|---|---|
| `alg` | `hmac-sha256` | The hash. Required: a slot without one makes the account invalid. A slot whose alg the gateway does not know passes validation but never matches, so a newer control plane can add a hash while an older agent keeps serving the account's other slot |
| `salt` | | The HMAC key: 16 random bytes for `hmac-sha256` |
| `hash` | | HMAC-SHA256 of the whole secret under `salt`: 32 bytes for `hmac-sha256` |
| `expiresAt` | | From this instant the slot no longer matches. Exactly one of `expiresAt` and `neverExpires` is set, so a slot with neither is malformed rather than "never" |
| `neverExpires` | | True for a slot with no expiry |

## Service-account secrets

A secret is `alm_svc_`, then 43 base62 characters carrying 256 bits of
entropy, then a 6-character base62 checksum: 57 characters in all. Base62
digits are 0-9, then A-Z, then a-z. The checksum is the CRC-32 (IEEE) of
everything before it, written as a big-endian base62 number padded with `0`
to 6 characters. It lets a secret scanner recognise a real secret and lets the
gateway refuse a mistyped one before hashing; it is not a security property.

The hash `hmac-sha256` is HMAC-SHA256 keyed with the slot's salt, over the
whole secret string, prefix and checksum included. The secret has 256 bits of
entropy, so a fast hash is enough.

`clusterspec.NewServiceAccountSecret` makes a secret,
`clusterspec.ValidServiceAccountSecret` checks its form,
`clusterspec.HashServiceAccountSecret` makes a slot for it with a fresh salt,
and `ServiceAccountSecret.Matches` checks one. `TestServiceAccountSecretVector`
in `clusterspec/serviceaccount_test.go` holds a known-answer vector, a secret,
salt and hash, for implementations outside Go.

## `clusterspec.ClusterStatus`

The observed state of one workspace, which the agent writes to its
`ClusterSpec` resource's status on every reconcile and forwards as `observed`.
Metadata only: phases, messages, the agent's version, the gateway's public
keys and service-account last use, never query data.

| Field | Meaning |
|---|---|
| `warehouses` | One `WarehouseStatus` per listed warehouse |
| `sparkClusters` | One `SparkClusterStatus` per listed Spark cluster |
| `toolSessions` | One `ToolSessionStatus` per listed tool session |
| `lastReconcileTime` | When the reconcile pass that produced this status began: RFC 3339, UTC, whole seconds. A plain string in Go |
| `agentVersion` | The agent's version, from its configuration |
| `gatewayKeys` | The public keys the gateway signs its Keycloak client assertions with. Missing: the agent cannot serve service accounts. The control plane drops a set that fails `JWKS.Validate` |
| `serviceAccounts` | The last use of each service account the gateway has accepted a secret for. An account not used since the agent started, or no longer in desired state, is missing. The control plane drops an entry that fails `ServiceAccountStatus.Validate` |

## `clusterspec.WarehouseStatus`

| Field | Values | Meaning |
|---|---|---|
| `id` | | The warehouse's `id` |
| `name` | | The warehouse's `name` |
| `phase` | `starting`, `running`, `stopped`, `error` | A `clusterspec.Phase`: the agent sends only these four |
| `message` | | Why the warehouse is in this phase, such as a refused spec. Never query data |

## `clusterspec.SparkClusterStatus`

| Field | Values | Meaning |
|---|---|---|
| `id` | | The cluster's `id` |
| `name` | | The cluster's `name` |
| `phase` | `starting`, `running`, `stopped`, `error` | As for a warehouse |
| `message` | | Why the cluster is in this phase. Never query data |

## `clusterspec.ToolSessionStatus`

| Field | Values | Meaning |
|---|---|---|
| `id` | | The session's `id` |
| `phase` | `starting`, `running`, `stopped`, `error` | As for a warehouse |
| `message` | | Why the session is in this phase, such as an unknown tool key. Never notebook content or tool output |
| `reason` | `idle` | Why the data plane stopped the session on its own: empty, or `idle` when it was idle for its timeout. An idle session stays stopped, whatever its desired phase, until it leaves desired state. With phase `error` the stop failed |

## `clusterspec.ServiceAccountStatus`

The control plane keeps the latest `lastUsedAt` it has seen for each account,
since an agent that restarts may report an older one or none.

| Field | Meaning |
|---|---|
| `clientId` | The account's `clientId`, in the same form |
| `lastUsedAt` | When the gateway last accepted the account's secret |
| `lastUsedIp` | That request's client IP, as the gateway's trusted proxy reported it: a bare IPv4 or IPv6 address, with no port or zone. Empty when unknown |

## `clusterspec.JWKS`

The gateway's public signing keys, a JSON Web Key Set (RFC 7517). The gateway
signs its `private_key_jwt` client assertions to Keycloak with one of them, so
Keycloak stores no secret for a service account's client: the control plane
registers the set on every service account client in the workspace's realm.
During a rotation the set holds both keys, and Keycloak picks one by `kid`.

| Field | Meaning |
|---|---|
| `keys` | 1 or 2 keys, each `kid` once (`JWKS.Validate`) |

## `clusterspec.JWK`

One public EC P-256 key for ES256. It has no member for a private key, so one
sent by mistake is dropped when the frame is decoded.

| Field | Values | Meaning |
|---|---|---|
| `kty` | `EC` | Required |
| `crv` | `P-256` | Required |
| `x` | | The point's x coordinate: 32 bytes, base64url without padding |
| `y` | | The y coordinate, in the same form. `x` and `y` must be a point on P-256 |
| `kid` | | The key's ID: 1 to 128 printable ASCII characters, no spaces |
| `use` | `sig` | Empty or `sig` |
| `alg` | `ES256` | Empty or `ES256` |
