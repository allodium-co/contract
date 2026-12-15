package release

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	semverCorePattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
	semverPreIdent    = regexp.MustCompile(`^(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)$`)
	kubeVerPattern    = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:\.(0|[1-9][0-9]*))?$`)
)

func validateSemVer(s string) error {
	if s == "" || strings.TrimSpace(s) != s {
		return fmt.Errorf("invalid semantic version %q", s)
	}
	if strings.ContainsRune(s, '+') {
		return fmt.Errorf("invalid semantic version %q: build metadata is not allowed", s)
	}
	core, pre, hasPre := strings.Cut(s, "-")
	if hasPre {
		if pre == "" {
			return fmt.Errorf("invalid semantic version %q: empty prerelease", s)
		}
		for _, part := range strings.Split(pre, ".") {
			if !semverPreIdent.MatchString(part) {
				return fmt.Errorf("invalid semantic version %q: invalid prerelease identifier %q", s, part)
			}
		}
	}
	if !semverCorePattern.MatchString(core) {
		return fmt.Errorf("invalid semantic version %q: expected MAJOR.MINOR.PATCH", s)
	}
	if err := checkNumbersFit(core); err != nil {
		return fmt.Errorf("invalid semantic version %q: %w", s, err)
	}
	return nil
}

func validateKubeVersion(s string) error {
	if !kubeVerPattern.MatchString(s) {
		return fmt.Errorf("invalid Kubernetes version %q: expected MAJOR.MINOR or MAJOR.MINOR.PATCH", s)
	}
	if err := checkNumbersFit(s); err != nil {
		return fmt.Errorf("invalid Kubernetes version %q: %w", s, err)
	}
	return nil
}

func checkNumbersFit(dotted string) error {
	for _, n := range strings.Split(dotted, ".") {
		if _, err := strconv.Atoi(n); err != nil {
			return err
		}
	}
	return nil
}
