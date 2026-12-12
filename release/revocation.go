package release

import (
	"fmt"
	"strings"
	"time"
)

type RevocationList struct {
	Schema  int          `json:"schema"`
	Revoked []Revocation `json:"revoked"`
}

type Revocation struct {
	Digest    Digest `json:"digest"`
	Version   string `json:"version,omitempty"`
	Sequence  int64  `json:"sequence,omitempty"`
	Reason    string `json:"reason"`
	RevokedAt string `json:"revoked_at"`
}

func ParseRevocationList(raw []byte) (RevocationList, error) {
	var rl RevocationList
	if err := decodeStrict(raw, &rl); err != nil {
		return RevocationList{}, err
	}
	if err := rl.Validate(); err != nil {
		return RevocationList{}, err
	}
	return rl, nil
}

func (rl RevocationList) Validate() error {
	if rl.Schema != CurrentSchemaVersion {
		return fmt.Errorf("%w: got %d, supported %d", ErrUnsupportedSchema, rl.Schema, CurrentSchemaVersion)
	}
	if rl.Revoked == nil {
		return fmt.Errorf("%w: revoked array is required", ErrInvalidRevocation)
	}
	seen := make(map[Digest]struct{}, len(rl.Revoked))
	for _, entry := range rl.Revoked {
		if !entry.Digest.Valid() {
			return fmt.Errorf("%w: digest %q must be sha256:<64 lowercase hex>", ErrInvalidRevocation, entry.Digest)
		}
		if _, dup := seen[entry.Digest]; dup {
			return fmt.Errorf("%w: duplicate revoked digest %q", ErrInvalidRevocation, entry.Digest)
		}
		seen[entry.Digest] = struct{}{}
		if entry.Version != "" {
			if _, err := parseSemVer(entry.Version); err != nil {
				return fmt.Errorf("%w: entry %q version: %w", ErrInvalidRevocation, entry.Digest, err)
			}
		}
		if entry.Sequence < 0 {
			return fmt.Errorf("%w: entry %q sequence must be non-negative, got %d", ErrInvalidRevocation, entry.Digest, entry.Sequence)
		}
		if strings.TrimSpace(entry.Reason) == "" {
			return fmt.Errorf("%w: entry %q reason is required", ErrInvalidRevocation, entry.Digest)
		}
		if _, err := time.Parse(time.RFC3339, entry.RevokedAt); err != nil {
			return fmt.Errorf("%w: entry %q revoked_at %q must be RFC 3339: %w", ErrInvalidRevocation, entry.Digest, entry.RevokedAt, err)
		}
	}
	return nil
}

func (rl RevocationList) Lookup(d Digest) (Revocation, bool) {
	for _, entry := range rl.Revoked {
		if entry.Digest == d {
			return entry, true
		}
	}
	return Revocation{}, false
}

func (rl RevocationList) IsRevoked(d Digest) bool {
	_, ok := rl.Lookup(d)
	return ok
}
