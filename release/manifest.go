package release

import (
	"cmp"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const (
	CurrentSchemaVersion = 1
	ModuleBase           = "base"
)

var (
	identPattern       = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	migrationIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)
	entitlementPattern = regexp.MustCompile(`^[a-z][a-z0-9._-]*$`)
	sourceRepoPattern  = regexp.MustCompile(`^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$`)
	commitHexPattern   = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	ociSegmentPattern  = regexp.MustCompile(`^[a-z0-9]+([._-][a-z0-9]+)*$`)
)

type Manifest struct {
	Schema     int               `json:"schema"`
	Version    string            `json:"version"`
	Sequence   int64             `json:"sequence"`
	Channel    Channel           `json:"channel"`
	Kind       Kind              `json:"kind"`
	Disruption Disruption        `json:"disruption,omitempty"`
	Advisories []string          `json:"advisories,omitempty"`
	Summary    string            `json:"summary,omitempty"`
	Source     Source            `json:"source"`
	Requires   Requirements      `json:"requires"`
	Components []Component       `json:"components"`
	Modules    map[string]Module `json:"modules,omitempty"`
	Steps      []Step            `json:"steps,omitempty"`
	Migrations []Migration       `json:"migrations,omitempty"`
	Rollout    *Rollout          `json:"rollout,omitempty"`
}

type Source struct {
	Repo   string `json:"repo"`
	Tag    string `json:"tag"`
	Commit string `json:"commit"`
}

type Requirements struct {
	Updater             int    `json:"updater"`
	Module              string `json:"module,omitempty"`
	CRDRevision         int    `json:"crd_revision,omitempty"`
	ConfigSchema        int    `json:"config_schema,omitempty"`
	Kubernetes          string `json:"kubernetes,omitempty"`
	UpgradeFromSequence int64  `json:"upgrade_from_sequence,omitempty"`
}

type Module struct {
	Entitlement string `json:"entitlement,omitempty"`
}

type Component struct {
	Name      string  `json:"name"`
	Module    string  `json:"module"`
	Namespace string  `json:"namespace"`
	Chart     *Chart  `json:"chart,omitempty"`
	Images    []Image `json:"images,omitempty"`
}

type Chart struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Digest  Digest `json:"digest"`
}

type Image struct {
	Name       string      `json:"name"`
	Digest     Digest      `json:"digest"`
	Origin     ImageOrigin `json:"origin"`
	Upstream   string      `json:"upstream,omitempty"`
	SBOM       Digest      `json:"sbom,omitempty"`
	Provenance Digest      `json:"provenance,omitempty"`
}

type Step struct {
	Name           string   `json:"name"`
	Kind           StepKind `json:"kind"`
	Component      string   `json:"component"`
	Job            string   `json:"job,omitempty"`
	TimeoutSeconds int      `json:"timeout_seconds,omitempty"`
}

type Migration struct {
	ID                  string         `json:"id"`
	Component           string         `json:"component"`
	Database            string         `json:"database,omitempty"`
	Job                 string         `json:"job"`
	Class               MigrationClass `json:"class"`
	RequiresFromVersion string         `json:"requires_from_version,omitempty"`
}

type Rollout struct {
	RingDelayHours map[Ring]int `json:"ring_delay_hours,omitempty"`
}

type manifestPrelude struct {
	Schema   int                 `json:"schema"`
	Requires *manifestReqPrelude `json:"requires"`
}

type manifestReqPrelude struct {
	Updater int `json:"updater"`
}

func allowPreludeUnknown(reflect.Type) bool {
	return true
}

