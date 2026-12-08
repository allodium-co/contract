package clusterspec_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/allodium-co/contract/clusterspec"
)

func newJWK(t *testing.T, kid string) clusterspec.JWK {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := k.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	enc := base64.RawURLEncoding
	return clusterspec.JWK{Kty: "EC", Crv: "P-256", X: enc.EncodeToString(raw[1:33]), Y: enc.EncodeToString(raw[33:]), Kid: kid, Use: "sig", Alg: "ES256"}
}

func TestJWKSValidateAccepts(t *testing.T) {
	cases := map[string]func(*clusterspec.JWKS){
		"one key":          func(*clusterspec.JWKS) {},
		"rotation":         func(s *clusterspec.JWKS) { s.Keys = append(s.Keys, newJWK(t, "gw-2")) },
		"no use or alg":    func(s *clusterspec.JWKS) { s.Keys[0].Use, s.Keys[0].Alg = "", "" },
		"longest kid":      func(s *clusterspec.JWKS) { s.Keys[0].Kid = strings.Repeat("k", 128) },
		"thumbprint kid":   func(s *clusterspec.JWKS) { s.Keys[0].Kid = "NzbLsXh8uDCcd-6MNwXF4W_7noWXFZAfHkxZsRGC9Xs" },
		"fixture key":      func(s *clusterspec.JWKS) { s.Keys[0] = knownKey() },
		"two distinct kid": func(s *clusterspec.JWKS) { s.Keys = append(s.Keys, knownKey()) },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			s := clusterspec.JWKS{Keys: []clusterspec.JWK{newJWK(t, "gw-1")}}
			mutate(&s)
			if err := s.Validate(); err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
		})
	}
}

func knownKey() clusterspec.JWK {
	return clusterspec.JWK{Kty: "EC", Crv: "P-256", X: "ftnkUgCMgDpCbhLtwTQm06XYAvghqW20Biy3y97E2bA", Y: "zRlfgap1bmSGzt41mKIDMxzkVDDAF-abGCFVXZaZljU", Kid: "gw-2026-12"}
}

func TestJWKSValidateRejects(t *testing.T) {
	cases := map[string]func(*clusterspec.JWKS){
		"no keys":        func(s *clusterspec.JWKS) { s.Keys = nil },
		"three keys":     func(s *clusterspec.JWKS) { s.Keys = append(s.Keys, newJWK(t, "gw-2"), newJWK(t, "gw-3")) },
		"repeated kid":   func(s *clusterspec.JWKS) { s.Keys = append(s.Keys, newJWK(t, "gw-1")) },
		"RSA":            func(s *clusterspec.JWKS) { s.Keys[0].Kty = "RSA" },
		"P-384":          func(s *clusterspec.JWKS) { s.Keys[0].Crv = "P-384" },
		"no kid":         func(s *clusterspec.JWKS) { s.Keys[0].Kid = "" },
		"kid too long":   func(s *clusterspec.JWKS) { s.Keys[0].Kid = strings.Repeat("k", 129) },
		"kid with space": func(s *clusterspec.JWKS) { s.Keys[0].Kid = "gw 1" },
		"kid non-ASCII":  func(s *clusterspec.JWKS) { s.Keys[0].Kid = "gw-é" },
		"use enc":        func(s *clusterspec.JWKS) { s.Keys[0].Use = "enc" },
		"alg RS256":      func(s *clusterspec.JWKS) { s.Keys[0].Alg = "RS256" },
		"padded x":       func(s *clusterspec.JWKS) { s.Keys[0].X += "=" },
		"std base64 y":   func(s *clusterspec.JWKS) { s.Keys[0].Y = strings.NewReplacer("-", "+", "_", "/").Replace(knownKey().Y) },
		"short x":        func(s *clusterspec.JWKS) { s.Keys[0].X = s.Keys[0].X[:40] },
		"no y":           func(s *clusterspec.JWKS) { s.Keys[0].Y = "" },
		"not on curve":   func(s *clusterspec.JWKS) { s.Keys[0].Y = s.Keys[0].X },
		"point at zeros": func(s *clusterspec.JWKS) {
			z := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
			s.Keys[0].X, s.Keys[0].Y = z, z
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			s := clusterspec.JWKS{Keys: []clusterspec.JWK{newJWK(t, "gw-1")}}
			mutate(&s)
			if err := s.Validate(); err == nil {
				t.Error("Validate() = nil, want an error")
			}
		})
	}
}

// A private key sent by mistake must not survive decoding, so it never
// reaches the control plane's storage or Keycloak.
func TestJWKDropsPrivateKey(t *testing.T) {
	raw := `{"keys":[{"kty":"EC","crv":"P-256","x":"ftnkUgCMgDpCbhLtwTQm06XYAvghqW20Biy3y97E2bA","y":"zRlfgap1bmSGzt41mKIDMxzkVDDAF-abGCFVXZaZljU","kid":"gw","d":"c2VjcmV0c2VjcmV0c2VjcmV0c2VjcmV0c2VjcmV0MTI"}]}`
	var s clusterspec.JWKS
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"d"`) {
		t.Errorf("private key survived a round trip: %s", b)
	}
}

func TestNilJWKSIsInvalid(t *testing.T) {
	var s *clusterspec.JWKS
	if err := s.Validate(); err == nil {
		t.Error("a nil set passed Validate")
	}
}
