package release_test

import (
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"testing"

	"github.com/allodium-co/contract/release"
)

func TestWrapAndUnwrapTarget(t *testing.T) {
	raw := mustReadFile(t, "testdata/valid_feature.json")
	target, err := release.WrapTarget(raw)
	if err != nil {
		t.Fatalf("WrapTarget: %v", err)
	}
	wantPath, err := release.TargetPath(release.ChannelBeta, "1.4.0")
	if err != nil {
		t.Fatalf("TargetPath: %v", err)
	}
	if target.Path != wantPath {
		t.Fatalf("target.Path = %q, want %q", target.Path, wantPath)
	}
	proofPath, err := release.SigsumProofPath(release.ChannelBeta, "1.4.0")
	if err != nil {
		t.Fatalf("SigsumProofPath: %v", err)
	}
	if proofPath != "releases/beta/1.4.0.json.proof" {
		t.Fatalf("SigsumProofPath = %q", proofPath)
	}
	target.Custom.SigsumProof = proofPath

	sum512 := sha512.Sum512(raw)
	target.Hashes[release.HashSHA512] = hex.EncodeToString(sum512[:])

	if err := target.Validate(); err != nil {
		t.Fatalf("Validate with sha512 and sigsum_proof: %v", err)
	}
	m, err := target.Unwrap(raw)
	if err != nil {
		t.Fatalf("Unwrap: %v", err)
	}
	if m.Sequence != 36 || m.Version != "1.4.0" {
		t.Fatalf("unwrapped = (%q, %d), want (1.4.0, 36)", m.Version, m.Sequence)
	}

	customBytes, err := json.Marshal(target.Custom)
	if err != nil {
		t.Fatalf("marshal custom: %v", err)
	}
	parsedCustom, err := release.ParseTargetCustom(customBytes)
	if err != nil {
		t.Fatalf("ParseTargetCustom: %v", err)
	}
	if parsedCustom != target.Custom {
		t.Fatalf("ParseTargetCustom = %+v, want %+v", parsedCustom, target.Custom)
	}
}

func TestTargetUnwrapMismatches(t *testing.T) {
	raw := mustReadFile(t, "testdata/valid_feature.json")
	base, err := release.WrapTarget(raw)
	if err != nil {
		t.Fatalf("WrapTarget: %v", err)
	}

	t.Run("length mismatch", func(t *testing.T) {
		bad := base
		bad.Length++
		if _, err := bad.Unwrap(raw); !errors.Is(err, release.ErrTargetMismatch) {
			t.Fatalf("Unwrap = %v, want ErrTargetMismatch", err)
		}
	})

	t.Run("sha256 mismatch", func(t *testing.T) {
		bad := base
		bad.Hashes = map[string]string{
			release.HashSHA256: "0000000000000000000000000000000000000000000000000000000000000000",
		}
		if _, err := bad.Unwrap(raw); !errors.Is(err, release.ErrTargetMismatch) {
			t.Fatalf("Unwrap = %v, want ErrTargetMismatch", err)
		}
	})

	t.Run("sha512 mismatch", func(t *testing.T) {
		bad := base
		bad.Hashes = map[string]string{
			release.HashSHA256: base.Hashes[release.HashSHA256],
			release.HashSHA512: "00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000",
		}
		if _, err := bad.Unwrap(raw); !errors.Is(err, release.ErrTargetMismatch) {
			t.Fatalf("Unwrap = %v, want ErrTargetMismatch", err)
		}
	})

	t.Run("custom sequence mismatch", func(t *testing.T) {
		bad := base
		bad.Custom.Sequence = 999
		if _, err := bad.Unwrap(raw); !errors.Is(err, release.ErrTargetMismatch) {
			t.Fatalf("Unwrap = %v, want ErrTargetMismatch", err)
		}
	})

	t.Run("bad sigsum proof path", func(t *testing.T) {
		bad := base
		bad.Custom.SigsumProof = "../escape.proof"
		if err := bad.Validate(); !errors.Is(err, release.ErrInvalidTarget) {
			t.Fatalf("Validate = %v, want ErrInvalidTarget", err)
		}
	})

	t.Run("unsupported hash algorithm", func(t *testing.T) {
		bad := base
		bad.Hashes = map[string]string{
			release.HashSHA256: base.Hashes[release.HashSHA256],
			"md5":              "0123456789abcdef0123456789abcdef",
		}
		if err := bad.Validate(); !errors.Is(err, release.ErrInvalidTarget) {
			t.Fatalf("Validate = %v, want ErrInvalidTarget", err)
		}
	})
}

func TestRevocationListLookup(t *testing.T) {
	rl, err := release.ParseRevocationList(mustReadFile(t, "testdata/valid_revocations.json"))
	if err != nil {
		t.Fatalf("ParseRevocationList: %v", err)
	}
	revokedDigest := release.Digest("sha256:9090909090909090909090909090909090909090909090909090909090909090")
	if !rl.IsRevoked(revokedDigest) {
		t.Fatal("expected digest to be revoked")
	}
	entry, ok := rl.Lookup(revokedDigest)
	if !ok || entry.Version != "1.4.1" || entry.Sequence != 36 {
		t.Fatalf("Lookup = (%+v, %v), want version 1.4.1 seq 36", entry, ok)
	}
	cleanDigest := release.Digest("sha256:1111111111111111111111111111111111111111111111111111111111111111")
	if rl.IsRevoked(cleanDigest) {
		t.Fatal("expected unlisted digest not to be revoked")
	}

	if _, err := release.ParseRevocationList([]byte(`{"schema":1}`)); !errors.Is(err, release.ErrInvalidRevocation) {
		t.Fatalf("missing revoked array err = %v, want ErrInvalidRevocation", err)
	}
	if _, err := release.ParseRevocationList([]byte(`{"schema":1,"revoked":[{"digest":"sha256:9090909090909090909090909090909090909090909090909090909090909090","reason":"bad","revoked_at":"not-a-time"}]}`)); !errors.Is(err, release.ErrInvalidRevocation) {
		t.Fatalf("bad timestamp err = %v, want ErrInvalidRevocation", err)
	}
}
