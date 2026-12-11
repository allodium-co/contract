package tokenclaims_test

import (
	"testing"

	"github.com/allodium-co/contract/tokenclaims"
)

func TestAudience(t *testing.T) {
	if got, want := tokenclaims.Audience("ws-1234567890"), "dataplane-ws-1234567890"; got != want {
		t.Errorf("Audience = %q, want %q", got, want)
	}
}

func TestValidAudience(t *testing.T) {
	cases := []struct {
		aud  string
		want bool
	}{
		{tokenclaims.Audience("ws-1234567890"), true},
		{"dataplane-ws-a", true},
		{"dataplane-ws-ABC-123", true},
		{"", false},
		{"dataplane-", false},
		{"dataplane-ws-", false},
		{"dataplane-other", false},
		{"dataplane-exchanger", false},
		{"dataplane-kernel-ws-1234567890", false},
		{"ws-1234567890", false},
		{"dataplane-ws-1 2", false},
		{"dataplane-ws-1/x", false},
		{"xdataplane-ws-1", false},
		{"dataplane-ws-1\n", false},
	}
	for _, tc := range cases {
		if got := tokenclaims.ValidAudience(tc.aud); got != tc.want {
			t.Errorf("ValidAudience(%q) = %v, want %v", tc.aud, got, tc.want)
		}
	}
}

func TestParseAudience(t *testing.T) {
	wsID, ok := tokenclaims.ParseAudience("dataplane-ws-1234567890")
	if !ok || wsID != "ws-1234567890" {
		t.Fatalf("ParseAudience(valid) = (%q, %v), want (%q, true)", wsID, ok, "ws-1234567890")
	}

	for _, bad := range []string{"", "dataplane-exchanger", "dataplane-kernel-ws-1", "dataplane-ws-", "ws-1234567890"} {
		if got, ok := tokenclaims.ParseAudience(bad); ok || got != "" {
			t.Errorf("ParseAudience(%q) = (%q, %v), want (\"\", false)", bad, got, ok)
		}
	}
}
