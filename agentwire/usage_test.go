package agentwire_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/allodium-co/contract/agentpb"
)

func TestUsageFromOlderAgentHasNoUnattributedPods(t *testing.T) {
	raw, err := os.ReadFile("testdata/agentmessage_usage.json")
	if err != nil {
		t.Fatal(err)
	}
	var msg agentpb.AgentMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		t.Fatal(err)
	}
	if got := msg.Usage.UnattributedPods; got != 0 {
		t.Errorf("UnattributedPods = %d, want 0 for a sample sent before the field existed", got)
	}
}

func TestZeroUnattributedPodsStaysOffTheWire(t *testing.T) {
	b, err := json.Marshal(&agentpb.UsageReport{SampleID: "s-1"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "unattributed_pods") {
		t.Errorf("zero count was encoded: %s", b)
	}
}
