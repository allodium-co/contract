package release

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

type Digest string

const sha256Prefix = "sha256:"

var (
	sha256HexPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
	sha512HexPattern = regexp.MustCompile(`^[0-9a-f]{128}$`)
)

func (d Digest) Valid() bool {
	h, ok := strings.CutPrefix(string(d), sha256Prefix)
	return ok && sha256HexPattern.MatchString(h)
}

func (d Digest) String() string {
	return string(d)
}

func (d Digest) Hex() string {
	h, ok := strings.CutPrefix(string(d), sha256Prefix)
	if !ok {
		return ""
	}
	return h
}

func ParseDigest(s string) (Digest, error) {
	d := Digest(s)
	if !d.Valid() {
		return "", fmt.Errorf("digest %q must be sha256:<64 lowercase hex>", s)
	}
	return d, nil
}

func DigestBytes(raw []byte) Digest {
	sum := sha256.Sum256(raw)
	return Digest(sha256Prefix + hex.EncodeToString(sum[:]))
}
