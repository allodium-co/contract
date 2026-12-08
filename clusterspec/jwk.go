package clusterspec

import (
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// maxKidLen bounds a kid, which the control plane stores and writes to
// Keycloak.
const maxKidLen = 128

// MaxGatewayKeys is the most keys the gateway reports: the one it signs with
// and the one it is rotating to.
const MaxGatewayKeys = 2

// JWKS is a JSON Web Key Set (RFC 7517) of the gateway's public signing keys.
// The gateway signs its private_key_jwt client assertions to Keycloak with
// one of them, so Keycloak stores no secret for a service account's client;
// the control plane registers the set on every service account client in the
// workspace's realm, in the client's "jwks.string" attribute. During a
// rotation the set holds both keys, and Keycloak picks one by the assertion's
// kid.
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// JWK is one public EC P-256 key for ES256. It has no member for the private
// key, so a private key the gateway put in the frame by mistake is dropped
// when the frame is decoded and never reaches the control plane.
type JWK struct {
	Kty string `json:"kty"`           // "EC"
	Crv string `json:"crv"`           // "P-256"
	X   string `json:"x"`             // base64url, no padding, 32 bytes
	Y   string `json:"y"`             // base64url, no padding, 32 bytes
	Kid string `json:"kid"`           // unique in the set, 1-128 printable ASCII
	Use string `json:"use,omitempty"` // empty or "sig"
	Alg string `json:"alg,omitempty"` // empty or "ES256"
}

// Validate rejects a set the control plane must not register: nil, empty,
// more than MaxGatewayKeys keys, a repeated kid, or a key that fails
// JWK.Validate.
func (s *JWKS) Validate() error {
	if s == nil || len(s.Keys) == 0 {
		return errors.New("no keys")
	}
	if len(s.Keys) > MaxGatewayKeys {
		return fmt.Errorf("%d keys, at most %d allowed", len(s.Keys), MaxGatewayKeys)
	}
	seen := map[string]bool{}
	for i, k := range s.Keys {
		if err := k.Validate(); err != nil {
			return fmt.Errorf("keys[%d]: %w", i, err)
		}
		if seen[k.Kid] {
			return fmt.Errorf("keys[%d]: kid %q repeated", i, k.Kid)
		}
		seen[k.Kid] = true
	}
	return nil
}

// Validate rejects a key that is not an EC P-256 point usable for ES256
// signatures, or that has no kid.
func (k JWK) Validate() error {
	if k.Kty != "EC" || k.Crv != "P-256" {
		return fmt.Errorf("kty %q crv %q, want EC P-256", k.Kty, k.Crv)
	}
	if k.Kid == "" || len(k.Kid) > maxKidLen || strings.IndexFunc(k.Kid, func(r rune) bool { return r < '!' || r > '~' }) >= 0 {
		return fmt.Errorf("kid must be 1-%d printable ASCII characters", maxKidLen)
	}
	if k.Use != "" && k.Use != "sig" {
		return fmt.Errorf("use %q, want sig", k.Use)
	}
	if k.Alg != "" && k.Alg != "ES256" {
		return fmt.Errorf("alg %q, want ES256", k.Alg)
	}
	x, err := coordinate("x", k.X)
	if err != nil {
		return err
	}
	y, err := coordinate("y", k.Y)
	if err != nil {
		return err
	}
	point := append(append([]byte{4}, x...), y...)
	if _, err := ecdh.P256().NewPublicKey(point); err != nil {
		return errors.New("x and y are not a point on P-256")
	}
	return nil
}

func coordinate(name, value string) ([]byte, error) {
	b, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil {
		return nil, fmt.Errorf("%s is not unpadded base64url", name)
	}
	if len(b) != 32 {
		return nil, fmt.Errorf("%s is %d bytes, want 32", name, len(b))
	}
	return b, nil
}
