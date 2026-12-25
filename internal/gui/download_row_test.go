package gui

import "testing"

func TestStateClasses(t *testing.T) {
	tests := []struct {
		state string
		want  string
	}{
		{"downloading", "state-downloading"},
		{"paused", "state-paused"},
		{"completed", "state-completed"},
		{"queued", "state-queued"},
		{"failed", "state-failed"},
		{"error", "state-failed"},
		{"unknown", ""},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.state, func(t *testing.T) {
			if got := stateClasses[tt.state]; got != tt.want {
				t.Errorf("stateClasses[%q] = %q, want %q", tt.state, got, tt.want)
			}
		})
	}
}
