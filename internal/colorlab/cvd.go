package colorlab

import "math"

type CVD int

const (
	Normal CVD = iota
	Protanopia
	Deuteranopia
	Tritanopia
	Grayscale
)

var cvdNames = [...]string{"Normal vision", "Protanopia", "Deuteranopia", "Tritanopia", "Grayscale"}

func (c CVD) String() string {
	if int(c) < len(cvdNames) {
		return cvdNames[c]
	}
	return "Unknown"
}

// Machado et al. (2009) severity-1.0 transforms, expressed in linear sRGB.
var cvdMatrices = map[CVD][9]float64{
	Protanopia: {
		0.152286, 1.052583, -0.204868,
		0.114503, 0.786281, 0.099216,
		-0.003882, -0.048116, 1.051998,
	},
	Deuteranopia: {
		0.367322, 0.860646, -0.227968,
		0.280085, 0.672501, 0.047413,
		-0.011820, 0.042940, 0.968881,
	},
	Tritanopia: {
		1.255528, -0.076749, -0.178779,
		-0.078411, 0.930809, 0.147602,
		0.004733, 0.691367, 0.303900,
	},
}

// Simulate applies a color-vision deficiency transform while restoring the
// source relative luminance. The luminance constraint keeps every simulated
// color on the same grayscale step as the normal-vision color.
func Simulate(c RGB, kind CVD) RGB {
	if kind == Normal {
		return c
	}
	if kind == Grayscale {
		return c.Gray()
	}
	m, ok := cvdMatrices[kind]
	if !ok {
		return c
	}
	r, g, b := toLinear(c)
	sr := m[0]*r + m[1]*g + m[2]*b
	sg := m[3]*r + m[4]*g + m[5]*b
	sb := m[6]*r + m[7]*g + m[8]*b
	target := 0.2126*r + 0.7152*g + 0.0722*b
	current := 0.2126*sr + 0.7152*sg + 0.0722*sb
	if current > 1e-8 {
		scale := target / current
		sr, sg, sb = sr*scale, sg*scale, sb*scale
	}
	out := fromLinear(Clamp01(sr), Clamp01(sg), Clamp01(sb))
	if math.Abs(out.Luminance()-target) > 2e-3 {
		return c.WithLuminance(target)
	}
	return out
}

func Blend(a, b RGB, t float64) RGB {
	t = Clamp01(t)
	return RGB{
		R: a.R + (b.R-a.R)*t,
		G: a.G + (b.G-a.G)*t,
		B: a.B + (b.B-a.B)*t,
	}
}

func (c RGB) RGBA() (r, g, b, a uint32) {
	return uint32(Clamp01(c.R)*65535 + 0.5),
		uint32(Clamp01(c.G)*65535 + 0.5),
		uint32(Clamp01(c.B)*65535 + 0.5),
		65535
}
