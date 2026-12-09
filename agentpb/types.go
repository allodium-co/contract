package agentpb

import (
	"time"

	"github.com/allodium-co/contract/clusterspec"
)

type AgentMessage struct {
	Desired  *clusterspec.ClusterSpec   `json:"desired,omitempty"`
	Status   *ClusterStatus             `json:"status,omitempty"`
	Observed *clusterspec.ClusterStatus `json:"observed,omitempty"`
	Usage    *UsageReport               `json:"usage,omitempty"`
	UsageAck *UsageAck                  `json:"usage_ack,omitempty"`
}

type UsageAck struct {
	SampleID string `json:"sample_id"`
}

type ClusterStatus struct {
	CommandID string    `json:"command_id"`
	Phase     string    `json:"phase"`
	Message   string    `json:"message,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

type UsageReport struct {
	SampleID         string          `json:"sample_id"`
	AgentID          string          `json:"agent_id"`
	WorkspaceID      string          `json:"workspace_id"`
	Region           string          `json:"region"`
	ObservedAt       time.Time       `json:"observed_at"`
	IntervalSecs     int             `json:"interval_secs"`
	Workloads        []WorkloadUsage `json:"workloads,omitempty"`
	UnattributedPods int             `json:"unattributed_pods,omitempty"`
}

type WorkloadUsage struct {
	WorkloadID   string          `json:"workload_id"`
	WorkloadKind string          `json:"workload_kind"`
	Component    string          `json:"component"`
	Resources    []ResourceUsage `json:"resources,omitempty"`
}

type ResourceUsage struct {
	ResourceType string  `json:"resource_type"`
	SKU          string  `json:"sku,omitempty"`
	Quantity     float64 `json:"quantity"`
	Unit         string  `json:"unit"`
	ReplicaCount int     `json:"replica_count"`
}
