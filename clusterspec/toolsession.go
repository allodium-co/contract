package clusterspec

import (
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const ToolSessionHostPrefix = "t-"

const (
	MinToolSessionIDLen = 26
	MaxToolSessionIDLen = 63 - len(ToolSessionHostPrefix)
	maxOwnerSubLen      = 255
)

const (
	MinToolSessionIdleTimeoutMins     = 15
	MaxToolSessionIdleTimeoutMins     = 480
	DefaultToolSessionIdleTimeoutMins = 60
)

const ToolSessionReasonIdle = "idle"

var (
	dnsLabelPattern     = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)
	toolSessionIDCoding = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").WithPadding(base32.NoPadding)
)

type ToolSessionSpec struct {
	ID              string `json:"id"`
	OwnerSub        string `json:"ownerSub"`
	Tool            string `json:"tool"`
	Size            string `json:"size"`
	DesiredPhase    Phase  `json:"desiredPhase"`
	IdleTimeoutMins int32  `json:"idleTimeoutMins,omitempty"`
}

func (s ToolSessionSpec) IdleTimeout() time.Duration {
	mins := s.IdleTimeoutMins
	if mins == 0 {
		mins = DefaultToolSessionIdleTimeoutMins
	}
	mins = max(MinToolSessionIdleTimeoutMins, min(mins, MaxToolSessionIdleTimeoutMins))
	return time.Duration(mins) * time.Minute
}

func (s ToolSessionSpec) Validate() error {
	if !ValidToolSessionID(s.ID) {
		return fmt.Errorf("id %q is not a valid tool session ID", s.ID)
	}
	if err := validateOwnerSub(s.OwnerSub); err != nil {
		return err
	}
	if !validCatalogKey(s.Tool) {
		return fmt.Errorf("tool %q is not a valid catalog key", s.Tool)
	}
	if !validCatalogKey(s.Size) {
		return fmt.Errorf("size %q is not a valid catalog key", s.Size)
	}
	if s.DesiredPhase != PhaseRunning && s.DesiredPhase != PhaseStopped {
		return fmt.Errorf("desiredPhase must be %q or %q, got %q", PhaseRunning, PhaseStopped, s.DesiredPhase)
	}
	return nil
}

func ValidToolSessionID(id string) bool {
	return len(id) >= MinToolSessionIDLen && len(id) <= MaxToolSessionIDLen && dnsLabelPattern.MatchString(id)
}

func NewToolSessionID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}
	return toolSessionIDCoding.EncodeToString(b), nil
}

func validateOwnerSub(sub string) error {
	if sub == "" {
		return fmt.Errorf("ownerSub is required")
	}
	if len(sub) > maxOwnerSubLen {
		return fmt.Errorf("ownerSub is longer than %d characters", maxOwnerSubLen)
	}
	if strings.IndexFunc(sub, func(r rune) bool { return r < '!' || r > '~' }) >= 0 {
		return fmt.Errorf("ownerSub must be printable ASCII without spaces")
	}
	return nil
}

func validCatalogKey(key string) bool {
	return len(key) <= 63 && dnsLabelPattern.MatchString(key)
}
