package agentwire_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/allodium-co/contract/agentpb"
)

func TestWireGoldenBackwardCompat(t *testing.T) {
	files, err := filepath.Glob("testdata/agentmessage_*.json")
	if err != nil {
		t.Fatalf("glob testdata: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("no golden wire samples found under testdata/ — the compat gate would be a no-op")
	}

	for _, f := range files {
		f := f
		t.Run(filepath.Base(f), func(t *testing.T) {
			raw, err := os.ReadFile(f)
			if err != nil {
				t.Fatalf("read %s: %v", f, err)
			}

			var old map[string]any
			if err := json.Unmarshal(raw, &old); err != nil {
				t.Fatalf("golden %s is not valid JSON: %v", f, err)
			}

			var msg agentpb.AgentMessage
			if err := json.Unmarshal(raw, &msg); err != nil {
				t.Fatalf("current types cannot decode golden %s (breaking change?): %v", f, err)
			}
			reencoded, err := json.Marshal(&msg)
			if err != nil {
				t.Fatalf("re-encode %s: %v", f, err)
			}
			var got map[string]any
			if err := json.Unmarshal(reencoded, &got); err != nil {
				t.Fatalf("re-encoded %s is not valid JSON: %v", f, err)
			}

			if diff := missingFrom(old, got, ""); diff != "" {
				t.Errorf("breaking wire change: golden %s no longer round-trips through the current contract:\n%s\n\n"+
					"A field was removed, renamed, or retyped. This breaks older peers. See "+
					"docs/version-compatibility.md for the additive-only policy.", f, diff)
			}
		})
	}
}

func missingFrom(want, got any, path string) string {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return fmt.Sprintf("%s: was an object, now %T", path, got)
		}
		for k, wv := range w {
			gv, present := g[k]
			if !present {
				return fmt.Sprintf("%s: key %q dropped from the wire", path, k)
			}
			if diff := missingFrom(wv, gv, path+"."+k); diff != "" {
				return diff
			}
		}
		return ""
	case []any:
		g, ok := got.([]any)
		if !ok {
			return fmt.Sprintf("%s: was an array, now %T", path, got)
		}
		if len(g) != len(w) {
			return fmt.Sprintf("%s: array length changed %d -> %d", path, len(w), len(g))
		}
		for i := range w {
			if diff := missingFrom(w[i], g[i], fmt.Sprintf("%s[%d]", path, i)); diff != "" {
				return diff
			}
		}
		return ""
	default:
		if !reflect.DeepEqual(want, got) {
			return fmt.Sprintf("%s: value changed %v -> %v", path, want, got)
		}
		return ""
	}
}
