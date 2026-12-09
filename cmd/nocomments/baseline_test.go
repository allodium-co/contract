package main

import (
	"os"
	"reflect"
	"testing"
)

func TestBaselineKeysIgnoreLineNumbersAndWhitespace(t *testing.T) {
	base := baselineFrom([]violation{{file: "a.go", line: 3, text: "// keep   this"}})
	moved := []violation{{file: "a.go", line: 40, text: "//  keep this"}}
	fresh, stale := base.compare(moved)
	if len(fresh) != 0 || len(stale) != 0 {
		t.Fatalf("a moved comment churned the baseline: fresh=%v stale=%v", fresh, stale)
	}
}

func TestBaselineReportsOnlyTheOccurrencesBeyondTheBaselinedCount(t *testing.T) {
	base := baselineFrom([]violation{{file: "a.sh", line: 1, text: "# ---"}})
	now := []violation{{file: "a.sh", line: 1, text: "# ---"}, {file: "a.sh", line: 9, text: "# ---"}}
	fresh, stale := base.compare(now)
	if !reflect.DeepEqual(fresh, now[1:]) || len(stale) != 0 {
		t.Fatalf("fresh=%v stale=%v", fresh, stale)
	}
}

func TestBaselineEntriesThatNoLongerMatchAreStale(t *testing.T) {
	base := baselineFrom([]violation{
		{file: "a.go", line: 1, text: "// gone"},
		{file: "b.go", line: 1, text: "// twice"},
		{file: "b.go", line: 2, text: "// twice"},
	})
	fresh, stale := base.compare([]violation{{file: "b.go", line: 5, text: "// twice"}})
	want := []staleEntry{
		{file: "a.go", hash: commentHash("// gone"), baselined: 1, seen: 0},
		{file: "b.go", hash: commentHash("// twice"), baselined: 2, seen: 1},
	}
	if len(fresh) != 0 || !reflect.DeepEqual(stale, want) {
		t.Fatalf("fresh=%v stale=%v", fresh, stale)
	}
}

func TestEditedCommentTextIsANewViolation(t *testing.T) {
	base := baselineFrom([]violation{{file: "a.go", line: 1, text: "// old wording"}})
	fresh, stale := base.compare([]violation{{file: "a.go", line: 1, text: "// new wording"}})
	if len(fresh) != 1 || len(stale) != 1 {
		t.Fatalf("fresh=%v stale=%v", fresh, stale)
	}
}

func TestBaselineRoundTrips(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	want := baselineFrom([]violation{{file: "x/y.go", line: 1, text: "// a"}, {file: "x/y.go", line: 2, text: "// a"}})
	if err := want.write(root, "b.json"); err != nil {
		t.Fatal(err)
	}
	got, err := loadBaseline(root, "b.json")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
