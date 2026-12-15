package release_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/allodium-co/contract/release"
)

func TestValidManifestGoldensRoundTrip(t *testing.T) {
	files := []string{
		"testdata/valid_feature.json",
		"testdata/valid_patch.json",
		"testdata/valid_dev.json",
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			raw := mustReadFile(t, f)
			m, err := release.ParseManifestForUpdater(raw, 1)
			if err != nil {
				t.Fatalf("ParseManifestForUpdater(%s): %v", f, err)
			}
			assertJSONRoundTrip(t, f, raw, m)
		})
	}
}

func TestValidRevocationGoldensRoundTrip(t *testing.T) {
	files := []string{
		"testdata/valid_revocations.json",
		"testdata/valid_revocations_empty.json",
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			raw := mustReadFile(t, f)
			rl, err := release.ParseRevocationList(raw)
			if err != nil {
				t.Fatalf("ParseRevocationList(%s): %v", f, err)
			}
			assertJSONRoundTrip(t, f, raw, rl)
		})
	}
}

func TestValidTargetGoldenRoundTripAndUnwrap(t *testing.T) {
	rawTarget := mustReadFile(t, "testdata/valid_target.json")
	target, err := release.ParseTargetForUpdater(rawTarget, 1)
	if err != nil {
		t.Fatalf("ParseTargetForUpdater: %v", err)
	}
	assertJSONRoundTrip(t, "testdata/valid_target.json", rawTarget, target)

	rawManifest := mustReadFile(t, "testdata/valid_patch.json")
	m, err := target.Unwrap(rawManifest)
	if err != nil {
		t.Fatalf("Unwrap(valid_patch.json): %v", err)
	}
	if m.Version != "1.4.2" || m.Sequence != 37 {
		t.Fatalf("unwrapped manifest = (%q, %d), want (1.4.2, 37)", m.Version, m.Sequence)
	}
	if target.Digest() != release.DigestBytes(rawManifest) {
		t.Fatalf("target.Digest() = %q, want %q", target.Digest(), release.DigestBytes(rawManifest))
	}

	tampered := slices.Clone(rawManifest)
	tampered[len(tampered)-2] = ' '
	if _, err := target.Unwrap(tampered); !errors.Is(err, release.ErrTargetMismatch) {
		t.Fatalf("Unwrap(tampered) err = %v, want ErrTargetMismatch", err)
	}
}

func TestSignedStagingReleasesWithKindStillParse(t *testing.T) {
	var metadata struct {
		Signed struct {
			Targets map[string]map[string]any `json:"targets"`
		} `json:"signed"`
	}
	if err := json.Unmarshal(mustReadFile(t, "testdata/staging/targets.json"), &metadata); err != nil {
		t.Fatalf("decode staging targets metadata: %v", err)
	}
	if len(metadata.Signed.Targets) != 3 {
		t.Fatalf("staging targets = %d, want 3", len(metadata.Signed.Targets))
	}
	for path, signed := range metadata.Signed.Targets {
		t.Run(filepath.Base(path), func(t *testing.T) {
			custom, ok := signed["custom"].(map[string]any)
			if !ok || custom["kind"] != "feature" {
				t.Fatalf("staging target custom = %v, want kind feature", signed["custom"])
			}
			signed["path"] = path
			rawTarget, err := json.Marshal(signed)
			if err != nil {
				t.Fatalf("marshal staging target: %v", err)
			}
			target, err := release.ParseTargetForUpdater(rawTarget, 1)
			if err != nil {
				t.Fatalf("ParseTargetForUpdater: %v", err)
			}
			rawManifest := mustReadFile(t, filepath.Join("testdata/staging", filepath.Base(path)))
			m, err := target.Unwrap(rawManifest)
			if err != nil {
				t.Fatalf("Unwrap: %v", err)
			}
			if m.Kind != "feature" {
				t.Fatalf("kind = %q, want the signed value", m.Kind)
			}
			assertJSONRoundTrip(t, path, rawManifest, m)
		})
	}
}

