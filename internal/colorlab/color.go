package colorlab

import "math"

// RGB is an sRGB color with components in [0, 1].
type RGB struct {
	R, G, B float64
}

type Lab struct {
	L, A, B float64
}

type LCh struct {
	L, C, H float64
}

const tau = 2 * math.Pi

func Clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func linearize(v float64) float64 {
	v = Clamp01(v)
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func delinearize(v float64) float64 {
	if v <= 0.0031308 {
		return 12.92 * math.Max(0, v)
	}
	return 1.055*math.Pow(math.Max(0, v), 1/2.4) - 0.055
}

func toLinear(c RGB) (float64, float64, float64) {
	return linearize(c.R), linearize(c.G), linearize(c.B)
}

func fromLinear(r, g, b float64) RGB {
	return RGB{delinearize(r), delinearize(g), delinearize(b)}
}

// Luminance returns relative luminance under the sRGB/Rec.709 primaries.
func (c RGB) Luminance() float64 {
	r, g, b := toLinear(c)
	return 0.2126*r + 0.7152*g + 0.0722*b
}

func (c RGB) Gray() RGB {
	y := delinearize(c.Luminance())
	return RGB{y, y, y}
}

func (c RGB) WithLuminance(y float64) RGB {
	r, g, b := toLinear(c)
	old := 0.2126*r + 0.7152*g + 0.0722*b
	if old < 1e-9 {
		return RGB{Clamp01(y), Clamp01(y), Clamp01(y)}
	}
	s := y / old
	return fromLinear(Clamp01(r*s), Clamp01(g*s), Clamp01(b*s))
}

func (c RGB) Lab() Lab {
	r, g, b := toLinear(c)
	x := 0.4124564*r + 0.3575761*g + 0.1804375*b
	y := 0.2126729*r + 0.7151522*g + 0.0721750*b
	z := 0.0193339*r + 0.1191920*g + 0.9503041*b
	return xyzToLab(x, y, z)
}

func (c RGB) Oklab() Lab {
	r, g, b := toLinear(c)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return Lab{
		L: 0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		A: 1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		B: 0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

// NewLCh builds a color from the requested perceptual polar space and
// reduces chroma only when the requested color falls outside sRGB.
func NewLCh(space Space, l, c, h float64) RGB {
	if c < 0 {
		c = 0
	}
	for tries := 0; tries < 24; tries++ {
		var out RGB
		switch space {
		case CIELCH:
			out = cielchToRGB(l, c, h)
		default:
			out = oklchToRGB(l, c, h)
		}
		if inGamut(out) {
			return out
		}
		c *= 0.82
	}
	return RGB{Clamp01(l), Clamp01(l), Clamp01(l)}
}

func inGamut(c RGB) bool {
	const e = 1e-4
	return c.R >= -e && c.R <= 1+e && c.G >= -e && c.G <= 1+e && c.B >= -e && c.B <= 1+e
}

func (c RGB) Hex() string {
	return "#" + hexByte(c.R) + hexByte(c.G) + hexByte(c.B)
}

func hexByte(v float64) string {
	const digits = "0123456789ABCDEF"
	n := int(math.Round(Clamp01(v) * 255))
	return string([]byte{digits[n>>4], digits[n&15]})
}
