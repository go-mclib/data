package trig

import (
	"math"
	"testing"
)

func TestRoundedRotations(t *testing.T) {
	for _, a := range []float64{-0.75, 0.75} {
		s, c := SinCos(a * (2 * math.Pi / 65536))
		if s != float32(math.Copysign(math.Sin(2*math.Pi/65536), a)) || c != 1 {
			t.Errorf("rotation by %v table steps = %v, %v", a, s, c)
		}
	}
	if x, y, z := ViewVector(180, 0); x != 0 || y != 0 || z != -1 {
		t.Fatalf("north = %v, %v, %v", x, y, z)
	}
}
