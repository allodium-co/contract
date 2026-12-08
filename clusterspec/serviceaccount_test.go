package clusterspec_test

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/allodium-co/contract/clusterspec"
)

// Known-answer vector for implementations outside Go: the secret, its
// checksum, and its hash under a fixed salt.
const (
	vectorSecret = "alm_svc_0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefg3dA9UR"
	vectorSalt   = "0123456789abcdef"
	vectorHash   = "257608273c71783ca1c5e3d3d2132304d54ae089e399ad2de929832322af8455"
)

var t0 = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

func vectorSlot() clusterspec.ServiceAccountSecret {
	h, err := hex.DecodeString(vectorHash)
	if err != nil {
		panic(err)
	}
	return clusterspec.ServiceAccountSecret{
		Alg:       clusterspec.SecretHashHMACSHA256,
		Salt:      []byte(vectorSalt),
		Hash:      h,
		ExpiresAt: t0.Add(time.Hour),
	}
}

func validServiceAccount() clusterspec.ServiceAccountSpec {
	return clusterspec.ServiceAccountSpec{
		ClientID:    "svc-dbt-nightly",
		DisplayName: "dbt nightly run",
		Enabled:     true,
		Secrets:     []clusterspec.ServiceAccountSecret{vectorSlot()},
	}
}

func TestServiceAccountSecretVector(t *testing.T) {
	if !clusterspec.ValidServiceAccountSecret(vectorSecret) {
		t.Fatalf("vector secret %q is not well-formed", vectorSecret)
	}
	if !vectorSlot().Matches(vectorSecret) {
		t.Errorf("vector secret does not match HMAC-SHA256(salt %q) = %s", vectorSalt, vectorHash)
	}
}

func TestNewServiceAccountSecret(t *testing.T) {
	seen := map[string]bool{}
	for range 100 {
		s, err := clusterspec.NewServiceAccountSecret()
		if err != nil {
			t.Fatal(err)
		}
		if !clusterspec.ValidServiceAccountSecret(s) {
			t.Fatalf("NewServiceAccountSecret() = %q, which is not well-formed", s)
		}
		if len(s) != clusterspec.ServiceAccountSecretLen || !strings.HasPrefix(s, clusterspec.ServiceAccountSecretPrefix) {
			t.Fatalf("NewServiceAccountSecret() = %q, want %d characters starting %q", s, clusterspec.ServiceAccountSecretLen, clusterspec.ServiceAccountSecretPrefix)
		}
		if seen[s] {
			t.Fatalf("NewServiceAccountSecret() repeated %q", s)
		}
		seen[s] = true
	}
}

func TestValidServiceAccountSecretRejects(t *testing.T) {
	body := vectorSecret[len(clusterspec.ServiceAccountSecretPrefix):]
	cases := map[string]string{
		"empty":              "",
		"no prefix":          body,
		"other prefix":       "alm_xyz_" + body,
		"upper-case prefix":  "ALM_SVC_" + body,
		"one short":          vectorSecret[:len(vectorSecret)-1],
		"one long":           vectorSecret + "0",
		"wrong checksum":     vectorSecret[:len(vectorSecret)-1] + "S",
		"changed body":       strings.Replace(vectorSecret, "0123", "1123", 1),
		"swapped characters": strings.Replace(vectorSecret, "AB", "BA", 1),
		"non-base62 body":    strings.Replace(vectorSecret, "A", "-", 1),
		"trailing newline":   vectorSecret[:len(vectorSecret)-1] + "\n",
	}
	for name, s := range cases {
		if clusterspec.ValidServiceAccountSecret(s) {
			t.Errorf("%s: ValidServiceAccountSecret(%q) = true", name, s)
		}
	}
}

func TestHashServiceAccountSecret(t *testing.T) {
	a, err := clusterspec.HashServiceAccountSecret(vectorSecret)
	if err != nil {
		t.Fatal(err)
	}
	b, err := clusterspec.HashServiceAccountSecret(vectorSecret)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Matches(vectorSecret) || !b.Matches(vectorSecret) {
		t.Error("a fresh slot does not match its own secret")
	}
	if bytes.Equal(a.Salt, b.Salt) || bytes.Equal(a.Hash, b.Hash) {
		t.Error("two slots for the same secret share a salt or hash")
	}
	other, err := clusterspec.NewServiceAccountSecret()
	if err != nil {
		t.Fatal(err)
	}
	if a.Matches(other) {
		t.Error("a slot matched a different secret")
	}
	a.NeverExpires = true
	acct := validServiceAccount()
	acct.Secrets = []clusterspec.ServiceAccountSecret{a}
	if err := acct.Validate(); err != nil {
		t.Errorf("an account with a fresh slot fails Validate: %v", err)
	}
	if _, err := clusterspec.HashServiceAccountSecret("not-a-secret"); err == nil {
		t.Error("HashServiceAccountSecret accepted a malformed secret")
	}
}

