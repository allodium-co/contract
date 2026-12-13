package release_test

import (
	"errors"
	"testing"

	"github.com/allodium-co/contract/release"
)

func TestManifestOrderBySequence(t *testing.T) {
	a := release.Manifest{Version: "1.5.0", Sequence: 10}
	b := release.Manifest{Version: "1.4.2", Sequence: 11}
	c := release.Manifest{Version: "1.4.1", Sequence: 9}

	if release.Compare(a, b) >= 0 {
		t.Fatalf("Compare(seq 10, seq 11) = %d, want < 0", release.Compare(a, b))
	}
	if b.Compare(a) <= 0 {
		t.Fatalf("seq 11 Compare seq 10 = %d, want > 0", b.Compare(a))
	}
	aSameSeq := release.Manifest{Version: "1.5.1", Sequence: 10}
	if got := a.Compare(aSameSeq); got != 0 {
		t.Fatalf("a.Compare(same sequence) = %d, want 0", got)
	}

	list := []release.Manifest{b, a, c}
	release.SortBySequence(list)
	got := []int64{list[0].Sequence, list[1].Sequence, list[2].Sequence}
	want := []int64{9, 10, 11}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("SortBySequence sequences = %v, want %v", got, want)
		}
	}
}

func TestValidateForUpdater(t *testing.T) {
	m, err := release.ParseManifest(mustReadFile(t, "testdata/valid_feature.json"))
	if err != nil {
		t.Fatalf("ParseManifest: %v", err)
	}
	m.Requires.Updater = 2

	if err := m.ValidateForUpdater(2); err != nil {
		t.Fatalf("ValidateForUpdater(2) unexpected error: %v", err)
	}
	if err := m.ValidateForUpdater(3); err != nil {
		t.Fatalf("ValidateForUpdater(3) unexpected error: %v", err)
	}
	if err := m.ValidateForUpdater(1); !errors.Is(err, release.ErrUpdaterTooOld) {
		t.Fatalf("ValidateForUpdater(1) = %v, want ErrUpdaterTooOld", err)
	}
	if err := m.ValidateForUpdater(0); !errors.Is(err, release.ErrUpdaterTooOld) {
		t.Fatalf("ValidateForUpdater(0) = %v, want ErrUpdaterTooOld", err)
	}

	t.Run("old updater sees ErrUpdaterTooOld even on future schema with unknown fields", func(t *testing.T) {
		raw := mustReadFile(t, "testdata/reject_updater_too_old_with_future_schema.json")
		if _, err := release.ParseManifestForUpdater(raw, 1); !errors.Is(err, release.ErrUpdaterTooOld) {
			t.Fatalf("ParseManifestForUpdater = %v, want ErrUpdaterTooOld", err)
		}
		if _, err := release.ParseManifestForUpdater(raw, 2); !errors.Is(err, release.ErrUnknownField) {
			t.Fatalf("ParseManifestForUpdater(2) = %v, want ErrUnknownField", err)
		}
	})

	t.Run("prelude still rejects duplicate keys and folded updater key", func(t *testing.T) {
		dup := []byte(`{"schema":1,"requires":{"updater":1,"updater":2}}`)
		if _, err := release.ParseManifestForUpdater(dup, 1); !errors.Is(err, release.ErrDuplicateKey) {
			t.Fatalf("duplicate updater err = %v, want ErrDuplicateKey", err)
		}
		folded := []byte(`{"schema":1,"requires":{"UPDATER":2}}`)
		if _, err := release.ParseManifestForUpdater(folded, 1); !errors.Is(err, release.ErrUnknownField) {
			t.Fatalf("folded UPDATER err = %v, want ErrUnknownField", err)
		}
	})
}

