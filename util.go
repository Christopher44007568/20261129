package main

import "math"

const math2Pi = math.Pi * 2

func cosf(v float64) float64 { return math.Cos(v) }
func sinf(v float64) float64 { return math.Sin(v) }
func atan2(y, x float64) float64 {
	return math.Atan2(y, x)
}
func sqrtf(v float64) float64 { return math.Sqrt(v) }

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