func ParseManifest(raw []byte) (Manifest, error) {
	var m Manifest
	if err := decodeStrict(raw, &m); err != nil {
		return Manifest{}, err
	}
	if err := m.Validate(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func ParseManifestForUpdater(raw []byte, runningUpdater int) (Manifest, error) {
	if runningUpdater < 1 {
		return Manifest{}, fmt.Errorf("%w: running updater version %d must be at least 1", ErrUpdaterTooOld, runningUpdater)
	}
	var prelude manifestPrelude
	if err := decodeChecked(raw, &prelude, allowPreludeUnknown); err != nil {
		return Manifest{}, err
	}
	if prelude.Requires != nil && prelude.Requires.Updater > runningUpdater {
		return Manifest{}, fmt.Errorf("%w: manifest requires updater %d, running %d", ErrUpdaterTooOld, prelude.Requires.Updater, runningUpdater)
	}
	m, err := ParseManifest(raw)
	if err != nil {
		return Manifest{}, err
	}
	if err := m.ValidateForUpdater(runningUpdater); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func Compare(a, b Manifest) int {
	return cmp.Compare(a.Sequence, b.Sequence)
}

func (m Manifest) Compare(other Manifest) int {
	return Compare(m, other)
}

func SortBySequence(manifests []Manifest) {
	slices.SortStableFunc(manifests, Compare)
}

func (m Manifest) ComponentsByModule(module string) []Component {
	var out []Component
	for _, c := range m.Components {
		if c.Module == module {
			out = append(out, c)
		}
	}
	return out
}

func (m Manifest) ImagesByModule(module string) []Image {
	var out []Image
	for _, c := range m.Components {
		if c.Module == module {
			out = append(out, c.Images...)
		}
	}
	return out
}

func (m Manifest) ValidateForUpdater(runningUpdater int) error {
	if runningUpdater < 1 {
		return fmt.Errorf("%w: running updater version %d must be at least 1", ErrUpdaterTooOld, runningUpdater)
	}
	if m.Requires.Updater > runningUpdater {
		return fmt.Errorf("%w: manifest requires updater %d, running %d", ErrUpdaterTooOld, m.Requires.Updater, runningUpdater)
	}
	if err := m.Validate(); err != nil {
		return err
	}
	return nil
}

func (m Manifest) Validate() error {
	if m.Schema != CurrentSchemaVersion {
		return fmt.Errorf("%w: got %d, supported %d", ErrUnsupportedSchema, m.Schema, CurrentSchemaVersion)
	}
	ver, err := parseSemVer(m.Version)
	if err != nil {
		return fmt.Errorf("%w: version: %w", ErrInvalidManifest, err)
	}
	if m.Sequence < 1 {
		return fmt.Errorf("%w: sequence must be at least 1, got %d", ErrInvalidManifest, m.Sequence)
	}
	if _, err := ParseChannel(string(m.Channel)); err != nil {
		return fmt.Errorf("%w: channel: %w", ErrInvalidManifest, err)
	}
	if _, err := ParseKind(string(m.Kind)); err != nil {
		return fmt.Errorf("%w: kind: %w", ErrInvalidManifest, err)
	}
	if m.Disruption != "" {
		if _, err := ParseDisruption(string(m.Disruption)); err != nil {
			return fmt.Errorf("%w: disruption: %w", ErrInvalidManifest, err)
		}
	}
	if err := validateAdvisories(m.Advisories); err != nil {
		return err
	}
	if err := validateSource(m.Source); err != nil {
		return err
	}
	if err := validateRequirements(m.Requires, m.Sequence); err != nil {
		return err
	}
	if err := validateModules(m.Modules); err != nil {
		return err
	}
	componentNames, err := validateComponents(m.Components, m.Modules)
	if err != nil {
		return err
	}
	if err := validateSteps(m.Steps, componentNames); err != nil {
		return err
	}
	if err := validateMigrations(m.Migrations, componentNames); err != nil {
		return err
	}
	if m.Rollout != nil {
		if err := validateRollout(*m.Rollout); err != nil {
			return err
		}
	}
	if m.Kind == KindSecurity {
		if ver.Patch == 0 || ver.Prerelease != "" {
			return fmt.Errorf("%w: security release %q must be a non-prerelease patch version", ErrInvalidSecurityRelease, m.Version)
		}
		if len(m.Migrations) > 0 {
			return fmt.Errorf("%w: security release %q must not declare migrations", ErrInvalidSecurityRelease, m.Version)
		}
		for _, s := range m.Steps {
			if s.Kind == StepJob {
				return fmt.Errorf("%w: security release %q must not declare job step %q", ErrInvalidSecurityRelease, m.Version, s.Name)
			}
		}
	}
	return nil
}

func (m Manifest) CheckSecurityAgainst(prev Manifest) error {
	if err := m.Validate(); err != nil {
		return err
	}
	if err := prev.Validate(); err != nil {
		return err
	}
	if m.Kind != KindSecurity {
		return nil
	}
	if m.Channel != prev.Channel {
		return fmt.Errorf("%w: security release channel %q differs from previous channel %q", ErrInvalidSecurityRelease, m.Channel, prev.Channel)
	}
	if m.Sequence <= prev.Sequence {
		return fmt.Errorf("%w: security release sequence %d must be strictly greater than previous sequence %d", ErrInvalidSecurityRelease, m.Sequence, prev.Sequence)
	}
	nextVer, err := parseSemVer(m.Version)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSecurityRelease, err)
	}
	prevVer, err := parseSemVer(prev.Version)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSecurityRelease, err)
	}
	if nextVer.Major != prevVer.Major || nextVer.Minor != prevVer.Minor || nextVer.Patch <= prevVer.Patch {
		return fmt.Errorf("%w: security release %q is not a newer patch of %q", ErrInvalidSecurityRelease, m.Version, prev.Version)
	}
	if m.Requires.Updater > prev.Requires.Updater {
		return fmt.Errorf("%w: security release raises requires.updater from %d to %d", ErrInvalidSecurityRelease, prev.Requires.Updater, m.Requires.Updater)
	}
	if m.Requires.CRDRevision > prev.Requires.CRDRevision {
		return fmt.Errorf("%w: security release raises requires.crd_revision from %d to %d", ErrInvalidSecurityRelease, prev.Requires.CRDRevision, m.Requires.CRDRevision)
	}
	if m.Requires.ConfigSchema > prev.Requires.ConfigSchema {
		return fmt.Errorf("%w: security release raises requires.config_schema from %d to %d", ErrInvalidSecurityRelease, prev.Requires.ConfigSchema, m.Requires.ConfigSchema)
	}
	if m.Requires.UpgradeFromSequence > prev.Requires.UpgradeFromSequence {
		return fmt.Errorf("%w: security release raises requires.upgrade_from_sequence from %d to %d", ErrInvalidSecurityRelease, prev.Requires.UpgradeFromSequence, m.Requires.UpgradeFromSequence)
	}
	if m.Requires.Module != "" {
		if prev.Requires.Module == "" {
			return fmt.Errorf("%w: security release adds requires.module %q", ErrInvalidSecurityRelease, m.Requires.Module)
		}
		nextMod, err := parseSemVer(m.Requires.Module)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidSecurityRelease, err)
		}
		prevMod, err := parseSemVer(prev.Requires.Module)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidSecurityRelease, err)
		}
		if compareSemVer(nextMod, prevMod) > 0 {
			return fmt.Errorf("%w: security release raises requires.module from %q to %q", ErrInvalidSecurityRelease, prev.Requires.Module, m.Requires.Module)
		}
	}
	if m.Requires.Kubernetes != "" {
		if prev.Requires.Kubernetes == "" {
			return fmt.Errorf("%w: security release adds requires.kubernetes %q", ErrInvalidSecurityRelease, m.Requires.Kubernetes)
		}
		nextKube, err := parseKubeVersion(m.Requires.Kubernetes)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidSecurityRelease, err)
		}
		prevKube, err := parseKubeVersion(prev.Requires.Kubernetes)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidSecurityRelease, err)
		}
		if compareKubeVersion(nextKube, prevKube) > 0 {
			return fmt.Errorf("%w: security release raises requires.kubernetes from %q to %q", ErrInvalidSecurityRelease, prev.Requires.Kubernetes, m.Requires.Kubernetes)
		}
	}
	return nil
}

