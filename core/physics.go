package core

import "math"

func UpdatePosition(t float64) (float32, float32) {
	x := float32(math.Sin(t*2.0)) * 200
	y := float32(0)
	return x, y
}
