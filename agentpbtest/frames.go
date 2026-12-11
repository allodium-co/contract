package agentpbtest

import (
	"encoding/base64"
	"time"

	"github.com/allodium-co/contract/agentpb"
	"github.com/allodium-co/contract/clusterspec"
)

var goldenTime = time.Date(2026, 7, 14, 10, 0, 0, 0, time.UTC)

func DesiredFrame() *agentpb.AgentMessage {
	return &agentpb.AgentMessage{Desired: &clusterspec.ClusterSpec{
		Warehouses: []clusterspec.WarehouseSpec{{
			ID:                    "wh-1",
			TenantID:              "acme",
			Name:                  "analytics",
			Profile:               "medium",
			HeapSizeGb:            8,
			VCPUs:                 4,
			MaxQueryMemoryPerNode: "4GB",
			MaxTotalMemoryPerNode: "6GB",
			HeapHeadroom:          "2GB",
			WorkerMode:            "keda",
			WorkerProfile:         "medium",
			WorkerHeapSizeGb:      8,
			WorkerVCPUs:           4,
			WorkerMinReplicas:     1,
			WorkerMaxReplicas:     5,
			IdleTimeoutMins:       30,
		}},
		SparkClusters: []clusterspec.SparkClusterSpec{{
			ID:                "spark-1",
			TenantID:          "acme",
			Name:              "etl",
			ExecutorInstances: 3,
			ExecutorMemory:    "4g",
			ExecutorCores:     2,
			DriverVCPUs:       2,
			DriverMemoryGB:    4,
			Packages:          []string{"org.apache.iceberg:iceberg-spark-runtime:1.5.0"},
		}},
		ToolSessions: []clusterspec.ToolSessionSpec{
			{
				ID:              "k5cq3ucoi4mxvwcbbq7rsgfz3e",
				OwnerSub:        "f3b1c2d4-5e6f-4a1b-8c9d-0e1f2a3b4c5d",
				Tool:            "marimo",
				Size:            "small",
				DesiredPhase:    clusterspec.PhaseRunning,
				IdleTimeoutMins: 120,
			},
			{
				ID:              "q2w7nb4xk3ldyh6ru5vapzeoti",
				OwnerSub:        "f3b1c2d4-5e6f-4a1b-8c9d-0e1f2a3b4c5d",
				Tool:            "marimo",
				Size:            "medium",
				DesiredPhase:    clusterspec.PhaseStopped,
				IdleTimeoutMins: 60,
			},
		},
		ServiceAccounts: []clusterspec.ServiceAccountSpec{
			{
				ClientID:    "svc-dbt-nightly",
				DisplayName: "dbt nightly run",
				Enabled:     true,
				Secrets: []clusterspec.ServiceAccountSecret{
					{
						Alg:       clusterspec.SecretHashHMACSHA256,
						Salt:      []byte("0123456789abcdef"),
						Hash:      mustBase64("JXYIJzxxeDyhxePT0hMjBNVK4Injma0t6SmDIyKvhFU="),
						ExpiresAt: time.Date(2099, 3, 8, 0, 0, 0, 0, time.UTC),
					},
					{
						Alg:          clusterspec.SecretHashHMACSHA256,
						Salt:         []byte("fedcba9876543210"),
						Hash:         mustBase64("vKLvdQ4p4zZckWuaZmpVJIRd830+g7Sz/EpIOoU8404="),
						NeverExpires: true,
					},
				},
			},
			{
				ClientID:    "svc-bi-dashboards",
				DisplayName: "BI dashboards",
				Secrets: []clusterspec.ServiceAccountSecret{{
					Alg:       clusterspec.SecretHashHMACSHA256,
					Salt:      []byte("fedcba9876543210"),
					Hash:      mustBase64("Hk5HlZUT3b+RPYB4bbHIBmxAwZx7nSAWouq4ZXSwQxU="),
					ExpiresAt: time.Date(2099, 12, 31, 0, 0, 0, 0, time.UTC),
				}},
			},
		},
	}}
}

const TestServiceAccountSecret = "alm_svc_0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefg3dA9UR"

const TestServiceAccountSecret2 = "alm_svc_zyxwvutsrqponmlkjihgfedcbaZYXWVUTSRQPONMLKJ3nnTpB"

