package tokenclaims_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/allodium-co/contract/tokenclaims"
)

func TestPayloadGoldenBackwardCompat(t *testing.T) {
	files, err := filepath.Glob("testdata/payload_*.json")
	if err != nil {
		t.Fatalf("glob testdata: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("no golden payload samples found under testdata/")
	}

	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			raw, err := os.ReadFile(f)
			if err != nil {
				t.Fatalf("read %s: %v", f, err)
			}

			var old map[string]any
			if err := json.Unmarshal(raw, &old); err != nil {
				t.Fatalf("golden %s is not valid JSON: %v", f, err)
			}

			var payload tokenclaims.Payload
			if err := json.Unmarshal(raw, &payload); err != nil {
				t.Fatalf("current Payload cannot decode golden %s: %v", f, err)
			}
			if !tokenclaims.ValidAudience(payload.Audience) {
				t.Errorf("golden %s audience %q fails ValidAudience", f, payload.Audience)
			}
			if payload.Type != tokenclaims.TokenTypeDPoP && payload.Type != tokenclaims.TokenTypeBearer {
				t.Errorf("golden %s typ %q is neither %q nor %q", f, payload.Type, tokenclaims.TokenTypeDPoP, tokenclaims.TokenTypeBearer)
			}
			for _, role := range payload.Roles {
				if _, err := tokenclaims.ParseRole(string(role)); err != nil {
					t.Errorf("golden %s role %q fails ParseRole: %v", f, role, err)
				}
			}

			reencoded, err := json.Marshal(&payload)
			if err != nil {
				t.Fatalf("re-encode %s: %v", f, err)
			}
			var got map[string]any
			if err := json.Unmarshal(reencoded, &got); err != nil {
				t.Fatalf("re-encoded %s is not valid JSON: %v", f, err)
			}

			if diff := missingFrom(old, got, ""); diff != "" {
				t.Errorf("breaking token claims change: golden %s no longer round-trips through Payload:\n%s", f, diff)
			}
		})
	}
}

func TestGoldenCoversAllRoles(t *testing.T) {
	raw, err := os.ReadFile("testdata/payload_browser.json")
	if err != nil {
		t.Fatalf("read canonical browser golden: %v", err)
	}
	var payload tokenclaims.Payload
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("unmarshal canonical browser golden: %v", err)
	}
	for _, role := range tokenclaims.AllRoles() {
		if !slices.Contains(payload.Roles, role) {
			t.Errorf("canonical browser golden does not contain role %q", role)
		}
	}
}

func TestClaimConstantsMatchPayloadTags(t *testing.T) {
	wantPayloadClaims := []string{
		tokenclaims.ClaimIssuer,
		tokenclaims.ClaimSubject,
		tokenclaims.ClaimAudience,
		tokenclaims.ClaimExpiry,
		tokenclaims.ClaimNotBefore,
		tokenclaims.ClaimIssuedAt,
		tokenclaims.ClaimJWTID,
		tokenclaims.ClaimType,
		tokenclaims.ClaimAuthorizedParty,
		tokenclaims.ClaimConfirmation,
		tokenclaims.ClaimPreferredUsername,
		tokenclaims.ClaimGroups,
		tokenclaims.ClaimRoles,
		tokenclaims.ClaimMachine,
	}
	gotPayloadClaims := jsonFieldNames(reflect.TypeFor[tokenclaims.Payload]())
	if !slices.Equal(sorted(gotPayloadClaims), sorted(wantPayloadClaims)) {
		t.Errorf("Payload JSON tags = %v, want claim constants %v", gotPayloadClaims, wantPayloadClaims)
	}

	gotCnfClaims := jsonFieldNames(reflect.TypeFor[tokenclaims.Confirmation]())
	wantCnfClaims := []string{tokenclaims.ClaimConfirmationJKT}
	if !slices.Equal(gotCnfClaims, wantCnfClaims) {
		t.Errorf("Confirmation JSON tags = %v, want %v", gotCnfClaims, wantCnfClaims)
	}
}

func TestCanonicalPayloadOmitsEmptyOptionalClaims(t *testing.T) {
	p := tokenclaims.Payload{
		Issuer:            "https://auth.dp.example.com",
		Subject:           "user-1",
		Audience:          tokenclaims.Audience("ws-1"),
		Expiry:            1800000300,
		Type:              tokenclaims.TokenTypeDPoP,
		PreferredUsername: "alice@example.com",
	}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, omitted := range []string{
		tokenclaims.ClaimNotBefore,
		tokenclaims.ClaimIssuedAt,
		tokenclaims.ClaimJWTID,
		tokenclaims.ClaimAuthorizedParty,
		tokenclaims.ClaimConfirmation,
		tokenclaims.ClaimGroups,
		tokenclaims.ClaimRoles,
		tokenclaims.ClaimMachine,
	} {
		if _, present := obj[omitted]; present {
			t.Errorf("empty optional claim %q was emitted as %v", omitted, obj[omitted])
		}
	}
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

func sorted(s []string) []string {
	out := slices.Clone(s)
	slices.Sort(out)
	return out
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
				return fmt.Sprintf("%s: key %q dropped from payload", path, k)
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
