package release

import "fmt"

type Channel string

const (
	ChannelStable Channel = "stable"
	ChannelBeta   Channel = "beta"
	ChannelDev    Channel = "dev"
)

func AllChannels() []Channel {
	return []Channel{
		ChannelStable,
		ChannelBeta,
		ChannelDev,
	}
}

func (c Channel) Valid() bool {
	switch c {
	case ChannelStable, ChannelBeta, ChannelDev:
		return true
	}
	return false
}

func (c Channel) String() string {
	return string(c)
}

func ParseChannel(s string) (Channel, error) {
	c := Channel(s)
	if !c.Valid() {
		return "", fmt.Errorf("%w: %q", ErrUnknownChannel, s)
	}
	return c, nil
}

type Kind string

const (
	KindFeature  Kind = "feature"
	KindSecurity Kind = "security"
)

func AllKinds() []Kind {
	return []Kind{
		KindFeature,
		KindSecurity,
	}
}

func (k Kind) Valid() bool {
	switch k {
	case KindFeature, KindSecurity:
		return true
	}
	return false
}

func (k Kind) String() string {
	return string(k)
}

func ParseKind(s string) (Kind, error) {
	k := Kind(s)
	if !k.Valid() {
		return "", fmt.Errorf("%w: %q", ErrUnknownKind, s)
	}
	return k, nil
}

type Disruption string

const (
	DisruptionNone    Disruption = "none"
	DisruptionSignIn  Disruption = "sign-in"
	DisruptionQueries Disruption = "queries"
)

func AllDisruptions() []Disruption {
	return []Disruption{
		DisruptionNone,
		DisruptionSignIn,
		DisruptionQueries,
	}
}

func (d Disruption) Valid() bool {
	switch d {
	case DisruptionNone, DisruptionSignIn, DisruptionQueries:
		return true
	}
	return false
}

func (d Disruption) String() string {
	return string(d)
}

func ParseDisruption(s string) (Disruption, error) {
	d := Disruption(s)
	if !d.Valid() {
		return "", fmt.Errorf("%w: %q", ErrUnknownDisruption, s)
	}
	return d, nil
}

type ImageOrigin string

const (
	OriginFirstParty ImageOrigin = "first-party"
	OriginThirdParty ImageOrigin = "third-party"
)

func AllImageOrigins() []ImageOrigin {
	return []ImageOrigin{
		OriginFirstParty,
		OriginThirdParty,
	}
}

func (o ImageOrigin) Valid() bool {
	switch o {
	case OriginFirstParty, OriginThirdParty:
		return true
	}
	return false
}

func (o ImageOrigin) String() string {
	return string(o)
}

func ParseImageOrigin(s string) (ImageOrigin, error) {
	o := ImageOrigin(s)
	if !o.Valid() {
		return "", fmt.Errorf("%w: %q", ErrUnknownImageOrigin, s)
	}
	return o, nil
}

type StepKind string

const (
	StepApply StepKind = "apply"
	StepJob   StepKind = "job"
	StepWait  StepKind = "wait"
)

func AllStepKinds() []StepKind {
	return []StepKind{
		StepApply,
		StepJob,
		StepWait,
	}
}

func (k StepKind) Valid() bool {
	switch k {
	case StepApply, StepJob, StepWait:
		return true
	}
	return false
}

func (k StepKind) String() string {
	return string(k)
}

func ParseStepKind(s string) (StepKind, error) {
	k := StepKind(s)
	if !k.Valid() {
		return "", fmt.Errorf("%w: %q", ErrUnknownStepKind, s)
	}
	return k, nil
}

type MigrationClass string

const (
	MigrationExpand       MigrationClass = "expand"
	MigrationContract     MigrationClass = "contract"
	MigrationIrreversible MigrationClass = "irreversible"
)

func AllMigrationClasses() []MigrationClass {
	return []MigrationClass{
		MigrationExpand,
		MigrationContract,
		MigrationIrreversible,
	}
}

func (c MigrationClass) Valid() bool {
	switch c {
	case MigrationExpand, MigrationContract, MigrationIrreversible:
		return true
	}
	return false
}

func (c MigrationClass) String() string {
	return string(c)
}

func ParseMigrationClass(s string) (MigrationClass, error) {
	c := MigrationClass(s)
	if !c.Valid() {
		return "", fmt.Errorf("%w: %q", ErrUnknownMigrationClass, s)
	}
	return c, nil
}

type Ring string

const (
	RingEarly    Ring = "early"
	RingStandard Ring = "standard"
	RingLate     Ring = "late"
)

func AllRings() []Ring {
	return []Ring{
		RingEarly,
		RingStandard,
		RingLate,
	}
}

func (r Ring) Valid() bool {
	switch r {
	case RingEarly, RingStandard, RingLate:
		return true
	}
	return false
}

func (r Ring) String() string {
	return string(r)
}

func ParseRing(s string) (Ring, error) {
	r := Ring(s)
	if !r.Valid() {
		return "", fmt.Errorf("%w: %q", ErrUnknownRing, s)
	}
	return r, nil
}
