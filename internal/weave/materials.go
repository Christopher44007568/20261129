package weave

import (
	"math"

	"fabricball/internal/vec3"
)

func srgb(hex uint32) vec3.V {
	r := float64((hex>>16)&255) / 255
	g := float64((hex>>8)&255) / 255
	b := float64(hex&255) / 255
	linear := func(x float64) float64 {
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return vec3.New(linear(r), linear(g), linear(b))
}

// Materials returns the three requested material presets.
func Materials() []Params {
	return []Params{cotton(), linen(), silk()}
}

func cotton() Params {
	return Params{
		Name: "cotton", WarpColor: srgb(0xf2f0e7), WeftColor: srgb(0xe3e1d8),
		WarpPitch: 0.075, WeftPitch: 0.075, Lift: 0.020, Profile: 0.024,
		PeriodJitter: 0.18, JitterFreq: 2.7, Slub: 0.16, SlubFreq: 5.5,
		ThreadTint: 0.075, Fuzz: 0.010, FuzzFreq: 34,
		Roughness: 0.72, Anisotropy: 0.32, SpecLevel: 0.20, BumpScale: 1.0,
		Sheen: 0.08, SheenTint: srgb(0xffffff),
	}
}

func linen() Params {
	return Params{
		Name: "linen", WarpColor: srgb(0xc8b88f), WeftColor: srgb(0xb7a57c),
		WarpPitch: 0.125, WeftPitch: 0.115, Lift: 0.034, Profile: 0.040,
		PeriodJitter: 0.27, JitterFreq: 2.0, Slub: 0.55, SlubFreq: 3.8,
		ThreadTint: 0.17, Fuzz: 0.022, FuzzFreq: 22,
		Roughness: 0.88, Anisotropy: 0.42, SpecLevel: 0.13, BumpScale: 1.2,
		Sheen: 0.05, SheenTint: srgb(0xe8dcc2),
	}
}

func silk() Params {
	return Params{
		Name: "silk", WarpColor: srgb(0xc04879), WeftColor: srgb(0x9f3568),
		WarpPitch: 0.052, WeftPitch: 0.052, Lift: 0.011, Profile: 0.015,
		PeriodJitter: 0.07, JitterFreq: 3.6, Slub: 0.03, SlubFreq: 7,
		ThreadTint: 0.045, Fuzz: 0.0025, FuzzFreq: 48,
		Roughness: 0.17, Anisotropy: 0.92, SpecLevel: 0.95, BumpScale: 0.38,
		Sheen: 0.42, SheenTint: srgb(0xff9fc2),
	}
}