func TestCheckSecurityAgainst(t *testing.T) {
	base := mustLoadManifest(t, "testdata/valid_security.json")
	prev := base
	prev.Version = "1.4.1"
	prev.Sequence = 36
	prev.Requires.UpgradeFromSequence = 30

	if err := base.CheckSecurityAgainst(prev); err != nil {
		t.Fatalf("valid security patch failed: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(m *release.Manifest)
	}{
		{
			name: "different channel",
			mutate: func(m *release.Manifest) {
				m.Channel = release.ChannelBeta
			},
		},
		{
			name: "equal sequence",
			mutate: func(m *release.Manifest) {
				m.Sequence = prev.Sequence
			},
		},
		{
			name: "lower sequence",
			mutate: func(m *release.Manifest) {
				m.Sequence = prev.Sequence - 1
			},
		},
		{
			name: "different minor",
			mutate: func(m *release.Manifest) {
				m.Version = "1.5.1"
			},
		},
		{
			name: "same patch version",
			mutate: func(m *release.Manifest) {
				m.Version = "1.4.1"
			},
		},
		{
			name: "raises updater",
			mutate: func(m *release.Manifest) {
				m.Requires.Updater = prev.Requires.Updater + 1
			},
		},
		{
			name: "raises crd_revision",
			mutate: func(m *release.Manifest) {
				m.Requires.CRDRevision = prev.Requires.CRDRevision + 1
			},
		},
		{
			name: "raises config_schema",
			mutate: func(m *release.Manifest) {
				m.Requires.ConfigSchema = prev.Requires.ConfigSchema + 1
			},
		},
		{
			name: "raises upgrade_from_sequence",
			mutate: func(m *release.Manifest) {
				m.Requires.UpgradeFromSequence = prev.Requires.UpgradeFromSequence + 1
			},
		},
		{
			name: "raises module",
			mutate: func(m *release.Manifest) {
				m.Requires.Module = "1.2.1"
			},
		},
		{
			name: "raises kubernetes",
			mutate: func(m *release.Manifest) {
				m.Requires.Kubernetes = "1.31"
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			next := base
			tc.mutate(&next)
			if err := next.CheckSecurityAgainst(prev); !errors.Is(err, release.ErrInvalidSecurityRelease) {
				t.Fatalf("CheckSecurityAgainst = %v, want ErrInvalidSecurityRelease", err)
			}
		})
	}

	t.Run("adds module requirement where previous had none", func(t *testing.T) {
		prevNoMod := prev
		prevNoMod.Requires.Module = ""
		if err := base.CheckSecurityAgainst(prevNoMod); !errors.Is(err, release.ErrInvalidSecurityRelease) {
			t.Fatalf("CheckSecurityAgainst = %v, want ErrInvalidSecurityRelease", err)
		}
	})

	t.Run("adds kubernetes requirement where previous had none", func(t *testing.T) {
		prevNoKube := prev
		prevNoKube.Requires.Kubernetes = ""
		if err := base.CheckSecurityAgainst(prevNoKube); !errors.Is(err, release.ErrInvalidSecurityRelease) {
			t.Fatalf("CheckSecurityAgainst = %v, want ErrInvalidSecurityRelease", err)
		}
	})

	t.Run("feature release is allowed to raise requires", func(t *testing.T) {
		feat := mustLoadManifest(t, "testdata/valid_feature.json")
		feat.Requires.Updater = 2
		if err := feat.CheckSecurityAgainst(prev); err != nil {
			t.Fatalf("feature CheckSecurityAgainst unexpected error: %v", err)
		}
	})
}

func TestBuildMetadataForbiddenEverywhere(t *testing.T) {
	base := mustLoadManifest(t, "testdata/valid_feature.json")

	t.Run("manifest version", func(t *testing.T) {
		m := base
		m.Version = "1.4.0+a"
		if err := m.Validate(); !errors.Is(err, release.ErrInvalidManifest) {
			t.Fatalf("err = %v, want ErrInvalidManifest", err)
		}
	})

	t.Run("requires.module", func(t *testing.T) {
		m := base
		m.Requires.Module = "1.2.0+meta"
		if err := m.Validate(); !errors.Is(err, release.ErrInvalidManifest) {
			t.Fatalf("err = %v, want ErrInvalidManifest", err)
		}
	})

	t.Run("chart.version", func(t *testing.T) {
		m := base
		ch := *m.Components[0].Chart
		ch.Version = "1.4.0+meta"
		comps := append([]release.Component{}, m.Components...)
		comps[0].Chart = &ch
		m.Components = comps
		if err := m.Validate(); !errors.Is(err, release.ErrInvalidManifest) {
			t.Fatalf("err = %v, want ErrInvalidManifest", err)
		}
	})

	t.Run("migration.requires_from_version", func(t *testing.T) {
		m := base
		migs := append([]release.Migration{}, m.Migrations...)
		migs[1].RequiresFromVersion = "1.3.0+meta"
		m.Migrations = migs
		if err := m.Validate(); !errors.Is(err, release.ErrInvalidManifest) {
			t.Fatalf("err = %v, want ErrInvalidManifest", err)
		}
	})
}

func TestComponentsAndImagesByModule(t *testing.T) {
	m := mustLoadManifest(t, "testdata/valid_feature.json")

	baseComps := m.ComponentsByModule(release.ModuleBase)
	if len(baseComps) != 3 {
		t.Fatalf("len(ComponentsByModule(base)) = %d, want 3", len(baseComps))
	}
	baseImgs := m.ImagesByModule(release.ModuleBase)
	if len(baseImgs) != 5 {
		t.Fatalf("len(ImagesByModule(base)) = %d, want 5", len(baseImgs))
	}

	sparkComps := m.ComponentsByModule("spark")
	if len(sparkComps) != 1 || sparkComps[0].Name != "spark" {
		t.Fatalf("ComponentsByModule(spark) = %+v, want [spark]", sparkComps)
	}
	sparkImgs := m.ImagesByModule("spark")
	if len(sparkImgs) != 1 || sparkImgs[0].Name != "spark-connect" {
		t.Fatalf("ImagesByModule(spark) = %+v, want [spark-connect]", sparkImgs)
	}

	if got := m.ImagesByModule("missing"); len(got) != 0 {
		t.Fatalf("ImagesByModule(missing) = %+v, want empty", got)
	}
}

func TestStrictJSONEdgeCases(t *testing.T) {
	rawValid := mustReadFile(t, "testdata/valid_dev.json")

	for _, tc := range []struct {
		name  string
		input []byte
	}{
		{"empty", []byte("")},
		{"null", []byte("null")},
		{"array", []byte("[]")},
		{"trailing garbage", append(append([]byte{}, rawValid...), []byte("{}")...)},
		{"malformed", []byte("{broken")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := release.ParseManifest(tc.input); !errors.Is(err, release.ErrInvalidJSON) {
				t.Fatalf("ParseManifest(%s) = %v, want ErrInvalidJSON", tc.name, err)
			}
		})
	}

	t.Run("duplicate map key in rollout", func(t *testing.T) {
		raw := []byte(`{"schema":1,"version":"1.4.0","sequence":1,"channel":"dev","kind":"feature","source":{"repo":"allodium-co/dataplane","tag":"v1.4.0","commit":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},"requires":{"updater":1},"components":[{"name":"compute","module":"base","namespace":"compute","images":[{"name":"allodium-agent","digest":"sha256:abababababababababababababababababababababababababababababababab","origin":"first-party"}]}],"rollout":{"ring_delay_hours":{"early":0,"early":48}}}`)
		if _, err := release.ParseManifest(raw); !errors.Is(err, release.ErrDuplicateKey) {
			t.Fatalf("duplicate map key err = %v, want ErrDuplicateKey", err)
		}
	})
}

