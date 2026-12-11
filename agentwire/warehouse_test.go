package agentwire_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/allodium-co/contract/agentpb"
	"github.com/allodium-co/contract/clusterspec"
)

func TestWarehouseFromOlderControlPlaneHasZeroVCPUs(t *testing.T) {
	raw, err := os.ReadFile("testdata/agentmessage_desired_schema6.json")
	if err != nil {
		t.Fatal(err)
	}
	var msg agentpb.AgentMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		t.Fatal(err)
	}
	wh := msg.Desired.Warehouses[0]
	if wh.VCPUs != 0 || wh.WorkerVCPUs != 0 {
		t.Errorf("got vcpus=%d worker_vcpus=%d, want 0,0 for a spec sent before the fields existed", wh.VCPUs, wh.WorkerVCPUs)
	}
}

func TestZeroWarehouseVCPUsStayOffTheWire(t *testing.T) {
	b, err := json.Marshal(&clusterspec.WarehouseSpec{ID: "wh-1", Name: "analytics", HeapSizeGb: 2})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"vcpus", "worker_vcpus"} {
		if strings.Contains(string(b), key) {
			t.Errorf("zero %s was encoded: %s", key, b)
		}
	}
}
