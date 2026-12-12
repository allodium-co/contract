package release_test

import (
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/allodium-co/contract/release"
)

var (
	docHeading  = regexp.MustCompile("^## (?:`([A-Za-z.]+)`)?")
	docFieldRow = regexp.MustCompile("^\\| `([A-Za-z0-9_:-]+)` \\|([^|]*)\\|")
)

func TestReleaseManifestDocMatchesTheTypes(t *testing.T) {
	raw, err := os.ReadFile("../docs/release-manifest.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := docSections(string(raw))

	for _, item := range []struct {
		name string
		typ  reflect.Type
	}{
		{"release.Manifest", reflect.TypeFor[release.Manifest]()},
		{"release.Source", reflect.TypeFor[release.Source]()},
		{"release.Requirements", reflect.TypeFor[release.Requirements]()},
		{"release.Module", reflect.TypeFor[release.Module]()},
		{"release.Component", reflect.TypeFor[release.Component]()},
		{"release.Chart", reflect.TypeFor[release.Chart]()},
		{"release.Image", reflect.TypeFor[release.Image]()},
		{"release.Step", reflect.TypeFor[release.Step]()},
		{"release.Migration", reflect.TypeFor[release.Migration]()},
		{"release.Rollout", reflect.TypeFor[release.Rollout]()},
		{"release.RevocationList", reflect.TypeFor[release.RevocationList]()},
		{"release.Revocation", reflect.TypeFor[release.Revocation]()},
		{"release.Target", reflect.TypeFor[release.Target]()},
		{"release.TargetCustom", reflect.TypeFor[release.TargetCustom]()},
	} {
		rows, ok := doc[item.name]
		if !ok {
			t.Errorf("type %s has no section in docs/release-manifest.md", item.name)
			continue
		}
		fields := jsonFieldNames(item.typ)
		for _, f := range fields {
			if _, ok := rows[f]; !ok {
				t.Errorf("JSON field %s.%s has no row in docs/release-manifest.md", item.name, f)
			}
		}
		for f := range rows {
			if !slices.Contains(fields, f) {
				t.Errorf("docs/release-manifest.md has a row for %s.%s, which is not a JSON field", item.name, f)
			}
		}
	}

	assertEnumDoc(t, doc, "release.Channel", toStrings(release.AllChannels()))
	assertEnumDoc(t, doc, "release.Kind", toStrings(release.AllKinds()))
	assertEnumDoc(t, doc, "release.Disruption", toStrings(release.AllDisruptions()))
	assertEnumDoc(t, doc, "release.ImageOrigin", toStrings(release.AllImageOrigins()))
	assertEnumDoc(t, doc, "release.StepKind", toStrings(release.AllStepKinds()))
	assertEnumDoc(t, doc, "release.MigrationClass", toStrings(release.AllMigrationClasses()))
	assertEnumDoc(t, doc, "release.Ring", toStrings(release.AllRings()))
}

func assertEnumDoc(t *testing.T, doc map[string]map[string]string, section string, want []string) {
	t.Helper()
	rows, ok := doc[section]
	if !ok {
		t.Errorf("docs/release-manifest.md has no section for %s", section)
		return
	}
	var got []string
	for k := range rows {
		got = append(got, k)
	}
	slices.Sort(got)
	wantSorted := slices.Clone(want)
	slices.Sort(wantSorted)
	if !slices.Equal(got, wantSorted) {
		t.Errorf("docs/release-manifest.md section %s lists %v, want %v", section, got, wantSorted)
	}
}

func toStrings[T ~string](vals []T) []string {
	out := make([]string, len(vals))
	for i, v := range vals {
		out[i] = string(v)
	}
	return out
}

func jsonFieldNames(typ reflect.Type) []string {
	var fields []string
	for i := range typ.NumField() {
		if name, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ","); name != "" && name != "-" {
			fields = append(fields, name)
		}
	}
	return fields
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