func validateAdvisories(advisories []string) error {
	seen := make(map[string]struct{}, len(advisories))
	for _, a := range advisories {
		if !isNonEmptyToken(a) {
			return fmt.Errorf("%w: advisory %q must be non-empty without whitespace", ErrInvalidManifest, a)
		}
		if _, dup := seen[a]; dup {
			return fmt.Errorf("%w: duplicate advisory %q", ErrInvalidManifest, a)
		}
		seen[a] = struct{}{}
	}
	return nil
}

func validateSource(s Source) error {
	if !sourceRepoPattern.MatchString(s.Repo) {
		return fmt.Errorf("%w: source.repo %q must be owner/name", ErrInvalidManifest, s.Repo)
	}
	if !isNonEmptyToken(s.Tag) {
		return fmt.Errorf("%w: source.tag %q must be non-empty without whitespace", ErrInvalidManifest, s.Tag)
	}
	if !commitHexPattern.MatchString(s.Commit) {
		return fmt.Errorf("%w: source.commit %q must be a 40- or 64-character lowercase hex commit hash", ErrInvalidManifest, s.Commit)
	}
	return nil
}

func validateRequirements(r Requirements, seq int64) error {
	if r.Updater < 1 {
		return fmt.Errorf("%w: requires.updater must be at least 1, got %d", ErrInvalidManifest, r.Updater)
	}
	if r.Module != "" {
		if _, err := parseSemVer(r.Module); err != nil {
			return fmt.Errorf("%w: requires.module: %w", ErrInvalidManifest, err)
		}
	}
	if r.CRDRevision < 0 {
		return fmt.Errorf("%w: requires.crd_revision must be non-negative, got %d", ErrInvalidManifest, r.CRDRevision)
	}
	if r.ConfigSchema < 0 {
		return fmt.Errorf("%w: requires.config_schema must be non-negative, got %d", ErrInvalidManifest, r.ConfigSchema)
	}
	if r.Kubernetes != "" {
		if _, err := parseKubeVersion(r.Kubernetes); err != nil {
			return fmt.Errorf("%w: requires.kubernetes: %w", ErrInvalidManifest, err)
		}
	}
	if r.UpgradeFromSequence < 0 {
		return fmt.Errorf("%w: requires.upgrade_from_sequence must be non-negative, got %d", ErrInvalidManifest, r.UpgradeFromSequence)
	}
	if r.UpgradeFromSequence >= seq {
		return fmt.Errorf("%w: requires.upgrade_from_sequence (%d) must be less than sequence (%d)", ErrInvalidManifest, r.UpgradeFromSequence, seq)
	}
	return nil
}

