
package monitor

import (
	"testing"
	"time"
)

func TestCalculateSpeed(t *testing.T) {
	speed := CalculateSpeed(1000, time.Second)

	if speed != 1000 {
		t.Errorf("expected 1000 bytes/sec, got %f", speed)
	}
}

func TestCalculateSmoothedSpeed(t *testing.T) {
	tests := []struct {
		name        string
		speed       float64
		previous    float64
		alpha       float64
		initialized bool
		expected    float64
	}{
		{"first measurement", 1000, 0, 0.3, false, 1000},
		{"smoothed measurement", 2000, 1000, 0.3, true, 1300},
		{"uninitialized zero speed", 0, 0, 0.3, false, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, _ := CalculateSmoothedSpeed(
				test.speed,
				test.previous,
				test.alpha,
				test.initialized,
			)

			if result != test.expected {
				t.Errorf("expected %f, got %f", test.expected, result)
			}
		})
	}
}
