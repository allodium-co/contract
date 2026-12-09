package clusterspec_test

import (
	"encoding/json"
	"testing"

	"github.com/allodium-co/contract/clusterspec"
)

func TestPhaseRoundTripJSON(t *testing.T) {
	cases := []struct {
		phase clusterspec.Phase
		json  string
	}{
		{clusterspec.PhaseRunning, `"running"`},
		{clusterspec.PhaseStarting, `"starting"`},
		{clusterspec.PhaseStopped, `"stopped"`},
		{clusterspec.PhaseError, `"error"`},
	}
	for _, tc := range cases {
		b, err := json.Marshal(tc.phase)
		if err != nil {
			t.Fatalf("Marshal(%q): %v", tc.phase, err)
		}
		if string(b) != tc.json {
			t.Errorf("Marshal(%q) = %s, want %s", tc.phase, b, tc.json)
		}

		var got clusterspec.Phase
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatalf("Unmarshal(%s): %v", b, err)
		}
		if got != tc.phase {
			t.Errorf("round-trip: got %q, want %q", got, tc.phase)
		}
	}
}

func TestPhaseValid(t *testing.T) {
	valid := []clusterspec.Phase{
		clusterspec.PhaseRunning,
		clusterspec.PhaseStarting,
		clusterspec.PhaseStopped,
		clusterspec.PhaseError,
	}
	for _, p := range valid {
		if !p.Valid() {
			t.Errorf("Valid(%q) = false, want true", p)
		}
	}

	invalid := []clusterspec.Phase{"", "Running", "Pending", "unknown", "RUNNING"}
	for _, p := range invalid {
		if p.Valid() {
			t.Errorf("Valid(%q) = true, want false", p)
		}
	}
}

func TestParsePhase(t *testing.T) {
	cases := []struct {
		in   string
		want clusterspec.Phase
	}{
		{"running", clusterspec.PhaseRunning},
		{"Running", clusterspec.PhaseRunning},
		{"RUNNING", clusterspec.PhaseRunning},
		{"starting", clusterspec.PhaseStarting},
		{"Starting", clusterspec.PhaseStarting},
		{"pending", clusterspec.PhaseStarting},
		{"Pending", clusterspec.PhaseStarting},
		{"error", clusterspec.PhaseError},
		{"Error", clusterspec.PhaseError},
		{"stopped", clusterspec.PhaseStopped},
		{"Stopped", clusterspec.PhaseStopped},
		{"", clusterspec.PhaseStopped},
		{"weird", clusterspec.PhaseStopped},
	}
	for _, tc := range cases {
		if got := clusterspec.ParsePhase(tc.in); got != tc.want {
			t.Errorf("ParsePhase(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestWarehouseStatusPhaseFieldJSON(t *testing.T) {
	ws := clusterspec.WarehouseStatus{ID: "wh-1", Phase: clusterspec.PhaseRunning, Message: "ok"}
	b, err := json.Marshal(ws)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got clusterspec.WarehouseStatus
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Phase != clusterspec.PhaseRunning {
		t.Errorf("phase: want %q, got %q", clusterspec.PhaseRunning, got.Phase)
	}
	if !got.Phase.Valid() {
		t.Errorf("Valid() should be true for round-tripped phase %q", got.Phase)
	}
}