func validateModules(modules map[string]Module) error {
	for name, mod := range modules {
		if name == ModuleBase {
			return fmt.Errorf("%w: modules must not declare reserved module %q", ErrInvalidManifest, ModuleBase)
		}
		if !identPattern.MatchString(name) {
			return fmt.Errorf("%w: invalid module name %q", ErrInvalidManifest, name)
		}
		if mod.Entitlement != "" && !entitlementPattern.MatchString(mod.Entitlement) {
			return fmt.Errorf("%w: module %q has invalid entitlement %q", ErrInvalidManifest, name, mod.Entitlement)
		}
	}
	return nil
}

func validateComponents(components []Component, modules map[string]Module) (map[string]struct{}, error) {
	if len(components) == 0 {
		return nil, fmt.Errorf("%w: at least one component is required", ErrInvalidManifest)
	}
	names := make(map[string]struct{}, len(components))
	for _, c := range components {
		if !identPattern.MatchString(c.Name) {
			return nil, fmt.Errorf("%w: invalid component name %q", ErrInvalidManifest, c.Name)
		}
		if _, dup := names[c.Name]; dup {
			return nil, fmt.Errorf("%w: duplicate component %q", ErrInvalidManifest, c.Name)
		}
		names[c.Name] = struct{}{}
		if c.Module != ModuleBase {
			if _, declared := modules[c.Module]; !declared {
				return nil, fmt.Errorf("%w: component %q references undeclared module %q", ErrInvalidManifest, c.Name, c.Module)
			}
		}
		if !identPattern.MatchString(c.Namespace) {
			return nil, fmt.Errorf("%w: component %q has invalid namespace %q", ErrInvalidManifest, c.Name, c.Namespace)
		}
		if c.Chart == nil && len(c.Images) == 0 {
			return nil, fmt.Errorf("%w: component %q must declare a chart or at least one image", ErrInvalidManifest, c.Name)
		}
		if c.Chart != nil {
			if err := validateChart(c.Name, *c.Chart); err != nil {
				return nil, err
			}
		}
		seenImages := make(map[string]struct{}, len(c.Images))
		for _, img := range c.Images {
			if err := validateImage(c.Name, img); err != nil {
				return nil, err
			}
			if _, dup := seenImages[img.Name]; dup {
				return nil, fmt.Errorf("%w: component %q has duplicate image %q", ErrInvalidManifest, c.Name, img.Name)
			}
			seenImages[img.Name] = struct{}{}
		}
	}
	return names, nil
}

