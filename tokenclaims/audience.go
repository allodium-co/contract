package tokenclaims

import (
	"regexp"
	"strings"
)

const AudiencePrefix = "dataplane-"

var workspaceAudiencePattern = regexp.MustCompile(`^dataplane-ws-[A-Za-z0-9-]+$`)

func Audience(workspaceID string) string {
	return AudiencePrefix + workspaceID
}

func ValidAudience(aud string) bool {
	return workspaceAudiencePattern.MatchString(aud)
}

func ParseAudience(aud string) (workspaceID string, ok bool) {
	if !ValidAudience(aud) {
		return "", false
	}
	return strings.TrimPrefix(aud, AudiencePrefix), true
}
