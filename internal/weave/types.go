// Package weave builds a procedural plain-weave fabric model.
//
// The model combines three coupled layers instead of only perturbing normals:
// yarn albedo with per-thread variation, wandering yarn periods, and a real
// interlaced height field. All inputs are object-space coordinates, so the
// cloth keeps the same threads while the surface bends or the camera moves.
package weave

import "fabricball/internal/vec3"

// Params describes one woven material.
type Params struct {
	Name string

	// Warp and weft base dye colors in linear RGB.
	WarpColor vec3.V
	WeftColor vec3.V

	// Pitch is the world-space distance between neighboring yarn centers.
	WarpPitch float64
	WeftPitch float64

	// Lift is half the over/under interlacing height; Profile is yarn crown.
	Lift    float64
	Profile float64

	// PeriodJitter shifts yarn centers along the cloth so threads wander
	// instead of forming a perfect screen-aligned grid.
	PeriodJitter float64
	JitterFreq   float64

	// Slub makes yarn thickness and shade vary continuously along a thread.
	Slub     float64
	SlubFreq float64

	// ThreadTint is per-yarn dye variation. Fuzz is 3D micro fiber height.
	ThreadTint float64
	Fuzz       float64
	FuzzFreq   float64

	// Roughness drives specular width; Anisotropy stretches highlights along
	// yarns; Sheen adds the grazing reflection typical of silk.
	Roughness  float64
	Anisotropy float64
	SpecLevel  float64
	BumpScale  float64
	Sheen      float64
	SheenTint  vec3.V
}

// Surface is the result of evaluating the fabric at one object-space point.
type Surface struct {
	Albedo vec3.V
	Normal vec3.V
	Height float64

	// WarpDir and WeftDir are continuous tangent-space yarn directions used
	// by the anisotropic lighting model.
	WarpDir vec3.V
	WeftDir vec3.V

	Roughness  float64
	Anisotropy float64
	SpecLevel  float64
	BumpScale  float64
	Sheen      float64
	SheenTint  vec3.V
}