func TestDigestHelpers(t *testing.T) {
	d := release.DigestBytes([]byte("hello"))
	if !d.Valid() {
		t.Fatalf("DigestBytes produced invalid digest %q", d)
	}
	parsed, err := release.ParseDigest(d.String())
	if err != nil || parsed != d {
		t.Fatalf("ParseDigest(%q) = (%q, %v)", d, parsed, err)
	}
	if len(d.Hex()) != 64 {
		t.Fatalf("len(Hex()) = %d, want 64", len(d.Hex()))
	}
	if _, err := release.ParseDigest("sha256:ABCDEF"); err == nil {
		t.Fatal("ParseDigest accepted uppercase short hex")
	}
	if release.Digest("not-a-digest").Hex() != "" {
		t.Fatal("invalid Digest.Hex() should return empty")
	}
}

func TestEnumRoundTripAndRejection(t *testing.T) {
	for _, c := range release.AllChannels() {
		if got, err := release.ParseChannel(c.String()); err != nil || got != c {
			t.Errorf("ParseChannel(%q) = (%q, %v)", c, got, err)
		}
	}
	if _, err := release.ParseChannel("alpha"); !errors.Is(err, release.ErrUnknownChannel) {
		t.Errorf("ParseChannel(alpha) = %v, want ErrUnknownChannel", err)
	}

	for _, k := range release.AllKinds() {
		if got, err := release.ParseKind(k.String()); err != nil || got != k {
			t.Errorf("ParseKind(%q) = (%q, %v)", k, got, err)
		}
	}
	if _, err := release.ParseKind("hotfix"); !errors.Is(err, release.ErrUnknownKind) {
		t.Errorf("ParseKind(hotfix) = %v, want ErrUnknownKind", err)
	}

	for _, d := range release.AllDisruptions() {
		if got, err := release.ParseDisruption(d.String()); err != nil || got != d {
			t.Errorf("ParseDisruption(%q) = (%q, %v)", d, got, err)
		}
	}
	if _, err := release.ParseDisruption("full"); !errors.Is(err, release.ErrUnknownDisruption) {
		t.Errorf("ParseDisruption(full) = %v, want ErrUnknownDisruption", err)
	}

	for _, o := range release.AllImageOrigins() {
		if got, err := release.ParseImageOrigin(o.String()); err != nil || got != o {
			t.Errorf("ParseImageOrigin(%q) = (%q, %v)", o, got, err)
		}
	}
	if _, err := release.ParseImageOrigin("mirror"); !errors.Is(err, release.ErrUnknownImageOrigin) {
		t.Errorf("ParseImageOrigin(mirror) = %v, want ErrUnknownImageOrigin", err)
	}

	for _, s := range release.AllStepKinds() {
		if got, err := release.ParseStepKind(s.String()); err != nil || got != s {
			t.Errorf("ParseStepKind(%q) = (%q, %v)", s, got, err)
		}
	}
	if _, err := release.ParseStepKind("helm"); !errors.Is(err, release.ErrUnknownStepKind) {
		t.Errorf("ParseStepKind(helm) = %v, want ErrUnknownStepKind", err)
	}

	for _, c := range release.AllMigrationClasses() {
		if got, err := release.ParseMigrationClass(c.String()); err != nil || got != c {
			t.Errorf("ParseMigrationClass(%q) = (%q, %v)", c, got, err)
		}
	}
	if _, err := release.ParseMigrationClass("drop"); !errors.Is(err, release.ErrUnknownMigrationClass) {
		t.Errorf("ParseMigrationClass(drop) = %v, want ErrUnknownMigrationClass", err)
	}

	for _, r := range release.AllRings() {
		if got, err := release.ParseRing(r.String()); err != nil || got != r {
			t.Errorf("ParseRing(%q) = (%q, %v)", r, got, err)
		}
	}
	if _, err := release.ParseRing("canary"); !errors.Is(err, release.ErrUnknownRing) {
		t.Errorf("ParseRing(canary) = %v, want ErrUnknownRing", err)
	}
}

func mustLoadManifest(t *testing.T, path string) release.Manifest {
	t.Helper()
	m, err := release.ParseManifest(mustReadFile(t, path))
	if err != nil {
		t.Fatalf("ParseManifest(%s): %v", path, err)
	}
	return m
}
