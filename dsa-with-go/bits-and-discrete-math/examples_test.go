package bits

import (
	"testing"
)

func TestGCD(t *testing.T) {
	if got := GCD(48, 18); got != 6 {
		t.Errorf("GCD = %d, want 6", got)
	}
	if got := GCD(0, 18); got != 18 {
		t.Errorf("GCD = %d, want 18", got)
	}
}

func TestCountSetBits(t *testing.T) {
	for _, tc := range []struct {
		value uint64
		want  int
	}{{0, 0}, {0b10110, 3}, {^uint64(0), 64}} {
		if got := CountSetBits(tc.value); got != tc.want {
			t.Errorf("CountSetBits(%b) = %d, want %d", tc.value, got, tc.want)
		}
	}
}
