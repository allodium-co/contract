package release

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
)

type RevocationList struct {
	Schema  int          `json:"schema"`
	Version int64        `json:"version"`
	Expires string       `json:"expires"`
	Revoked []Revocation `json:"revoked"`
}

type Revocation struct {
	Digest                 Digest `json:"digest"`
	Version                string `json:"version,omitempty"`
	Sequence               int64  `json:"sequence,omitempty"`
	MinReplacementSequence int64  `json:"min_replacement_sequence"`
	Reason                 string `json:"reason"`
	RevokedAt              string `json:"revoked_at"`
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

func CompareRevocationLists(a, b RevocationList) int {
	return cmp.Compare(a.Version, b.Version)
}

func (rl RevocationList) Validate() error {
	if rl.Schema != CurrentSchemaVersion {
		return fmt.Errorf("%w: got %d, supported %d", ErrUnsupportedSchema, rl.Schema, CurrentSchemaVersion)
	}
	if rl.Version < 1 {
		return fmt.Errorf("%w: version must be at least 1, got %d", ErrInvalidRevocation, rl.Version)
	}
	if _, err := time.Parse(time.RFC3339, rl.Expires); err != nil {
		return fmt.Errorf("%w: expires %q must be RFC 3339: %w", ErrInvalidRevocation, rl.Expires, err)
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
		if entry.MinReplacementSequence < 1 {
			return fmt.Errorf("%w: entry %q min_replacement_sequence must be at least 1, got %d", ErrInvalidRevocation, entry.Digest, entry.MinReplacementSequence)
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

func (rl RevocationList) ExpiresAt() (time.Time, error) {
	t, err := time.Parse(time.RFC3339, rl.Expires)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: expires %q must be RFC 3339: %w", ErrInvalidRevocation, rl.Expires, err)
	}
	return t, nil
}

func (rl RevocationList) CheckFresh(now time.Time) error {
	if err := rl.Validate(); err != nil {
		return err
	}
	exp, err := rl.ExpiresAt()
	if err != nil {
		return err
	}
	if !now.Before(exp) {
		return fmt.Errorf("%w: revocation list version %d expired at %s", ErrRevocationExpired, rl.Version, rl.Expires)
	}
	return nil
}

func (rl RevocationList) CheckMinVersion(minVersion int64) error {
	if err := rl.Validate(); err != nil {
		return err
	}
	if minVersion < 1 {
		return fmt.Errorf("%w: minimum version %d must be at least 1", ErrRevocationReplay, minVersion)
	}
	if rl.Version < minVersion {
		return fmt.Errorf("%w: revocation list version %d is older than minimum %d", ErrRevocationReplay, rl.Version, minVersion)
	}
	return nil
}

func (rl RevocationList) CheckUpdate(prev RevocationList) error {
	if err := rl.Validate(); err != nil {
		return err
	}
	if err := prev.Validate(); err != nil {
		return err
	}
	if rl.Version < prev.Version {
		return fmt.Errorf("%w: revocation list version %d is older than previous %d", ErrRevocationReplay, rl.Version, prev.Version)
	}
	if rl.Version == prev.Version && !rl.Equal(prev) {
		return fmt.Errorf("%w: revocation list version %d conflicts with previously seen list", ErrRevocationReplay, rl.Version)
	}
	return nil
}

func (rl RevocationList) Equal(other RevocationList) bool {
	return rl.Schema == other.Schema &&
		rl.Version == other.Version &&
		rl.Expires == other.Expires &&
		slices.Equal(rl.Revoked, other.Revoked)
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

func (rl RevocationList) MinSequenceFor(installedDigest Digest, installedSequence int64) int64 {
	if entry, ok := rl.Lookup(installedDigest); ok {
		return entry.MinReplacementSequence
	}
	return installedSequence
}

func (r Revocation) AllowsReplacement(candidateSequence int64) bool {
	return r.MinReplacementSequence >= 1 && candidateSequence >= r.MinReplacementSequence
}