func validateChart(component string, ch Chart) error {
	if !isRelativeOCIName(ch.Name) {
		return fmt.Errorf("%w: component %q chart.name %q must be a relative OCI name", ErrInvalidManifest, component, ch.Name)
	}
	if _, err := parseSemVer(ch.Version); err != nil {
		return fmt.Errorf("%w: component %q chart.version: %w", ErrInvalidManifest, component, err)
	}
	if !ch.Digest.Valid() {
		return fmt.Errorf("%w: component %q chart.digest %q must be sha256:<64 lowercase hex>", ErrInvalidManifest, component, ch.Digest)
	}
	return nil
}

func validateImage(component string, img Image) error {
	if !isRelativeOCIName(img.Name) {
		return fmt.Errorf("%w: component %q image.name %q must be a relative image name without registry, tag, or digest", ErrInvalidManifest, component, img.Name)
	}
	if !img.Digest.Valid() {
		return fmt.Errorf("%w: component %q image %q digest %q must be sha256:<64 lowercase hex>", ErrInvalidManifest, component, img.Name, img.Digest)
	}
	if _, err := ParseImageOrigin(string(img.Origin)); err != nil {
		return fmt.Errorf("%w: component %q image %q origin: %w", ErrInvalidManifest, component, img.Name, err)
	}
	if img.Upstream != "" && !isNonEmptyToken(img.Upstream) {
		return fmt.Errorf("%w: component %q image %q upstream %q must not contain whitespace", ErrInvalidManifest, component, img.Name, img.Upstream)
	}
	if img.SBOM != "" && !img.SBOM.Valid() {
		return fmt.Errorf("%w: component %q image %q sbom %q must be sha256:<64 lowercase hex>", ErrInvalidManifest, component, img.Name, img.SBOM)
	}
	if img.Provenance != "" && !img.Provenance.Valid() {
		return fmt.Errorf("%w: component %q image %q provenance %q must be sha256:<64 lowercase hex>", ErrInvalidManifest, component, img.Name, img.Provenance)
	}
	return nil
}

