# Wire messages

What each message on the agent stream means, and the rules both planes keep.
The types are in `agentpb`. Schema evolution is in
[version-compatibility.md](version-compatibility.md).

## The wire

`agentpb` is hand-written: there is no protoc and no generated code. It
registers a JSON codec under the name `proto`, so grpc-go sends
`encoding/json` instead of the protobuf wire format. Both planes import the
same package. JSON tags are stable and the schema only grows by adding fields.

The agent is the gRPC client and the control plane the server, on one
bidirectional stream, `AgentService/StreamCommands`. Every frame is an
`AgentMessage` envelope with one field set.

## Control plane → agent

**`Desired`** (`clusterspec.ClusterSpec`) is the full desired compute state,
read from the control plane's Postgres. The agent applies it to its
`ClusterSpec` custom resource. The control plane never touches the data-plane
Kubernetes API itself.

**`UsageAck`** tells the agent that the control plane has committed the usage
sample with `sample_id`, so the agent may delete it from its buffer.

- Only a commit is acknowledged. A sample the control plane failed to store
  gets no ack, and the agent sends it again after a timeout or on reconnect.
- Storing a sample is idempotent on `sample_id`, so a resend after a lost ack
  is harmless.
- The ack may arrive before the agent's send of that sample has returned, so
  an agent records a sample as in flight before sending it.
- A control plane older than `UsageAck` never acks, and an agent older than
  it ignores the frame.

## Agent → control plane

**`Status`** (`ClusterStatus`) is the liveness heartbeat. `phase` is one of
`stopped`, `starting`, `running`, `error`.

**`Observed`** is the full observed compute status: the agent reads the
`ClusterSpec` resource's `.status`, which the in-cluster operator writes, and
forwards it. The control plane learns real workload phases without reading the
data-plane Kubernetes API. It is sent periodically and on every (re)connect;
the last one wins.

**`Usage`** (`UsageReport`) is a periodic resource-usage sample. It is
metadata only: counts, quantities and timestamps, never query data. Frames are
size-limited, so a workload with many resource lines is split across reports.

| Field | Meaning |
|---|---|
| `sample_id` | Stable for a given sample, so ingestion is idempotent across a buffered replay after a connection gap |
| `region` | Geography plus vendor code, for example `eu-se-1` |
| `observed_at` | The agent's local clock at sample time |
| `interval_secs` | The window this sample attributes: snapshot × interval |
| `unattributed_pods` | Running compute pods the agent could not attribute to any workload, for example a Spark executor with no owner or a foreign owner. They are never billed, so the count should be zero; the control plane alerts when it is not. A count only: never pod names, labels or owners. An agent that predates the field reads as zero |

Each `WorkloadUsage` is one running workload, broken down per component, so a
coordinator and its workers (different sizes and, for KEDA workers, different
replica counts) are reported as separate lines.

| Field | Values |
|---|---|
| `workload_id` | The warehouse ID, or `spark-connect` |
| `workload_kind` | `trino`, `spark` |
| `component` | `coordinator`, `worker`, `driver` |

Each `ResourceUsage` is one metered resource for a component, on a
reserved-capacity model.

| Field | Meaning |
|---|---|
| `resource_type` | `CPU`, `MEMORY`, `GPU`. An open set, so a new resource such as VRAM needs no wire change |
| `sku` | The GPU model; empty for CPU and memory |
| `quantity` | The per-replica Kubernetes resource *request* |
| `unit` | `vcpu`, `gib`, `gpu` |
| `replica_count` | Pods observed Running and Ready: never the desired or declared count, nor KEDA min or max |
