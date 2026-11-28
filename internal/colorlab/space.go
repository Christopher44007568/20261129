package colorlab

import (
	"fmt"
	"math"
	"strings"
)

type Space string

const (
	OKLCH  Space = "oklch"
	CIELCH Space = "cielch"
)

func ParseSpace(s string) (Space, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "oklch", "oklab", "ok":
		return OKLCH, nil
	case "cielch", "lch", "lab":
		return CIELCH, nil
	default:
		return "", fmt.Errorf("unknown palette space %q (use oklch or cielch)", s)
	}
}

func (s Space) Label() string {
	if s == CIELCH {
		return "CIELCh"
	}
	return "OKLCh"
}

func oklchToRGB(l, c, h float64) RGB {
	rad := h * math.Pi / 180
	a := c * math.Cos(rad)
	b := c * math.Sin(rad)
	lp := l + 0.3963377774*a + 0.2158037573*b
	mp := l - 0.1055613458*a - 0.0638541728*b
	sp := l - 0.0894841775*a - 1.2914855480*b
	lc, mc, sc := lp*lp*lp, mp*mp*mp, sp*sp*sp
	return fromLinear(
		4.0767416621*lc-3.3077115913*mc+0.2309699292*sc,
		-1.2684380046*lc+2.6097574011*mc-0.3413193965*sc,
		-0.0041960863*lc-0.7034186147*mc+1.7076147010*sc,
	)
}

func cielchToRGB(l, c, h float64) RGB {
	rad := h * math.Pi / 180
	lab := Lab{L: l, A: c * math.Cos(rad), B: c * math.Sin(rad)}
	x, y, z := labToXYZ(lab)
	r := 3.2404542*x - 1.5371385*y - 0.4985314*z
	g := -0.9692660*x + 1.8760108*y + 0.0415560*z
	b := 0.0556434*x - 0.2040259*y + 1.0572252*z
	return fromLinear(r, g, b)
}

func xyzToLab(x, y, z float64) Lab {
	x, y, z = x/0.95047, y/1.0, z/1.08883
	fx, fy, fz := labF(x), labF(y), labF(z)
	return Lab{
		L: 116*fy - 16,
		A: 500 * (fx - fy),
		B: 200 * (fy - fz),
	}
}

func labToXYZ(c Lab) (float64, float64, float64) {
	fy := (c.L + 16) / 116
	fx := c.A/500 + fy
	fz := fy - c.B/200
	return 0.95047 * labFInv(fx), labFInv(fy), 1.08883 * labFInv(fz)
}

func labF(t float64) float64 {
	const epsilon = 216.0 / 24389.0
	const kappa = 24389.0 / 27.0
	if t > epsilon {
		return math.Cbrt(t)
	}
	return (kappa*t + 16) / 116
}

func labFInv(t float64) float64 {
	const epsilon = 216.0 / 24389.0
	const kappa = 24389.0 / 27.0
	t3 := t * t * t
	if t3 > epsilon {
		return t3
	}
	return (116*t - 16) / kappa
}
