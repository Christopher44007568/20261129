package main

import "math"

// HeightField is a deterministic, time-independent sum of directional
// capillary-gravity waves.  Nothing in this type consults a random source.
type HeightField struct {
	waves []wave
}

type wave struct {
	kx, kz float64
	amp    float64
	phase  float64
}

func NewHeightField() HeightField {
	// Frequencies are radians per world unit.  The phases are deliberately
	// fixed so that every render (and every light position) sees one and the
	// same water surface.
	return HeightField{waves: []wave{
		{kx: 4.20, kz: 1.25, amp: 0.0620, phase: 0.70},
		{kx: -2.15, kz: 5.40, amp: 0.0420, phase: 2.10},
		{kx: 7.10, kz: 3.30, amp: 0.0180, phase: 4.20},
		{kx: -9.40, kz: 7.10, amp: 0.0068, phase: 1.30},
		{kx: 12.60, kz: -14.20, amp: 0.0024, phase: 5.00},
		{kx: 11.40, kz: -4.80, amp: 0.0072, phase: 3.10},
		{kx: -7.20, kz: 13.60, amp: 0.0042, phase: 0.90},
		{kx: 16.40, kz: 7.50, amp: 0.0018, phase: 2.72},
	}}
}

// At returns the water elevation at (x, z).  A slow envelope groups the
// ripples into broad, readable crests without introducing any frame-varying
// state.
func (h HeightField) At(x, z float64) float64 {
	sum := 0.0
	warp, _, _ := phaseWarp(x, z)
	for _, w := range h.waves {
		sum += w.amp * math.Sin(w.kx*x+w.kz*z+w.phase+warp)
	}
	envelope := 0.89 + 0.11*math.Sin(1.65*x-1.10*z+0.45)
	return sum * envelope
}

// Grad returns dh/dx and dh/dz analytically.
func (h HeightField) Grad(x, z float64) (float64, float64) {
	envelope := 0.89 + 0.11*math.Sin(1.65*x-1.10*z+0.45)
	envX := 0.11 * 1.65 * math.Cos(1.65*x-1.10*z+0.45)
	envZ := -0.11 * 1.10 * math.Cos(1.65*x-1.10*z+0.45)
	warp, warpX, warpZ := phaseWarp(x, z)

	sum, sumX, sumZ := 0.0, 0.0, 0.0
	for _, w := range h.waves {
		theta := w.kx*x + w.kz*z + w.phase + warp
		s, c := math.Sin(theta), math.Cos(theta)
		sum += w.amp * s
		sumX += w.amp * (w.kx + warpX) * c
		sumZ += w.amp * (w.kz + warpZ) * c
	}
	return envelope*sumX + sum*envX, envelope*sumZ + sum*envZ
}

// phaseWarp gently bends the wavefronts in world space.  It is an analytic,
// fixed function, so it adds irregularity without adding temporal randomness.
func phaseWarp(x, z float64) (warp, dx, dz float64) {
	a := 0.83*x + 0.37*z + 0.60
	b := -0.51*x + 0.94*z + 2.20
	warp = 0.62*math.Sin(a) + 0.31*math.Sin(b)
	dx = 0.62*0.83*math.Cos(a) - 0.31*0.51*math.Cos(b)
	dz = 0.62*0.37*math.Cos(a) + 0.31*0.94*math.Cos(b)
	return warp, dx, dz
}

func (h HeightField) Normal(x, z float64) Vec3 {
	dx, dz := h.Grad(x, z)
	return Vec3{-dx, 1, -dz}.Normalize()
}

func (h HeightField) Curvature(x, z float64) float64 {
	const e = 1e-3
	hxx := (h.At(x+e, z) - 2*h.At(x, z) + h.At(x-e, z)) / (e * e)
	hzz := (h.At(x, z+e) - 2*h.At(x, z) + h.At(x, z-e)) / (e * e)
	return 0.5 * (hxx + hzz)
}
