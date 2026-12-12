package release

import "errors"

var (
	ErrInvalidJSON            = errors.New("invalid release JSON")
	ErrUnknownField           = errors.New("unknown field in release JSON")
	ErrUnsupportedSchema      = errors.New("unsupported release schema version")
	ErrUpdaterTooOld          = errors.New("running updater is older than manifest requirement")
	ErrInvalidSecurityRelease = errors.New("invalid security release")
	ErrInvalidManifest        = errors.New("invalid release manifest")
	ErrInvalidRevocation      = errors.New("invalid revocation list")
	ErrInvalidTarget          = errors.New("invalid TUF target")
	ErrTargetMismatch         = errors.New("manifest does not match TUF target")

	ErrUnknownChannel        = errors.New("unknown release channel")
	ErrUnknownKind           = errors.New("unknown release kind")
	ErrUnknownDisruption     = errors.New("unknown release disruption")
	ErrUnknownImageOrigin    = errors.New("unknown image origin")
	ErrUnknownStepKind       = errors.New("unknown step kind")
	ErrUnknownMigrationClass = errors.New("unknown migration class")
	ErrUnknownRing           = errors.New("unknown rollout ring")
)