func TestServiceAccountAccepts(t *testing.T) {
	cases := map[string]struct {
		mutate func(*clusterspec.ServiceAccountSpec)
		secret string
		now    time.Time
		want   bool
	}{
		"match":       {func(*clusterspec.ServiceAccountSpec) {}, vectorSecret, t0, true},
		"disabled":    {func(a *clusterspec.ServiceAccountSpec) { a.Enabled = false }, vectorSecret, t0, false},
		"at expiry":   {func(*clusterspec.ServiceAccountSpec) {}, vectorSecret, t0.Add(time.Hour), false},
		"just before": {func(*clusterspec.ServiceAccountSpec) {}, vectorSecret, t0.Add(time.Hour - time.Nanosecond), true},
		"never expires": {func(a *clusterspec.ServiceAccountSpec) {
			a.Secrets[0].ExpiresAt, a.Secrets[0].NeverExpires = time.Time{}, true
		}, vectorSecret, t0.AddDate(100, 0, 0), true},
		"no secrets":     {func(a *clusterspec.ServiceAccountSpec) { a.Secrets = nil }, vectorSecret, t0, false},
		"wrong secret":   {func(*clusterspec.ServiceAccountSpec) {}, "alm_svc_zyxwvutsrqponmlkjihgfedcbaZYXWVUTSRQPONMLKJ3nnTpB", t0, false},
		"malformed":      {func(*clusterspec.ServiceAccountSpec) {}, vectorSecret + " ", t0, false},
		"unknown alg":    {func(a *clusterspec.ServiceAccountSpec) { a.Secrets[0].Alg = "argon2id" }, vectorSecret, t0, false},
		"truncated hash": {func(a *clusterspec.ServiceAccountSpec) { a.Secrets[0].Hash = a.Secrets[0].Hash[:16] }, vectorSecret, t0, false},
		"second slot hit": {func(a *clusterspec.ServiceAccountSpec) {
			a.Secrets = append([]clusterspec.ServiceAccountSecret{{Alg: "x", NeverExpires: true}}, a.Secrets...)
		}, vectorSecret, t0, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			a := validServiceAccount()
			tc.mutate(&a)
			if got := a.Accepts(tc.secret, tc.now); got != tc.want {
				t.Errorf("Accepts = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestServiceAccountValidateAccepts(t *testing.T) {
	cases := map[string]func(*clusterspec.ServiceAccountSpec){
		"as is":       func(*clusterspec.ServiceAccountSpec) {},
		"disabled":    func(a *clusterspec.ServiceAccountSpec) { a.Enabled = false },
		"no secrets":  func(a *clusterspec.ServiceAccountSpec) { a.Secrets = nil },
		"two secrets": func(a *clusterspec.ServiceAccountSpec) { a.Secrets = append(a.Secrets, vectorSlot()) },
		"never expires": func(a *clusterspec.ServiceAccountSpec) {
			a.Secrets[0].ExpiresAt, a.Secrets[0].NeverExpires = time.Time{}, true
		},
		"already expired": func(a *clusterspec.ServiceAccountSpec) { a.Secrets[0].ExpiresAt = t0.AddDate(-1, 0, 0) },
		"unknown alg": func(a *clusterspec.ServiceAccountSpec) {
			a.Secrets[0] = clusterspec.ServiceAccountSecret{Alg: "argon2id", NeverExpires: true}
		},
		"one-character name": func(a *clusterspec.ServiceAccountSpec) { a.ClientID = "svc-a" },
		"longest client ID":  func(a *clusterspec.ServiceAccountSpec) { a.ClientID = "svc-" + strings.Repeat("a", 59) },
		"unicode name":       func(a *clusterspec.ServiceAccountSpec) { a.DisplayName = "Rapport för ekonomi" },
		"longest name":       func(a *clusterspec.ServiceAccountSpec) { a.DisplayName = strings.Repeat("é", 128) },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			a := validServiceAccount()
			mutate(&a)
			if err := a.Validate(); err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestServiceAccountValidateRejects(t *testing.T) {
	cases := map[string]func(*clusterspec.ServiceAccountSpec){
		"empty client ID":       func(a *clusterspec.ServiceAccountSpec) { a.ClientID = "" },
		"no prefix":             func(a *clusterspec.ServiceAccountSpec) { a.ClientID = "dbt-nightly" },
		"prefix only":           func(a *clusterspec.ServiceAccountSpec) { a.ClientID = "svc-" },
		"upper case":            func(a *clusterspec.ServiceAccountSpec) { a.ClientID = "svc-DBT" },
		"colon":                 func(a *clusterspec.ServiceAccountSpec) { a.ClientID = "svc-dbt:x" },
		"trailing hyphen":       func(a *clusterspec.ServiceAccountSpec) { a.ClientID = "svc-dbt-" },
		"client ID too long":    func(a *clusterspec.ServiceAccountSpec) { a.ClientID = "svc-" + strings.Repeat("a", 60) },
		"no display name":       func(a *clusterspec.ServiceAccountSpec) { a.DisplayName = "" },
		"display name too long": func(a *clusterspec.ServiceAccountSpec) { a.DisplayName = strings.Repeat("a", 129) },
		"control character":     func(a *clusterspec.ServiceAccountSpec) { a.DisplayName = "dbt\nnightly" },
		"invalid UTF-8":         func(a *clusterspec.ServiceAccountSpec) { a.DisplayName = "dbt\xff" },
		"three secrets": func(a *clusterspec.ServiceAccountSpec) {
			a.Secrets = []clusterspec.ServiceAccountSecret{vectorSlot(), vectorSlot(), vectorSlot()}
		},
		"no alg":        func(a *clusterspec.ServiceAccountSpec) { a.Secrets[0].Alg = "" },
		"short salt":    func(a *clusterspec.ServiceAccountSpec) { a.Secrets[0].Salt = a.Secrets[0].Salt[:8] },
		"no salt":       func(a *clusterspec.ServiceAccountSpec) { a.Secrets[0].Salt = nil },
		"short hash":    func(a *clusterspec.ServiceAccountSpec) { a.Secrets[0].Hash = a.Secrets[0].Hash[:31] },
		"no expiry":     func(a *clusterspec.ServiceAccountSpec) { a.Secrets[0].ExpiresAt = time.Time{} },
		"both expiries": func(a *clusterspec.ServiceAccountSpec) { a.Secrets[0].NeverExpires = true },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			a := validServiceAccount()
			mutate(&a)
			if err := a.Validate(); err == nil {
				t.Error("Validate() = nil, want an error")
			}
		})
	}
}

// A field missing from the wire must never widen access: no "enabled" is
// disabled, and a slot with no expiry is malformed rather than "never".
func TestServiceAccountMissingFieldsFailClosed(t *testing.T) {
	raw := `{"clientId":"svc-a","displayName":"a","secrets":[{"alg":"hmac-sha256","salt":"MDEyMzQ1Njc4OWFiY2RlZg==","hash":"JXYIJzxxeDyhxePT0hMjBNVK4Injma0t6SmDIyKvhFU="}]}`
	var a clusterspec.ServiceAccountSpec
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		t.Fatal(err)
	}
	if a.Enabled {
		t.Error("an account without enabled decoded as enabled")
	}
	if err := a.Validate(); err == nil {
		t.Error("a slot without expiresAt or neverExpires passed Validate")
	}
}

func TestServiceAccountStatusOmitsUnsetFields(t *testing.T) {
	b, err := json.Marshal(clusterspec.ServiceAccountStatus{ClientID: "svc-a"})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(b), `{"clientId":"svc-a"}`; got != want {
		t.Errorf("marshal = %s, want %s", got, want)
	}
}

// The wire carries exactly these fields. A new one needs a deliberate change
// here, so nothing like a plaintext secret or a network list slips in.
func TestServiceAccountWireFields(t *testing.T) {
	cases := []struct {
		typ  reflect.Type
		want []string
	}{
		{reflect.TypeFor[clusterspec.ServiceAccountSpec](), []string{"clientId", "displayName", "enabled", "secrets"}},
		{reflect.TypeFor[clusterspec.ServiceAccountSecret](), []string{"alg", "expiresAt", "hash", "neverExpires", "salt"}},
		{reflect.TypeFor[clusterspec.ServiceAccountStatus](), []string{"clientId", "lastUsedAt", "lastUsedIp"}},
		{reflect.TypeFor[clusterspec.JWK](), []string{"alg", "crv", "kid", "kty", "use", "x", "y"}},
	}
	for _, tc := range cases {
		var got []string
		for i := range tc.typ.NumField() {
			name, _, _ := strings.Cut(tc.typ.Field(i).Tag.Get("json"), ",")
			got = append(got, name)
		}
		slices.Sort(got)
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s wire fields = %v, want %v", tc.typ.Name(), got, tc.want)
		}
	}
}

func TestServiceAccountAcceptsOnlyValidAccounts(t *testing.T) {
	cases := map[string]func(*clusterspec.ServiceAccountSpec){
		"both expiries": func(a *clusterspec.ServiceAccountSpec) {
			a.Secrets[0].ExpiresAt, a.Secrets[0].NeverExpires = t0.AddDate(-1, 0, 0), true
		},
		"bad client ID":   func(a *clusterspec.ServiceAccountSpec) { a.ClientID = "dbt" },
		"three secrets":   func(a *clusterspec.ServiceAccountSpec) { a.Secrets = append(a.Secrets, vectorSlot(), vectorSlot()) },
		"no display name": func(a *clusterspec.ServiceAccountSpec) { a.DisplayName = "" },
		"slot with no alg": func(a *clusterspec.ServiceAccountSpec) {
			a.Secrets = append(a.Secrets, clusterspec.ServiceAccountSecret{NeverExpires: true})
		},
		"slot no expiry":    func(a *clusterspec.ServiceAccountSpec) { a.Secrets[0].ExpiresAt = time.Time{} },
		"bidi in the name":  func(a *clusterspec.ServiceAccountSpec) { a.DisplayName = "prod\u202eloader" },
		"zero-width spaces": func(a *clusterspec.ServiceAccountSpec) { a.DisplayName = "prod\u200bloader" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			a := validServiceAccount()
			mutate(&a)
			if a.Accepts(vectorSecret, t0) {
				t.Error("Accepts = true for an account that fails Validate")
			}
		})
	}
}

func TestIndexServiceAccounts(t *testing.T) {
	a := validServiceAccount()
	b := validServiceAccount()
	b.ClientID = "svc-bi"
	dupDisabled := validServiceAccount()
	dupDisabled.Enabled = false
	invalid := validServiceAccount()
	invalid.ClientID = "svc-bad"
	invalid.DisplayName = ""

	index, err := clusterspec.IndexServiceAccounts([]clusterspec.ServiceAccountSpec{a, b, dupDisabled, invalid})
	if _, ok := index["svc-bi"]; !ok || len(index) != 1 {
		t.Errorf("index = %v, want only svc-bi", index)
	}
	if err == nil || !strings.Contains(err.Error(), "appears 2 times") || !strings.Contains(err.Error(), "displayName") {
		t.Errorf("err = %v, want the duplicate and the invalid account named", err)
	}

	index, err = clusterspec.IndexServiceAccounts([]clusterspec.ServiceAccountSpec{a, b})
	if err != nil || len(index) != 2 {
		t.Errorf("IndexServiceAccounts(two valid) = %v, %v", index, err)
	}
	if index, err := clusterspec.IndexServiceAccounts(nil); err != nil || len(index) != 0 {
		t.Errorf("IndexServiceAccounts(nil) = %v, %v", index, err)
	}
}

func TestServiceAccountStatusValidate(t *testing.T) {
	cases := map[string]struct {
		status clusterspec.ServiceAccountStatus
		ok     bool
	}{
		"never used":    {clusterspec.ServiceAccountStatus{ClientID: "svc-a"}, true},
		"IPv4":          {clusterspec.ServiceAccountStatus{ClientID: "svc-a", LastUsedAt: t0, LastUsedIP: "203.0.113.7"}, true},
		"IPv6":          {clusterspec.ServiceAccountStatus{ClientID: "svc-a", LastUsedAt: t0, LastUsedIP: "2001:db8::1"}, true},
		"bad client ID": {clusterspec.ServiceAccountStatus{ClientID: "a"}, false},
		"with port":     {clusterspec.ServiceAccountStatus{ClientID: "svc-a", LastUsedIP: "203.0.113.7:443"}, false},
		"with zone":     {clusterspec.ServiceAccountStatus{ClientID: "svc-a", LastUsedIP: "fe80::1%eth0"}, false},
		"hostname":      {clusterspec.ServiceAccountStatus{ClientID: "svc-a", LastUsedIP: "example.com"}, false},
		"long junk":     {clusterspec.ServiceAccountStatus{ClientID: "svc-a", LastUsedIP: strings.Repeat("1", 4096)}, false},
	}
	for name, tc := range cases {
		if err := tc.status.Validate(); (err == nil) != tc.ok {
			t.Errorf("%s: Validate() = %v, want ok=%v", name, err, tc.ok)
		}
	}
}
