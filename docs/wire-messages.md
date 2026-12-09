# Wire messages

What each message on the agent stream means, and the rules both planes keep.
The Go types in `agentpb` are the schema; the allowed values are constants in
`agentpb/values.go`; the golden files in `agentwire/testdata` are what goes over
the wire. Schema evolution is in
[version-compatibility.md](version-compatibility.md).

`agentwire`'s `TestWireMessagesDocMatchesTheTypes` keeps this page honest: it
fails when a JSON field of an `agentpb` message has no row here, when a row
names a field that does not exist, or when a field's listed values differ from
its constants.

## The wire

`agentpb` is hand-written: there is no protoc and no generated code. It
registers a JSON codec under the name `proto`, so grpc-go sends
`encoding/json` instead of the protobuf wire format. Both planes import the same package. JSON tags are stable and the
schema only grows by adding fields.

The agent is the gRPC client and the control plane the server, on one
bidirectional stream, `AgentService/StreamCommands`. Every frame is an
`AgentMessage`. A frame may carry several payloads, and the control plane
handles each one independently.

The control plane attributes everything an agent sends to the workspace its
stream authenticated as, never to an ID inside a frame.

## `AgentMessage`

| Field | Direction | Meaning |
|---|---|---|
| `desired` | control plane → agent | The full desired compute state (`clusterspec.ClusterSpec`), read from the control plane's Postgres. The agent applies it to its `ClusterSpec` custom resource. The control plane never touches the data-plane Kubernetes API itself |
| `usage_ack` | control plane → agent | A `UsageAck` |
| `status` | agent → control plane | A `ClusterStatus` heartbeat |
| `observed` | agent → control plane | The full observed compute status (`clusterspec.ClusterStatus`): the agent forwards the `.status` the in-cluster operator writes on the `ClusterSpec` resource. Sent periodically and on every (re)connect; the last one wins |
| `usage` | agent → control plane | A `UsageReport` |

Any `status`, `observed` or `usage` frame marks the agent alive.

## `UsageAck`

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

## `ClusterStatus`

The agent's keepalive, which tells a quiet but live agent from a dead one. The
control plane logs it.

| Field | Values | Meaning |
|---|---|---|
| `phase` | `heartbeat` | The only value agents send |
| `timestamp` | | The agent's clock when it sent the frame |
| `command_id` | | Unused: agents leave it empty |
| `message` | | Unused: agents leave it empty |

## `UsageReport`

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

## `WorkloadUsage`

One running workload, broken down per component, so a coordinator and its
workers (different sizes and, for KEDA workers, different replica counts) are
separate lines.

| Field | Values | Meaning |
|---|---|---|
| `workload_id` | | The warehouse ID for Trino; the cluster's ID for Spark |
| `workload_kind` | `trino`, `spark` | |
| `component` | `coordinator`, `worker`, `driver`, `executor` | `coordinator` and `worker` for Trino, `driver` and `executor` for Spark |
| `resources` | | One `ResourceUsage` per metered resource |

## `ResourceUsage`

One metered resource for a component, on a reserved-capacity model.

| Field | Values | Meaning |
|---|---|---|
| `resource_type` | `CPU`, `MEMORY`, `GPU` | An open set, so a new resource needs no wire change. `GPU` is reserved: no agent sends it yet |
| `sku` | | The GPU model; empty for CPU and memory |
| `quantity` | | The per-replica Kubernetes resource *request* |
| `unit` | `vcpu`, `gib`, `gpu` | `vcpu` for CPU, `gib` for memory, `gpu` for GPU |
| `replica_count` | | Pods observed Running and Ready: never the desired or declared count, nor KEDA min or max |
