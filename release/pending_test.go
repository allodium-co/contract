package release_test

import (
	"slices"
	"testing"

	"github.com/allodium-co/contract/release"
)

func TestPendingMigrations(t *testing.T) {
	candidate := mustLoadFeatureManifest(t)
	all := []string{"querylog-0007", "querylog-0008", "polaris-0002"}

	installedWith := func(ids ...string) release.Installed {
		var m release.Manifest
		for _, id := range ids {
			m.Migrations = append(m.Migrations, release.Migration{ID: id})
		}
		return release.KnownInstall(m)
	}
	var zero release.Installed

	for _, tc := range []struct {
		name      string
		installed release.Installed
		want      []string
	}{
		{"fresh install has nothing pending", release.FreshInstall(), nil},
		{"unknown install has everything pending", release.UnknownInstall(), all},
		{"zero value reads as unknown, not fresh", zero, all},
		{"known install without migrations has everything pending", installedWith(), all},
		{"known install running the candidate has nothing pending", release.KnownInstall(candidate), nil},
		{"known install lacks some, in manifest order", installedWith("querylog-0008"), []string{"querylog-0007", "polaris-0002"}},
		{"migrations only the install has are not pending", installedWith("querylog-0006", "querylog-0007", "querylog-0008"), []string{"polaris-0002"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, mig := range candidate.PendingMigrations(tc.installed) {
				got = append(got, mig.ID)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("PendingMigrations = %v, want %v", got, tc.want)
			}
		})
	}
}
