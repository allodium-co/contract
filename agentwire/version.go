package agentwire

const SchemaVersion = 7

const MinSupportedAgentVersion = "0.2.0"

const SupportWindowMinors = 2

type Support int

const (
	SupportUnknown Support = iota
	SupportOK
	SupportTooOld
)

func (s Support) String() string {
	switch s {
	case SupportOK:
		return "ok"
	case SupportTooOld:
		return "too_old"
	default:
		return "unknown"
	}
}

func ClassifyAgentVersion(reported string) Support {
	v, ok := parseSemver(reported)
	if !ok {
		return SupportUnknown
	}
	floor, ok := parseSemver(MinSupportedAgentVersion)
	if !ok {
		return SupportUnknown
	}
	if compareSemver(v, floor) < 0 {
		return SupportTooOld
	}
	return SupportOK
}
