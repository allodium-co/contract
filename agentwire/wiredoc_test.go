package agentwire_test

import (
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/allodium-co/contract/agentpb"
	"github.com/allodium-co/contract/clusterspec"
)

const modulePath = "github.com/allodium-co/contract/"

var (
	docHeading   = regexp.MustCompile("^## (?:`([A-Za-z.]+)`)?")
	docFieldRow  = regexp.MustCompile("^\\| `([A-Za-z0-9_]+)` \\|([^|]*)\\|")
	backtickWord = regexp.MustCompile("`([^`]+)`")
)

var allPhases = phases(clusterspec.PhaseStarting, clusterspec.PhaseRunning, clusterspec.PhaseStopped, clusterspec.PhaseError)

var fieldValues = map[string][]string{
	"agentpb.ClusterStatus.phase":              {agentpb.StatusPhaseHeartbeat},
	"agentpb.WorkloadUsage.workload_kind":      {agentpb.WorkloadKindTrino, agentpb.WorkloadKindSpark},
	"agentpb.WorkloadUsage.component":          {agentpb.ComponentCoordinator, agentpb.ComponentWorker, agentpb.ComponentDriver, agentpb.ComponentExecutor},
	"agentpb.ResourceUsage.resource_type":      {agentpb.ResourceTypeCPU, agentpb.ResourceTypeMemory, agentpb.ResourceTypeGPU},
	"agentpb.ResourceUsage.unit":               {agentpb.UnitVCPU, agentpb.UnitGiB, agentpb.UnitGPU},
	"clusterspec.WarehouseSpec.worker_mode":    {clusterspec.WorkerModeNone, clusterspec.WorkerModeStatic, clusterspec.WorkerModeKEDA},
	"clusterspec.ToolSessionSpec.desiredPhase": phases(clusterspec.PhaseRunning, clusterspec.PhaseStopped),
	"clusterspec.WarehouseStatus.phase":        allPhases,
	"clusterspec.SparkClusterStatus.phase":     allPhases,
	"clusterspec.ToolSessionStatus.phase":      allPhases,
	"clusterspec.ToolSessionStatus.reason":     {clusterspec.ToolSessionReasonIdle},
	"clusterspec.ServiceAccountSecret.alg":     {clusterspec.SecretHashHMACSHA256},
	"clusterspec.JWK.kty":                      {clusterspec.JWKKeyTypeEC},
	"clusterspec.JWK.crv":                      {clusterspec.JWKCurveP256},
	"clusterspec.JWK.use":                      {clusterspec.JWKUseSig},
	"clusterspec.JWK.alg":                      {clusterspec.JWKAlgES256},
}

func TestWireMessagesDocMatchesTheTypes(t *testing.T) {
	raw, err := os.ReadFile("../docs/wire-messages.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := docSections(string(raw))
	types := map[string]reflect.Type{}
	collectWireTypes(reflect.TypeFor[agentpb.AgentMessage](), types)

	for name, typ := range types {
		rows, ok := doc[name]
		if !ok {
			t.Errorf("wire type %s has no section in docs/wire-messages.md", name)
			continue
		}
		fields := jsonFields(typ)
		for _, f := range fields {
			if _, ok := rows[f]; !ok {
				t.Errorf("JSON field %s.%s has no row in docs/wire-messages.md", name, f)
			}
		}
		for f := range rows {
			if !slices.Contains(fields, f) {
				t.Errorf("docs/wire-messages.md has a row for %s.%s, which is not a JSON field", name, f)
			}
		}
	}
	for name := range doc {
		if _, ok := types[name]; !ok {
			t.Errorf("docs/wire-messages.md has a section for %s, which is not a wire type", name)
		}
	}
	for key, want := range fieldValues {
		i := strings.LastIndex(key, ".")
		var values []string
		for _, m := range backtickWord.FindAllStringSubmatch(doc[key[:i]][key[i+1:]], -1) {
			values = append(values, m[1])
		}
		if !slices.Equal(sorted(values), sorted(want)) {
			t.Errorf("docs/wire-messages.md lists %s values %v, the constants are %v", key, values, want)
		}
	}
}

func docSections(doc string) map[string]map[string]string {
	sections := map[string]map[string]string{}
	current := ""
	for _, line := range strings.Split(doc, "\n") {
		if m := docHeading.FindStringSubmatch(line); m != nil {
			current = m[1]
			if current != "" && sections[current] == nil {
				sections[current] = map[string]string{}
			}
			continue
		}
		if m := docFieldRow.FindStringSubmatch(line); m != nil && current != "" {
			sections[current][m[1]] += m[2]
		}
	}
	return sections
}

func collectWireTypes(typ reflect.Type, seen map[string]reflect.Type) {
	for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct || !strings.HasPrefix(typ.PkgPath(), modulePath) || seen[typ.String()] != nil {
		return
	}
	seen[typ.String()] = typ
	for i := range typ.NumField() {
		collectWireTypes(typ.Field(i).Type, seen)
	}
}

func jsonFields(typ reflect.Type) []string {
	var fields []string
	for i := range typ.NumField() {
		if name, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ","); name != "" && name != "-" {
			fields = append(fields, name)
		}
	}
	return fields
}

func phases(ps ...clusterspec.Phase) []string {
	var out []string
	for _, p := range ps {
		out = append(out, string(p))
	}
	return out
}

func sorted(s []string) []string {
	s = slices.Clone(s)
	slices.Sort(s)
	return s
}
