package release

import (
	"cmp"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	semverCorePattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
	semverPreIdent    = regexp.MustCompile(`^(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)$`)
	semverBuildIdent  = regexp.MustCompile(`^[0-9A-Za-z-]+$`)
	kubeVerPattern    = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:\.(0|[1-9][0-9]*))?$`)
)

type semVer struct {
	Major      int
	Minor      int
	Patch      int
	Prerelease string
	Build      string
}

func parseSemVer(s string) (semVer, error) {
	if s == "" || strings.TrimSpace(s) != s {
		return semVer{}, fmt.Errorf("invalid semantic version %q", s)
	}
	rest := s
	var build string
	if idx := strings.IndexByte(rest, '+'); idx >= 0 {
		build = rest[idx+1:]
		rest = rest[:idx]
		if build == "" {
			return semVer{}, fmt.Errorf("invalid semantic version %q: empty build metadata", s)
		}
		for _, part := range strings.Split(build, ".") {
			if !semverBuildIdent.MatchString(part) {
				return semVer{}, fmt.Errorf("invalid semantic version %q: invalid build identifier %q", s, part)
			}
		}
	}
	var pre string
	if idx := strings.IndexByte(rest, '-'); idx >= 0 {
		pre = rest[idx+1:]
		rest = rest[:idx]
		if pre == "" {
			return semVer{}, fmt.Errorf("invalid semantic version %q: empty prerelease", s)
		}
		for _, part := range strings.Split(pre, ".") {
			if !semverPreIdent.MatchString(part) {
				return semVer{}, fmt.Errorf("invalid semantic version %q: invalid prerelease identifier %q", s, part)
			}
		}
	}
	m := semverCorePattern.FindStringSubmatch(rest)
	if m == nil {
		return semVer{}, fmt.Errorf("invalid semantic version %q: expected MAJOR.MINOR.PATCH", s)
	}
	major, err := strconv.Atoi(m[1])
	if err != nil {
		return semVer{}, fmt.Errorf("invalid semantic version %q: %w", s, err)
	}
	minor, err := strconv.Atoi(m[2])
	if err != nil {
		return semVer{}, fmt.Errorf("invalid semantic version %q: %w", s, err)
	}
	patch, err := strconv.Atoi(m[3])
	if err != nil {
		return semVer{}, fmt.Errorf("invalid semantic version %q: %w", s, err)
	}
	return semVer{
		Major:      major,
		Minor:      minor,
		Patch:      patch,
		Prerelease: pre,
		Build:      build,
	}, nil
}

func compareSemVer(a, b semVer) int {
	if c := cmp.Compare(a.Major, b.Major); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Minor, b.Minor); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Patch, b.Patch); c != 0 {
		return c
	}
	if a.Prerelease == b.Prerelease {
		return 0
	}
	if a.Prerelease == "" {
		return 1
	}
	if b.Prerelease == "" {
		return -1
	}
	aParts := strings.Split(a.Prerelease, ".")
	bParts := strings.Split(b.Prerelease, ".")
	for i := 0; i < len(aParts) && i < len(bParts); i++ {
		if aParts[i] == bParts[i] {
			continue
		}
		aNum, aErr := strconv.Atoi(aParts[i])
		bNum, bErr := strconv.Atoi(bParts[i])
		switch {
		case aErr == nil && bErr == nil:
			return cmp.Compare(aNum, bNum)
		case aErr == nil:
			return -1
		case bErr == nil:
			return 1
		default:
			return cmp.Compare(aParts[i], bParts[i])
		}
	}
	return cmp.Compare(len(aParts), len(bParts))
}

func parseKubeVersion(s string) ([3]int, error) {
	var v [3]int
	m := kubeVerPattern.FindStringSubmatch(s)
	if m == nil {
		return v, fmt.Errorf("invalid Kubernetes version %q: expected MAJOR.MINOR or MAJOR.MINOR.PATCH", s)
	}
	major, err := strconv.Atoi(m[1])
	if err != nil {
		return v, fmt.Errorf("invalid Kubernetes version %q: %w", s, err)
	}
	minor, err := strconv.Atoi(m[2])
	if err != nil {
		return v, fmt.Errorf("invalid Kubernetes version %q: %w", s, err)
	}
	patch := 0
	if m[3] != "" {
		patch, err = strconv.Atoi(m[3])
		if err != nil {
			return v, fmt.Errorf("invalid Kubernetes version %q: %w", s, err)
		}
	}
	return [3]int{major, minor, patch}, nil
}

func compareKubeVersion(a, b [3]int) int {
	for i := range 3 {
		if c := cmp.Compare(a[i], b[i]); c != 0 {
			return c
		}
	}
	return 0
}