func validateSteps(steps []Step, components map[string]struct{}) error {
	seen := make(map[string]struct{}, len(steps))
	for _, s := range steps {
		if !identPattern.MatchString(s.Name) {
			return fmt.Errorf("%w: invalid step name %q", ErrInvalidManifest, s.Name)
		}
		if _, dup := seen[s.Name]; dup {
			return fmt.Errorf("%w: duplicate step %q", ErrInvalidManifest, s.Name)
		}
		seen[s.Name] = struct{}{}
		if _, err := ParseStepKind(string(s.Kind)); err != nil {
			return fmt.Errorf("%w: step %q kind: %w", ErrInvalidManifest, s.Name, err)
		}
		if _, ok := components[s.Component]; !ok {
			return fmt.Errorf("%w: step %q references unknown component %q", ErrInvalidManifest, s.Name, s.Component)
		}
		if s.Kind == StepJob {
			if !identPattern.MatchString(s.Job) {
				return fmt.Errorf("%w: job step %q requires a valid job name, got %q", ErrInvalidManifest, s.Name, s.Job)
			}
		} else if s.Job != "" {
			return fmt.Errorf("%w: non-job step %q must not set job %q", ErrInvalidManifest, s.Name, s.Job)
		}
		if s.TimeoutSeconds < 0 {
			return fmt.Errorf("%w: step %q timeout_seconds must be non-negative, got %d", ErrInvalidManifest, s.Name, s.TimeoutSeconds)
		}
	}
	return nil
}

func validateMigrations(migrations []Migration, components map[string]struct{}) error {
	seen := make(map[string]struct{}, len(migrations))
	for _, mig := range migrations {
		if !migrationIDPattern.MatchString(mig.ID) {
			return fmt.Errorf("%w: invalid migration id %q", ErrInvalidManifest, mig.ID)
		}
		if _, dup := seen[mig.ID]; dup {
			return fmt.Errorf("%w: duplicate migration id %q", ErrInvalidManifest, mig.ID)
		}
		seen[mig.ID] = struct{}{}
		if _, ok := components[mig.Component]; !ok {
			return fmt.Errorf("%w: migration %q references unknown component %q", ErrInvalidManifest, mig.ID, mig.Component)
		}
		if mig.Database != "" && !identPattern.MatchString(mig.Database) {
			return fmt.Errorf("%w: migration %q has invalid database %q", ErrInvalidManifest, mig.ID, mig.Database)
		}
		if !identPattern.MatchString(mig.Job) {
			return fmt.Errorf("%w: migration %q requires a valid job name, got %q", ErrInvalidManifest, mig.ID, mig.Job)
		}
		if _, err := ParseMigrationClass(string(mig.Class)); err != nil {
			return fmt.Errorf("%w: migration %q class: %w", ErrInvalidManifest, mig.ID, err)
		}
		if mig.RequiresFromVersion != "" {
			if _, err := parseSemVer(mig.RequiresFromVersion); err != nil {
				return fmt.Errorf("%w: migration %q requires_from_version: %w", ErrInvalidManifest, mig.ID, err)
			}
		}
	}
	return nil
}

func validateRollout(r Rollout) error {
	for ring, hours := range r.RingDelayHours {
		if _, err := ParseRing(string(ring)); err != nil {
			return fmt.Errorf("%w: rollout.ring_delay_hours: %w", ErrInvalidManifest, err)
		}
		if hours < 0 {
			return fmt.Errorf("%w: rollout.ring_delay_hours[%q] must be non-negative, got %d", ErrInvalidManifest, ring, hours)
		}
	}
	return nil
}

func isRelativeOCIName(name string) bool {
	if name == "" || strings.ContainsAny(name, ":@") || strings.Contains(name, "://") {
		return false
	}
	parts := strings.Split(name, "/")
	if len(parts) == 0 {
		return false
	}
	if parts[0] == "localhost" || strings.Contains(parts[0], ".") {
		return false
	}
	for _, p := range parts {
		if !ociSegmentPattern.MatchString(p) {
			return false
		}
	}
	return true
}

func isNonEmptyToken(s string) bool {
	return s != "" && strings.IndexFunc(s, unicode.IsSpace) < 0
}
