package agentwire_test

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/allodium-co/contract/agentpb"
	"github.com/allodium-co/contract/clusterspec"
)

// clusterSpecV5 and clusterStatusV5 are the desired and observed state as
// schema 5 (contract v0.6.0) declared them, the last generation without
// service accounts. Their element types have not changed since.
type clusterSpecV5 struct {
	Warehouses    []clusterspec.WarehouseSpec    `json:"warehouses,omitempty"`
	SparkClusters []clusterspec.SparkClusterSpec `json:"sparkClusters,omitempty"`
	ToolSessions  []clusterspec.ToolSessionSpec  `json:"toolSessions,omitempty"`
}

type clusterStatusV5 struct {
	Warehouses        []clusterspec.WarehouseStatus    `json:"warehouses,omitempty"`
	SparkClusters     []clusterspec.SparkClusterStatus `json:"sparkClusters,omitempty"`
	ToolSessions      []clusterspec.ToolSessionStatus  `json:"toolSessions,omitempty"`
	LastReconcileTime string                           `json:"lastReconcileTime,omitempty"`
	AgentVersion      string                           `json:"agentVersion,omitempty"`
}

type messageV5 struct {
	Desired  *clusterSpecV5   `json:"desired,omitempty"`
	Observed *clusterStatusV5 `json:"observed,omitempty"`
}

func decodeGolden(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("decode %s: %v", name, err)
	}
}

// An older agent reads desired state with service accounts as if they were
// not there, and keeps everything else. It runs no gateway that accepts
// machine credentials, so ignoring them accepts nothing.
func TestOlderAgentIgnoresServiceAccounts(t *testing.T) {
	var withAccounts, without messageV5
	decodeGolden(t, "agentmessage_desired_schema6.json", &withAccounts)
	decodeGolden(t, "agentmessage_desired_schema3.json", &without)
	if !reflect.DeepEqual(withAccounts, without) {
		t.Errorf("a schema 5 agent decodes schema 6 desired state differently from schema 3:\n got: %+v\nwant: %+v", withAccounts.Desired, without.Desired)
	}
}

// An older control plane reads observed state with the gateway's keys and
// last-use data as if they were not there, and keeps everything else.
func TestOlderControlPlaneIgnoresGatewayKeysAndLastUse(t *testing.T) {
	var withKeys, without messageV5
	decodeGolden(t, "agentmessage_observed_schema6.json", &withKeys)
	decodeGolden(t, "agentmessage_observed_schema3.json", &without)
	if !reflect.DeepEqual(withKeys, without) {
		t.Errorf("a schema 5 control plane decodes schema 6 observed state differently from schema 3:\n got: %+v\nwant: %+v", withKeys.Observed, without.Observed)
	}
}

// An older control plane sends no service accounts, which a new agent reads
// as none: its gateway accepts no machine credentials.
func TestDesiredFromOlderControlPlaneHasNoServiceAccounts(t *testing.T) {
	var msg agentpb.AgentMessage
	decodeGolden(t, "agentmessage_desired_schema3.json", &msg)
	if n := len(msg.Desired.ServiceAccounts); n != 0 {
		t.Errorf("%d service accounts from a control plane that predates them", n)
	}
}

// An older agent reports no gateway keys, which tells a new control plane
// that the workspace cannot serve service accounts yet.
func TestObservedFromOlderAgentHasNoGatewayKeys(t *testing.T) {
	var msg agentpb.AgentMessage
	decodeGolden(t, "agentmessage_observed_schema3.json", &msg)
	if msg.Observed.GatewayKeys != nil {
		t.Errorf("gateway keys %+v from an agent that predates them", msg.Observed.GatewayKeys)
	}
	if n := len(msg.Observed.ServiceAccounts); n != 0 {
		t.Errorf("%d service account statuses from an agent that predates them", n)
	}
}

// The schema 6 goldens decode into exactly what the frames carry: no field
// is lost between the wire and the Go types.
func TestServiceAccountGoldensDecode(t *testing.T) {
	var desired, observed agentpb.AgentMessage
	decodeGolden(t, "agentmessage_desired_schema6.json", &desired)
	decodeGolden(t, "agentmessage_observed_schema6.json", &observed)
	accounts := desired.Desired.ServiceAccounts
	if len(accounts) != 2 || len(accounts[0].Secrets) != 2 || !accounts[0].Enabled || accounts[1].Enabled {
		t.Errorf("desired service accounts decoded as %+v", accounts)
	}
	for _, a := range accounts {
		if err := a.Validate(); err != nil {
			t.Errorf("%s: %v", a.ClientID, err)
		}
	}
	if err := observed.Observed.GatewayKeys.Validate(); err != nil {
		t.Errorf("gateway keys: %v", err)
	}
	if s := observed.Observed.ServiceAccounts; len(s) != 1 || s[0].LastUsedAt.IsZero() || s[0].LastUsedIP == "" {
		t.Errorf("service account statuses decoded as %+v", s)
	}
}
