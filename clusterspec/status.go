package clusterspec

import "strings"

type Phase string

const (
	PhaseStarting Phase = "starting"
	PhaseRunning  Phase = "running"
	PhaseStopped  Phase = "stopped"
	PhaseError    Phase = "error"
)

func (p Phase) Valid() bool {
	switch p {
	case PhaseStarting, PhaseRunning, PhaseStopped, PhaseError:
		return true
	}
	return false
}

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

type ClusterStatus struct {
	Warehouses        []WarehouseStatus      `json:"warehouses,omitempty"`
	SparkClusters     []SparkClusterStatus   `json:"sparkClusters,omitempty"`
	ToolSessions      []ToolSessionStatus    `json:"toolSessions,omitempty"`
	LastReconcileTime string                 `json:"lastReconcileTime,omitempty"`
	AgentVersion      string                 `json:"agentVersion,omitempty"`
	GatewayKeys       *JWKS                  `json:"gatewayKeys,omitempty"`
	ServiceAccounts   []ServiceAccountStatus `json:"serviceAccounts,omitempty"`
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

type ToolSessionStatus struct {
	ID      string `json:"id"`
	Phase   Phase  `json:"phase,omitempty"`
	Message string `json:"message,omitempty"`
	Reason  string `json:"reason,omitempty"`
}
