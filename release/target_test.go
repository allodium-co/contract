package release_test

import (
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"testing"
	"time"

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
	if target.Custom.RequiresUpdater != 1 {
		t.Fatalf("target.Custom.RequiresUpdater = %d, want 1", target.Custom.RequiresUpdater)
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

	if err := target.ValidateForUpdater(1); err != nil {
		t.Fatalf("ValidateForUpdater with sha512 and sigsum_proof: %v", err)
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
	parsedCustom, err := release.ParseTargetCustomForUpdater(customBytes, 1)
	if err != nil {
		t.Fatalf("ParseTargetCustomForUpdater: %v", err)
	}
	if parsedCustom != target.Custom {
		t.Fatalf("ParseTargetCustomForUpdater = %+v, want %+v", parsedCustom, target.Custom)
	}
}

func TestTargetCustomExtensibilityAndStrictCanonicalKeys(t *testing.T) {
	t.Run("unknown additive fields are accepted in TargetCustom", func(t *testing.T) {
		raw := []byte(`{"schema":1,"version":"1.4.2","sequence":37,"channel":"stable","kind":"security","requires_updater":1,"sigsum_proof":"releases/stable/1.4.2.json.proof","future_note":{"rollout":"canary"}}`)
		c, err := release.ParseTargetCustom(raw)
		if err != nil {
			t.Fatalf("ParseTargetCustom with additive field failed: %v", err)
		}
		if c.Version != "1.4.2" || c.RequiresUpdater != 1 {
			t.Fatalf("parsed custom = %+v", c)
		}
	})

	t.Run("old updater skips future schema target custom via requires_updater", func(t *testing.T) {
		raw := []byte(`{"schema":2,"version":"2.0.0","sequence":90,"channel":"stable","kind":"feature","requires_updater":2,"future_field":true}`)
		if _, err := release.ParseTargetCustomForUpdater(raw, 1); !errors.Is(err, release.ErrUpdaterTooOld) {
			t.Fatalf("ParseTargetCustomForUpdater(1) = %v, want ErrUpdaterTooOld", err)
		}
		if _, err := release.ParseTargetCustomForUpdater(raw, 2); !errors.Is(err, release.ErrUnsupportedSchema) {
			t.Fatalf("ParseTargetCustomForUpdater(2) = %v, want ErrUnsupportedSchema", err)
		}
	})

	t.Run("duplicate keys inside unknown additive object are rejected", func(t *testing.T) {
		raw := []byte(`{"schema":1,"version":"1.4.2","sequence":37,"channel":"stable","kind":"security","requires_updater":1,"future_note":{"a":1,"a":2}}`)
		if _, err := release.ParseTargetCustom(raw); !errors.Is(err, release.ErrDuplicateKey) {
			t.Fatalf("duplicate key in unknown nested object = %v, want ErrDuplicateKey", err)
		}
	})

	t.Run("case-folded and unicode-folded known keys in TargetCustom are rejected", func(t *testing.T) {
		caseFolded := []byte(`{"schema":1,"version":"1.4.2","SEQUENCE":37,"channel":"stable","kind":"security","requires_updater":1}`)
		if _, err := release.ParseTargetCustom(caseFolded); !errors.Is(err, release.ErrUnknownField) {
			t.Fatalf("case-folded key = %v, want ErrUnknownField", err)
		}
		unicodeFolded := []byte("{\"schema\":1,\"version\":\"1.4.2\",\"sequence\":37,\"channel\":\"stable\",\"\u212aind\":\"security\",\"requires_updater\":1}")
		if _, err := release.ParseTargetCustom(unicodeFolded); !errors.Is(err, release.ErrUnknownField) {
			t.Fatalf("unicode-folded key = %v, want ErrUnknownField", err)
		}
	})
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

	t.Run("custom requires_updater mismatch", func(t *testing.T) {
		bad := base
		bad.Custom.RequiresUpdater = 2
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

func TestRevocationListReplayFreshnessAndReplacementFloor(t *testing.T) {
	v1, err := release.ParseRevocationList(mustReadFile(t, "testdata/valid_revocations_empty.json"))
	if err != nil {
		t.Fatalf("ParseRevocationList(empty): %v", err)
	}
	v2, err := release.ParseRevocationList(mustReadFile(t, "testdata/valid_revocations.json"))
	if err != nil {
		t.Fatalf("ParseRevocationList(v2): %v", err)
	}

	if release.CompareRevocationLists(v1, v2) >= 0 {
		t.Fatalf("CompareRevocationLists(v1, v2) = %d, want < 0", release.CompareRevocationLists(v1, v2))
	}

	if err := v2.CheckUpdate(v1); err != nil {
		t.Fatalf("v2.CheckUpdate(v1) unexpected error: %v", err)
	}
	if err := v2.CheckUpdate(v2); err != nil {
		t.Fatalf("idempotent v2.CheckUpdate(v2) unexpected error: %v", err)
	}
	if err := v1.CheckUpdate(v2); !errors.Is(err, release.ErrRevocationReplay) {
		t.Fatalf("downgrade v1.CheckUpdate(v2) = %v, want ErrRevocationReplay", err)
	}

	v2Empty := v2
	v2Empty.Revoked = []release.Revocation{}
	if err := v2Empty.CheckUpdate(v2); !errors.Is(err, release.ErrRevocationReplay) {
		t.Fatalf("equivocating same-version empty list = %v, want ErrRevocationReplay", err)
	}

	if err := v2.CheckMinVersion(2); err != nil {
		t.Fatalf("v2.CheckMinVersion(2) unexpected error: %v", err)
	}
	if err := v2.CheckMinVersion(3); !errors.Is(err, release.ErrRevocationReplay) {
		t.Fatalf("v2.CheckMinVersion(3) = %v, want ErrRevocationReplay", err)
	}

	exp, err := v2.ExpiresAt()
	if err != nil {
		t.Fatalf("ExpiresAt: %v", err)
	}
	if err := v2.CheckFresh(exp.Add(-time.Second)); err != nil {
		t.Fatalf("CheckFresh before expiry unexpected error: %v", err)
	}
	if err := v2.CheckFresh(exp); !errors.Is(err, release.ErrRevocationExpired) {
		t.Fatalf("CheckFresh at exact expiry = %v, want ErrRevocationExpired", err)
	}
	if err := v2.CheckFresh(exp.Add(time.Second)); !errors.Is(err, release.ErrRevocationExpired) {
		t.Fatalf("CheckFresh after expiry = %v, want ErrRevocationExpired", err)
	}

	revokedDigest := release.Digest("sha256:9090909090909090909090909090909090909090909090909090909090909090")
	if !v2.IsRevoked(revokedDigest) {
		t.Fatal("expected digest to be revoked")
	}
	entry, ok := v2.Lookup(revokedDigest)
	if !ok || entry.Version != "1.4.1" || entry.Sequence != 36 || entry.MinReplacementSequence != 37 {
		t.Fatalf("Lookup = (%+v, %v), want version 1.4.1 seq 36 min_replacement 37", entry, ok)
	}
	if entry.AllowsReplacement(36) {
		t.Fatal("revoked entry must refuse rollback to sequence 36")
	}
	if !entry.AllowsReplacement(37) {
		t.Fatal("revoked entry must allow replacement at sequence 37")
	}
	if got := v2.MinSequenceFor(revokedDigest, 999); got != 37 {
		t.Fatalf("MinSequenceFor(revoked, 999) = %d, want 37", got)
	}

	cleanDigest := release.Digest("sha256:1111111111111111111111111111111111111111111111111111111111111111")
	if v2.IsRevoked(cleanDigest) {
		t.Fatal("expected unlisted digest not to be revoked")
	}
	if got := v2.MinSequenceFor(cleanDigest, 40); got != 40 {
		t.Fatalf("MinSequenceFor(clean, 40) = %d, want 40", got)
	}

	if _, err := release.ParseRevocationList([]byte(`{"schema":1,"version":1,"expires":"2027-01-12T00:00:00Z"}`)); !errors.Is(err, release.ErrInvalidRevocation) {
		t.Fatalf("missing revoked array err = %v, want ErrInvalidRevocation", err)
	}
	if _, err := release.ParseRevocationList([]byte(`{"schema":1,"version":1,"expires":"2027-01-12T00:00:00Z","revoked":[{"digest":"sha256:9090909090909090909090909090909090909090909090909090909090909090","min_replacement_sequence":2,"reason":"bad","revoked_at":"not-a-time"}]}`)); !errors.Is(err, release.ErrInvalidRevocation) {
		t.Fatalf("bad timestamp err = %v, want ErrInvalidRevocation", err)
	}
}