func TestValidGoldensCoverAllEnums(t *testing.T) {
	seenChannels := map[release.Channel]bool{}
	seenDisruptions := map[release.Disruption]bool{}
	seenOrigins := map[release.ImageOrigin]bool{}
	seenStepKinds := map[release.StepKind]bool{}
	seenMigrationClasses := map[release.MigrationClass]bool{}
	seenRings := map[release.Ring]bool{}

	for _, f := range []string{
		"testdata/valid_feature.json",
		"testdata/valid_patch.json",
		"testdata/valid_dev.json",
	} {
		m, err := release.ParseManifest(mustReadFile(t, f))
		if err != nil {
			t.Fatalf("ParseManifest(%s): %v", f, err)
		}
		seenChannels[m.Channel] = true
		seenDisruptions[m.Disruption] = true
		for _, c := range m.Components {
			for _, img := range c.Images {
				seenOrigins[img.Origin] = true
			}
		}
		for _, s := range m.Steps {
			seenStepKinds[s.Kind] = true
		}
		for _, mig := range m.Migrations {
			seenMigrationClasses[mig.Class] = true
		}
		if m.Rollout != nil {
			for r := range m.Rollout.RingDelayHours {
				seenRings[r] = true
			}
		}
	}

	for _, ch := range release.AllChannels() {
		if !seenChannels[ch] {
			t.Errorf("valid goldens do not cover channel %q", ch)
		}
	}
	for _, d := range release.AllDisruptions() {
		if !seenDisruptions[d] {
			t.Errorf("valid goldens do not cover disruption %q", d)
		}
	}
	for _, o := range release.AllImageOrigins() {
		if !seenOrigins[o] {
			t.Errorf("valid goldens do not cover image origin %q", o)
		}
	}
	for _, s := range release.AllStepKinds() {
		if !seenStepKinds[s] {
			t.Errorf("valid goldens do not cover step kind %q", s)
		}
	}
	for _, c := range release.AllMigrationClasses() {
		if !seenMigrationClasses[c] {
			t.Errorf("valid goldens do not cover migration class %q", c)
		}
	}
	for _, r := range release.AllRings() {
		if !seenRings[r] {
			t.Errorf("valid goldens do not cover rollout ring %q", r)
		}
	}
}

