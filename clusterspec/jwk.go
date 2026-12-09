package clusterspec

import (
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

const maxKidLen = 128

const MaxGatewayKeys = 2

const (
	JWKKeyTypeEC = "EC"
	JWKCurveP256 = "P-256"
	JWKUseSig    = "sig"
	JWKAlgES256  = "ES256"
)

type JWKS struct {
	Keys []JWK `json:"keys"`
}

type JWK struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
	Kid string `json:"kid"`
	Use string `json:"use,omitempty"`
	Alg string `json:"alg,omitempty"`
}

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

func (k JWK) Validate() error {
	if k.Kty != JWKKeyTypeEC || k.Crv != JWKCurveP256 {
		return fmt.Errorf("kty %q crv %q, want EC P-256", k.Kty, k.Crv)
	}
	if k.Kid == "" || len(k.Kid) > maxKidLen || strings.IndexFunc(k.Kid, func(r rune) bool { return r < '!' || r > '~' }) >= 0 {
		return fmt.Errorf("kid must be 1-%d printable ASCII characters", maxKidLen)
	}
	if k.Use != "" && k.Use != JWKUseSig {
		return fmt.Errorf("use %q, want sig", k.Use)
	}
	if k.Alg != "" && k.Alg != JWKAlgES256 {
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
