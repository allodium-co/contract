package tokenclaims_test

import (
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/allodium-co/contract/tokenclaims"
)

var (
	docHeading   = regexp.MustCompile("^## (?:`([A-Za-z.]+)`)?")
	docFieldRow  = regexp.MustCompile("^\\| `([A-Za-z0-9_:]+)` \\|([^|]*)\\|")
	backtickWord = regexp.MustCompile("`([^`]+)`")
)

func TestTokenClaimsDocMatchesTheTypes(t *testing.T) {
	raw, err := os.ReadFile("../docs/token-claims.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := docSections(string(raw))

	for _, item := range []struct {
		name string
		typ  reflect.Type
	}{
		{"tokenclaims.Payload", reflect.TypeFor[tokenclaims.Payload]()},
		{"tokenclaims.Confirmation", reflect.TypeFor[tokenclaims.Confirmation]()},
	} {
		rows, ok := doc[item.name]
		if !ok {
			t.Errorf("type %s has no section in docs/token-claims.md", item.name)
			continue
		}
		fields := jsonFieldNames(item.typ)
		for _, f := range fields {
			if _, ok := rows[f]; !ok {
				t.Errorf("JSON claim %s.%s has no row in docs/token-claims.md", item.name, f)
			}
		}
		for f := range rows {
			if !slices.Contains(fields, f) {
				t.Errorf("docs/token-claims.md has a row for %s.%s, which is not a JSON claim", item.name, f)
			}
		}
	}

	var docTypes []string
	for _, m := range backtickWord.FindAllStringSubmatch(doc["tokenclaims.Payload"][tokenclaims.ClaimType], -1) {
		docTypes = append(docTypes, m[1])
	}
	wantTypes := []string{tokenclaims.TokenTypeDPoP, tokenclaims.TokenTypeBearer}
	if !slices.Equal(sorted(docTypes), sorted(wantTypes)) {
		t.Errorf("docs/token-claims.md lists typ values %v, constants are %v", docTypes, wantTypes)
	}

	roleRows, ok := doc["tokenclaims.Role"]
	if !ok {
		t.Fatal("docs/token-claims.md has no section for tokenclaims.Role")
	}
	var docRoles []string
	for r := range roleRows {
		docRoles = append(docRoles, r)
	}
	var wantRoles []string
	for _, r := range tokenclaims.AllRoles() {
		wantRoles = append(wantRoles, string(r))
	}
	if !slices.Equal(sorted(docRoles), sorted(wantRoles)) {
		t.Errorf("docs/token-claims.md lists roles %v, AllRoles() has %v", docRoles, wantRoles)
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
