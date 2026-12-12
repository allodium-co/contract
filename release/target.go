package release

import (
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"reflect"
	"strings"
)

const (
	HashSHA256 = "sha256"
	HashSHA512 = "sha512"
)

type Target struct {
	Path   string            `json:"path"`
	Length int64             `json:"length"`
	Hashes map[string]string `json:"hashes"`
	Custom TargetCustom      `json:"custom"`
}

type TargetCustom struct {
	Schema          int     `json:"schema"`
	Version         string  `json:"version"`
	Sequence        int64   `json:"sequence"`
	Channel         Channel `json:"channel"`
	Kind            Kind    `json:"kind"`
	RequiresUpdater int     `json:"requires_updater"`
	SigsumProof     string  `json:"sigsum_proof,omitempty"`
}

var targetCustomType = reflect.TypeFor[TargetCustom]()

func allowTargetCustomUnknown(typ reflect.Type) bool {
	return typ == targetCustomType
}

func TargetPath(channel Channel, version string) (string, error) {
	if _, err := ParseChannel(string(channel)); err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidTarget, err)
	}
	if _, err := parseSemVer(version); err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidTarget, err)
	}
	return fmt.Sprintf("releases/%s/%s.json", channel, version), nil
}

func SigsumProofPath(channel Channel, version string) (string, error) {
	p, err := TargetPath(channel, version)
	if err != nil {
		return "", err
	}
	return p + ".proof", nil
}

func WrapTarget(rawManifest []byte) (Target, error) {
	m, err := ParseManifest(rawManifest)
	if err != nil {
		return Target{}, err
	}
	path, err := TargetPath(m.Channel, m.Version)
	if err != nil {
		return Target{}, err
	}
	sum := sha256.Sum256(rawManifest)
	return Target{
		Path:   path,
		Length: int64(len(rawManifest)),
		Hashes: map[string]string{
			HashSHA256: hex.EncodeToString(sum[:]),
		},
		Custom: TargetCustom{
			Schema:          m.Schema,
			Version:         m.Version,
			Sequence:        m.Sequence,
			Channel:         m.Channel,
			Kind:            m.Kind,
			RequiresUpdater: m.Requires.Updater,
		},
	}, nil
}

func ParseTarget(raw []byte) (Target, error) {
	var t Target
	if err := decodeChecked(raw, &t, allowTargetCustomUnknown); err != nil {
		return Target{}, err
	}
	if err := t.Validate(); err != nil {
		return Target{}, err
	}
	return t, nil
}

func ParseTargetForUpdater(raw []byte, runningUpdater int) (Target, error) {
	if runningUpdater < 1 {
		return Target{}, fmt.Errorf("%w: running updater version %d must be at least 1", ErrUpdaterTooOld, runningUpdater)
	}
	var t Target
	if err := decodeChecked(raw, &t, allowTargetCustomUnknown); err != nil {
		return Target{}, err
	}
	if t.Custom.RequiresUpdater > runningUpdater {
		return Target{}, fmt.Errorf("%w: target requires updater %d, running %d", ErrUpdaterTooOld, t.Custom.RequiresUpdater, runningUpdater)
	}
	if err := t.Validate(); err != nil {
		return Target{}, err
	}
	return t, nil
}

func ParseTargetCustom(raw []byte) (TargetCustom, error) {
	var c TargetCustom
	if err := decodeChecked(raw, &c, allowTargetCustomUnknown); err != nil {
		return TargetCustom{}, err
	}
	if err := c.Validate(); err != nil {
		return TargetCustom{}, err
	}
	return c, nil
}

func ParseTargetCustomForUpdater(raw []byte, runningUpdater int) (TargetCustom, error) {
	if runningUpdater < 1 {
		return TargetCustom{}, fmt.Errorf("%w: running updater version %d must be at least 1", ErrUpdaterTooOld, runningUpdater)
	}
	var c TargetCustom
	if err := decodeChecked(raw, &c, allowTargetCustomUnknown); err != nil {
		return TargetCustom{}, err
	}
	if c.RequiresUpdater > runningUpdater {
		return TargetCustom{}, fmt.Errorf("%w: target requires updater %d, running %d", ErrUpdaterTooOld, c.RequiresUpdater, runningUpdater)
	}
	if err := c.Validate(); err != nil {
		return TargetCustom{}, err
	}
	return c, nil
}

func (c TargetCustom) ValidateForUpdater(runningUpdater int) error {
	if runningUpdater < 1 {
		return fmt.Errorf("%w: running updater version %d must be at least 1", ErrUpdaterTooOld, runningUpdater)
	}
	if c.RequiresUpdater > runningUpdater {
		return fmt.Errorf("%w: target requires updater %d, running %d", ErrUpdaterTooOld, c.RequiresUpdater, runningUpdater)
	}
	return c.Validate()
}

