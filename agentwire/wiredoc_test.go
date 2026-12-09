package agentwire_test

import (
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/allodium-co/contract/agentpb"
)

var (
	docFieldRow  = regexp.MustCompile("^\\| `([a-z_]+)` \\|([^|]*)\\|")
	backtickWord = regexp.MustCompile("`([^`]+)`")
)

var documentedMessages = []any{
	agentpb.AgentMessage{},
	agentpb.UsageAck{},
	agentpb.ClusterStatus{},
	agentpb.UsageReport{},
	agentpb.WorkloadUsage{},
	agentpb.ResourceUsage{},
}

var fieldValues = map[string][]string{
	"phase":         {agentpb.StatusPhaseHeartbeat},
	"workload_kind": {agentpb.WorkloadKindTrino, agentpb.WorkloadKindSpark},
	"component":     {agentpb.ComponentCoordinator, agentpb.ComponentWorker, agentpb.ComponentDriver, agentpb.ComponentExecutor},
	"resource_type": {agentpb.ResourceTypeCPU, agentpb.ResourceTypeMemory, agentpb.ResourceTypeGPU},
	"unit":          {agentpb.UnitVCPU, agentpb.UnitGiB, agentpb.UnitGPU},
}

func TestWireMessagesDocMatchesTheTypes(t *testing.T) {
	raw, err := os.ReadFile("../docs/wire-messages.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := docRows(string(raw))
	fields := jsonFields(documentedMessages)

	for _, f := range fields {
		if _, ok := rows[f]; !ok {
			t.Errorf("JSON field %q has no row in docs/wire-messages.md", f)
		}
	}
	for f := range rows {
		if !slices.Contains(fields, f) {
			t.Errorf("docs/wire-messages.md has a row for %q, which no agentpb message has", f)
		}
	}
	for f, want := range fieldValues {
		got := backtickWord.FindAllStringSubmatch(rows[f], -1)
		var values []string
		for _, m := range got {
			values = append(values, m[1])
		}
		if !slices.Equal(sorted(values), sorted(want)) {
			t.Errorf("docs/wire-messages.md lists %q values %v, the constants are %v", f, values, want)
		}
	}
}

func docRows(doc string) map[string]string {
	rows := map[string]string{}
	for _, line := range strings.Split(doc, "\n") {
		if m := docFieldRow.FindStringSubmatch(line); m != nil {
			rows[m[1]] += m[2]
		}
	}
	return rows
}

func jsonFields(messages []any) []string {
	var fields []string
	for _, m := range messages {
		typ := reflect.TypeOf(m)
		for i := range typ.NumField() {
			name, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
			if name != "" && !slices.Contains(fields, name) {
				fields = append(fields, name)
			}
		}
	}
	return fields
}

func sorted(s []string) []string {
	s = slices.Clone(s)
	slices.Sort(s)
	return s
}
