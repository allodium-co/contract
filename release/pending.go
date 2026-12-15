package release

import "slices"

type Installed struct {
	fresh      bool
	migrations []Migration
}

func FreshInstall() Installed {
	return Installed{fresh: true}
}

func KnownInstall(m Manifest) Installed {
	return Installed{migrations: m.Migrations}
}

func UnknownInstall() Installed {
	return Installed{}
}

func (m Manifest) PendingMigrations(installed Installed) []Migration {
	if installed.fresh {
		return nil
	}
	var pending []Migration
	for _, mig := range m.Migrations {
		if !slices.ContainsFunc(installed.migrations, func(have Migration) bool { return have.ID == mig.ID }) {
			pending = append(pending, mig)
		}
	}
	return pending
}