func mustBase64(s string) []byte {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

func StatusFrame() *agentpb.AgentMessage {
	return &agentpb.AgentMessage{Status: &agentpb.ClusterStatus{
		CommandID: "cmd-1",
		Phase:     "running",
		Message:   "ok",
		Timestamp: goldenTime,
	}}
}

func ObservedFrame() *agentpb.AgentMessage {
	return &agentpb.AgentMessage{Observed: &clusterspec.ClusterStatus{
		Warehouses: []clusterspec.WarehouseStatus{
			{ID: "wh-1", Name: "analytics", Phase: clusterspec.PhaseRunning, Message: "ready"},
		},
		SparkClusters: []clusterspec.SparkClusterStatus{
			{ID: "spark-1", Name: "etl", Phase: clusterspec.PhaseStarting, Message: "scheduling"},
		},
		ToolSessions: []clusterspec.ToolSessionStatus{
			{ID: "k5cq3ucoi4mxvwcbbq7rsgfz3e", Phase: clusterspec.PhaseRunning, Message: "ready"},
			{ID: "q2w7nb4xk3ldyh6ru5vapzeoti", Phase: clusterspec.PhaseError, Message: `unknown size "huge" for tool "marimo"`},
			{ID: "m3rhyt6pwz2jxk4ocv5ehalqnu", Phase: clusterspec.PhaseStopped, Message: "stopped after 60 minutes idle", Reason: clusterspec.ToolSessionReasonIdle},
		},
		LastReconcileTime: "2026-11-26T10:00:00Z",
		AgentVersion:      "0.4.0",
		GatewayKeys: &clusterspec.JWKS{Keys: []clusterspec.JWK{{
			Kty: "EC",
			Crv: "P-256",
			X:   "ftnkUgCMgDpCbhLtwTQm06XYAvghqW20Biy3y97E2bA",
			Y:   "zRlfgap1bmSGzt41mKIDMxzkVDDAF-abGCFVXZaZljU",
			Kid: "gw-2026-12",
			Use: "sig",
			Alg: "ES256",
		}}},
		ServiceAccounts: []clusterspec.ServiceAccountStatus{{
			ClientID:   "svc-dbt-nightly",
			LastUsedAt: time.Date(2026, 12, 8, 3, 0, 12, 0, time.UTC),
			LastUsedIP: "203.0.113.7",
		}},
	}}
}

func UsageFrame() *agentpb.AgentMessage {
	return &agentpb.AgentMessage{Usage: &agentpb.UsageReport{
		SampleID:     "s-1",
		AgentID:      "agent-acme",
		WorkspaceID:  "ws-1",
		Region:       "eu-se-1",
		ObservedAt:   goldenTime,
		IntervalSecs: 60,
		Workloads: []agentpb.WorkloadUsage{
			{
				WorkloadID:   "wh-1",
				WorkloadKind: "trino",
				Component:    "coordinator",
				Resources: []agentpb.ResourceUsage{
					{ResourceType: "CPU", Quantity: 2, Unit: "vcpu", ReplicaCount: 1},
					{ResourceType: "MEMORY", Quantity: 8, Unit: "gib", ReplicaCount: 1},
				},
			},
			{
				WorkloadID:   "wh-1",
				WorkloadKind: "trino",
				Component:    "worker",
				Resources: []agentpb.ResourceUsage{
					{ResourceType: "GPU", SKU: "a100", Quantity: 1, Unit: "gpu", ReplicaCount: 3},
				},
			},
		},
		UnattributedPods: 1,
	}}
}

func UsageAckFrame() *agentpb.AgentMessage {
	return &agentpb.AgentMessage{UsageAck: &agentpb.UsageAck{SampleID: "s-1"}}
}

func HasDesired(m *agentpb.AgentMessage) bool { return m.Desired != nil }

func HasStatus(m *agentpb.AgentMessage) bool { return m.Status != nil }

func HasObserved(m *agentpb.AgentMessage) bool { return m.Observed != nil }

func HasUsage(m *agentpb.AgentMessage) bool { return m.Usage != nil }

func HasUsageAck(m *agentpb.AgentMessage) bool { return m.UsageAck != nil }

func AcksSample(sampleID string) func(*agentpb.AgentMessage) bool {
	return func(m *agentpb.AgentMessage) bool {
		return m.UsageAck != nil && m.UsageAck.SampleID == sampleID
	}
}