func (c TargetCustom) Validate() error {
	if c.Schema != CurrentSchemaVersion {
		return fmt.Errorf("%w: got %d, supported %d", ErrUnsupportedSchema, c.Schema, CurrentSchemaVersion)
	}
	ver, err := parseSemVer(c.Version)
	if err != nil {
		return fmt.Errorf("%w: custom.version: %w", ErrInvalidTarget, err)
	}
	if c.Sequence < 1 {
		return fmt.Errorf("%w: custom.sequence must be at least 1, got %d", ErrInvalidTarget, c.Sequence)
	}
	if _, err := ParseChannel(string(c.Channel)); err != nil {
		return fmt.Errorf("%w: custom.channel: %w", ErrInvalidTarget, err)
	}
	if _, err := ParseKind(string(c.Kind)); err != nil {
		return fmt.Errorf("%w: custom.kind: %w", ErrInvalidTarget, err)
	}
	if c.RequiresUpdater < 1 {
		return fmt.Errorf("%w: custom.requires_updater must be at least 1, got %d", ErrInvalidTarget, c.RequiresUpdater)
	}
	if c.Kind == KindSecurity && (ver.Patch == 0 || ver.Prerelease != "") {
		return fmt.Errorf("%w: security release %q must be a non-prerelease patch version", ErrInvalidSecurityRelease, c.Version)
	}
	if c.SigsumProof != "" && !isCleanRelativePath(c.SigsumProof) {
		return fmt.Errorf("%w: custom.sigsum_proof %q must be a clean relative path", ErrInvalidTarget, c.SigsumProof)
	}
	return nil
}

func (t Target) ValidateForUpdater(runningUpdater int) error {
	if err := t.Custom.ValidateForUpdater(runningUpdater); err != nil {
		return err
	}
	return t.Validate()
}

func (t Target) Validate() error {
	if err := t.Custom.Validate(); err != nil {
		return err
	}
	wantPath, err := TargetPath(t.Custom.Channel, t.Custom.Version)
	if err != nil {
		return err
	}
	if t.Path != wantPath {
		return fmt.Errorf("%w: path %q does not match canonical target path %q", ErrInvalidTarget, t.Path, wantPath)
	}
	if t.Length < 1 {
		return fmt.Errorf("%w: length must be positive, got %d", ErrInvalidTarget, t.Length)
	}
	sha256Val, ok := t.Hashes[HashSHA256]
	if !ok || !sha256HexPattern.MatchString(sha256Val) {
		return fmt.Errorf("%w: hashes.sha256 must be 64 lowercase hex characters", ErrInvalidTarget)
	}
	for alg, val := range t.Hashes {
		switch alg {
		case HashSHA256:
			if !sha256HexPattern.MatchString(val) {
				return fmt.Errorf("%w: hashes.sha256 must be 64 lowercase hex characters", ErrInvalidTarget)
			}
		case HashSHA512:
			if !sha512HexPattern.MatchString(val) {
				return fmt.Errorf("%w: hashes.sha512 must be 128 lowercase hex characters", ErrInvalidTarget)
			}
		default:
			return fmt.Errorf("%w: unsupported target hash algorithm %q", ErrInvalidTarget, alg)
		}
	}
	return nil
}

func (t Target) Digest() Digest {
	h := t.Hashes[HashSHA256]
	if !sha256HexPattern.MatchString(h) {
		return ""
	}
	return Digest(sha256Prefix + h)
}

func (t Target) Unwrap(rawManifest []byte) (Manifest, error) {
	if err := t.Validate(); err != nil {
		return Manifest{}, err
	}
	if int64(len(rawManifest)) != t.Length {
		return Manifest{}, fmt.Errorf("%w: byte length %d does not match target length %d", ErrTargetMismatch, len(rawManifest), t.Length)
	}
	sum256 := sha256.Sum256(rawManifest)
	got256 := hex.EncodeToString(sum256[:])
	if subtle.ConstantTimeCompare([]byte(got256), []byte(t.Hashes[HashSHA256])) != 1 {
		return Manifest{}, fmt.Errorf("%w: sha256 digest does not match target", ErrTargetMismatch)
	}
	if want512, has512 := t.Hashes[HashSHA512]; has512 {
		sum512 := sha512.Sum512(rawManifest)
		got512 := hex.EncodeToString(sum512[:])
		if subtle.ConstantTimeCompare([]byte(got512), []byte(want512)) != 1 {
			return Manifest{}, fmt.Errorf("%w: sha512 digest does not match target", ErrTargetMismatch)
		}
	}
	m, err := ParseManifest(rawManifest)
	if err != nil {
		return Manifest{}, err
	}
	if m.Schema != t.Custom.Schema {
		return Manifest{}, fmt.Errorf("%w: manifest schema %d does not match target %d", ErrTargetMismatch, m.Schema, t.Custom.Schema)
	}
	if m.Version != t.Custom.Version {
		return Manifest{}, fmt.Errorf("%w: manifest version %q does not match target %q", ErrTargetMismatch, m.Version, t.Custom.Version)
	}
	if m.Sequence != t.Custom.Sequence {
		return Manifest{}, fmt.Errorf("%w: manifest sequence %d does not match target %d", ErrTargetMismatch, m.Sequence, t.Custom.Sequence)
	}
	if m.Channel != t.Custom.Channel {
		return Manifest{}, fmt.Errorf("%w: manifest channel %q does not match target %q", ErrTargetMismatch, m.Channel, t.Custom.Channel)
	}
	if m.Kind != t.Custom.Kind {
		return Manifest{}, fmt.Errorf("%w: manifest kind %q does not match target %q", ErrTargetMismatch, m.Kind, t.Custom.Kind)
	}
	if m.Requires.Updater != t.Custom.RequiresUpdater {
		return Manifest{}, fmt.Errorf("%w: manifest requires.updater %d does not match target %d", ErrTargetMismatch, m.Requires.Updater, t.Custom.RequiresUpdater)
	}
	return m, nil
}

func isCleanRelativePath(p string) bool {
	if !isNonEmptyToken(p) || strings.HasPrefix(p, "/") || strings.HasSuffix(p, "/") || strings.Contains(p, "\\") {
		return false
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	return true
}