func TestRejectionGoldens(t *testing.T) {
	type rejectCase struct {
		file      string
		parseKind string
		wantErr   error
	}

	cases := []rejectCase{
		{"reject_unknown_field.json", "manifest", release.ErrUnknownField},
		{"reject_nested_unknown_field.json", "manifest", release.ErrUnknownField},
		{"reject_duplicate_key.json", "manifest", release.ErrDuplicateKey},
		{"reject_nested_duplicate_key.json", "manifest", release.ErrDuplicateKey},
		{"reject_case_folded_key.json", "manifest", release.ErrUnknownField},
		{"reject_unicode_folded_key.json", "manifest", release.ErrUnknownField},
		{"reject_schema_unsupported.json", "manifest", release.ErrUnsupportedSchema},
		{"reject_schema_missing.json", "manifest", release.ErrUnsupportedSchema},
		{"reject_updater_too_old.json", "manifest_updater1_valid", release.ErrUpdaterTooOld},
		{"reject_updater_too_old_with_unknown_field.json", "manifest_updater1", release.ErrUpdaterTooOld},
		{"reject_updater_too_old_with_future_schema.json", "manifest_updater1", release.ErrUpdaterTooOld},
		{"reject_invalid_sequence.json", "manifest", release.ErrInvalidManifest},
		{"reject_invalid_version.json", "manifest", release.ErrInvalidManifest},
		{"reject_version_build_metadata.json", "manifest", release.ErrInvalidManifest},
		{"reject_invalid_channel.json", "manifest", release.ErrUnknownChannel},
		{"reject_invalid_disruption.json", "manifest", release.ErrUnknownDisruption},
		{"reject_invalid_source_commit.json", "manifest", release.ErrInvalidManifest},
		{"reject_image_tag_not_digest.json", "manifest", release.ErrInvalidManifest},
		{"reject_image_absolute_name.json", "manifest", release.ErrInvalidManifest},
		{"reject_image_invalid_origin.json", "manifest", release.ErrUnknownImageOrigin},
		{"reject_component_undeclared_module.json", "manifest", release.ErrInvalidManifest},
		{"reject_module_base_redeclared.json", "manifest", release.ErrInvalidManifest},
		{"reject_empty_components.json", "manifest", release.ErrInvalidManifest},
		{"reject_step_invalid_kind.json", "manifest", release.ErrUnknownStepKind},
		{"reject_step_missing_job.json", "manifest", release.ErrInvalidManifest},
		{"reject_step_unknown_component.json", "manifest", release.ErrInvalidManifest},
		{"reject_migration_invalid_class.json", "manifest", release.ErrUnknownMigrationClass},
		{"reject_migration_duplicate_id.json", "manifest", release.ErrInvalidManifest},
		{"reject_requires_upgrade_from_future.json", "manifest", release.ErrInvalidManifest},
		{"reject_requires_negative_crd.json", "manifest", release.ErrInvalidManifest},
		{"reject_requires_negative_config_schema.json", "manifest", release.ErrInvalidManifest},
		{"reject_rollout_invalid_ring.json", "manifest", release.ErrUnknownRing},
		{"reject_advisory_duplicate.json", "manifest", release.ErrInvalidManifest},

		{"reject_revocation_missing_version.json", "revocation", release.ErrInvalidRevocation},
		{"reject_revocation_missing_expires.json", "revocation", release.ErrInvalidRevocation},
		{"reject_revocation_bad_expires.json", "revocation", release.ErrInvalidRevocation},
		{"reject_revocation_missing_min_replacement_sequence.json", "revocation", release.ErrInvalidRevocation},
		{"reject_revocation_bad_digest.json", "revocation", release.ErrInvalidRevocation},
		{"reject_revocation_duplicate_digest.json", "revocation", release.ErrInvalidRevocation},
		{"reject_revocation_missing_reason.json", "revocation", release.ErrInvalidRevocation},
		{"reject_revocation_unknown_field.json", "revocation", release.ErrUnknownField},
		{"reject_revocation_duplicate_key.json", "revocation", release.ErrDuplicateKey},
		{"reject_revocation_case_folded_key.json", "revocation", release.ErrUnknownField},

		{"reject_target_bad_path.json", "target", release.ErrInvalidTarget},
		{"reject_target_missing_sha256.json", "target", release.ErrInvalidTarget},
		{"reject_target_missing_requires_updater.json", "target", release.ErrInvalidTarget},
		{"reject_target_updater_too_old_future_schema.json", "target_updater1", release.ErrUpdaterTooOld},
		{"reject_target_unknown_field.json", "target", release.ErrUnknownField},
		{"reject_target_custom_duplicate_key.json", "target", release.ErrDuplicateKey},
		{"reject_target_custom_unicode_folded_key.json", "target", release.ErrUnknownField},
	}

	listed := make(map[string]bool, len(cases))
	for _, tc := range cases {
		listed[tc.file] = true
		t.Run(tc.file, func(t *testing.T) {
			raw := mustReadFile(t, filepath.Join("testdata", tc.file))
			var err error
			switch tc.parseKind {
			case "manifest":
				_, err = release.ParseManifest(raw)
			case "manifest_updater1_valid":
				if _, okErr := release.ParseManifest(raw); okErr != nil {
					t.Fatalf("fixture %s must be schema-valid before updater version check, got: %v", tc.file, okErr)
				}
				_, err = release.ParseManifestForUpdater(raw, 1)
			case "manifest_updater1":
				_, err = release.ParseManifestForUpdater(raw, 1)
			case "revocation":
				_, err = release.ParseRevocationList(raw)
			case "target":
				_, err = release.ParseTarget(raw)
			case "target_updater1":
				_, err = release.ParseTargetForUpdater(raw, 1)
			default:
				t.Fatalf("unknown parseKind %q", tc.parseKind)
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want errors.Is(_, %v)", err, tc.wantErr)
			}
		})
	}

	onDisk, err := filepath.Glob("testdata/reject_*.json")
	if err != nil {
		t.Fatalf("glob reject goldens: %v", err)
	}
	for _, f := range onDisk {
		base := filepath.Base(f)
		if !listed[base] {
			t.Errorf("untested rejection golden %s in testdata/", base)
		}
	}
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return raw
}

func assertJSONRoundTrip(t *testing.T, name string, raw []byte, decoded any) {
	t.Helper()
	var old map[string]any
	if err := json.Unmarshal(raw, &old); err != nil {
		t.Fatalf("golden %s is not valid JSON: %v", name, err)
	}
	reencoded, err := json.Marshal(decoded)
	if err != nil {
		t.Fatalf("re-encode %s: %v", name, err)
	}
	var got map[string]any
	if err := json.Unmarshal(reencoded, &got); err != nil {
		t.Fatalf("re-encoded %s is not valid JSON: %v", name, err)
	}
	if diff := missingFrom(old, got, ""); diff != "" {
		t.Errorf("breaking release schema change: golden %s no longer round-trips:\n%s", name, diff)
	}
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
				return fmt.Sprintf("%s: key %q dropped", path, k)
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
