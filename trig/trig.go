// Package trig reproduces Minecraft's quantized rotations.
package trig

import "math"

const scale = 10430.378350470453 // 65536 steps per turn

var sine = func() *[65536]float32 {
	var t [65536]float32
	for i := range t {
		t[i] = float32(math.Sin(float64(i) / scale))
	}
	t[0], t[16384], t[32768], t[49152] = 0, 1, 0, -1
	return &t
}()

// SinCos rounds the magnitude to the nearest table entry before applying
// the sign. Vanilla adds the cosine phase shift before rounding.
func SinCos(radians float64) (sin, cos float32) {
	index := float64(math.Abs(radians) * scale)
	sin = sine[uint16(int64(index+0.5))]
	if radians < 0 {
		sin = -sin
	}
	return sin, sine[uint16(int64(index+16384+0.5))]
}

// ViewVector rotates a forward unit vector by yaw and pitch in degrees.
// Minecraft rounds the products to float before widening them to Vec3.
func ViewVector(yaw, pitch float32) (x, y, z float64) {
	sy, cy := SinCos(float64(-yaw * float32(math.Pi/180)))
	sp, cp := SinCos(float64(pitch * float32(math.Pi/180)))
	return float64(sy * cp), -float64(sp), float64(cy * cp)
}
