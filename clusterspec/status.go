package clusterspec

import "strings"

// Phase is the observed lifecycle phase of a compute workload.
// It is a closed set — only the four constants below are valid.
type Phase string

const (
	PhaseStarting Phase = "starting"
	PhaseRunning  Phase = "running"
	PhaseStopped  Phase = "stopped"
	PhaseError    Phase = "error"
)

// Valid reports whether p is one of the four known Phase values.
func (p Phase) Valid() bool {
	switch p {
	case PhaseStarting, PhaseRunning, PhaseStopped, PhaseError:
		return true
	}
	return false
}

// ParsePhase normalises a raw string (e.g. from a CRD status field that may be
// capitalised or use an alias such as "Pending") into a typed Phase.
// Unrecognised values map to PhaseStopped.
func ParsePhase(s string) Phase {
	switch strings.ToLower(s) {
	case "running":
		return PhaseRunning
	case "starting", "pending":
		return PhaseStarting
	case "error":
		return PhaseError
	default:
		return PhaseStopped
	}
}

// ClusterStatus is the observed state the agent writes back (to the CRD status,
// read by the control plane). It is metadata only — phases, counts, the
// agent's version, the gateway's public keys and service-account last use —
// never query data.
type ClusterStatus struct {
	Warehouses        []WarehouseStatus    `json:"warehouses,omitempty"`
	SparkClusters     []SparkClusterStatus `json:"sparkClusters,omitempty"`
	ToolSessions      []ToolSessionStatus  `json:"toolSessions,omitempty"`
	LastReconcileTime string               `json:"lastReconcileTime,omitempty"`
	AgentVersion      string               `json:"agentVersion,omitempty"`
	// GatewayKeys are the public keys the gateway signs its Keycloak client
	// assertions with. An agent that reports none cannot serve service
	// accounts yet.
	GatewayKeys *JWKS `json:"gatewayKeys,omitempty"`
	// ServiceAccounts holds the last use of each service account the gateway
	// has accepted a secret for. An account that has not been used since the
	// agent started may be missing.
	ServiceAccounts []ServiceAccountStatus `json:"serviceAccounts,omitempty"`
}

type WarehouseStatus struct {
	ID      string `json:"id"`
	Name    string `json:"name,omitempty"`
	Phase   Phase  `json:"phase,omitempty"`
	Message string `json:"message,omitempty"`
}

type SparkClusterStatus struct {
	ID      string `json:"id"`
	Name    string `json:"name,omitempty"`
	Phase   Phase  `json:"phase,omitempty"`
	Message string `json:"message,omitempty"`
}

// ToolSessionStatus is the observed phase of one tool session. Message
// explains the phase, such as an unknown tool key; it never carries notebook
// content or anything the tool computed.
type ToolSessionStatus struct {
	ID      string `json:"id"`
	Phase   Phase  `json:"phase,omitempty"`
	Message string `json:"message,omitempty"`
	// Reason says why the data plane stopped the session on its own: empty, or
	// ToolSessionReasonIdle when the session was idle for its timeout. It is a
	// fixed code, never notebook content or tool output.
	Reason string `json:"reason,omitempty"`
}
