package colorfx

import "math"

// Gamut identifies a target display color volume.
type Gamut int

const (
	// Rec2020Gamut is the wide-gamut display (linear Rec.2020 RGB).
	Rec2020Gamut Gamut = iota
	// SRGBGamut is the ordinary display (linear sRGB RGB).
	SRGBGamut
)

func (g Gamut) toLab(rgb Vec3) Vec3 {
	if g == Rec2020Gamut {
		return Rec2020ToOKLab(rgb)
	}
	return SRGBToOKLab(rgb)
}

func (g Gamut) fromLab(lab Vec3) Vec3 {
	if g == Rec2020Gamut {
		return OKLabToRec2020(lab)
	}
	return OKLabToSRGB(lab)
}

// LCh is the cylindrical form of OKLab: lightness L, chroma C, hue h (radians).
type LCh struct {
	L, C, H float64
}

// OKLabToLCh converts Cartesian OKLab to LCh.
func OKLabToLCh(lab Vec3) LCh {
	return LCh{
		L: lab.X,
		C: math.Hypot(lab.Z, lab.Y),
		H: math.Atan2(lab.Z, lab.Y),
	}
}

// ToLab converts LCh back to Cartesian OKLab (L,a,b).
func (c LCh) ToLab() Vec3 {
	return Vec3{
		X: c.L,
		Y: c.C * math.Cos(c.H),
		Z: c.C * math.Sin(c.H),
	}
}

// DeltaEOK returns the OKLab color difference (scaled to a roughly 0..100 range,
// so values stay comparable to familiar dE magnitudes).
func DeltaEOK(lab1, lab2 Vec3) float64 {
	dx := (lab1.X - lab2.X) * 100
	dy := (lab1.Y - lab2.Y) * 100
	dz := (lab1.Z - lab2.Z) * 100
	return math.Hypot(math.Hypot(dx, dy), dz)
}

// Desaturate scales OKLab chroma while keeping lightness and hue. f=1 keeps the
// color, f=0 makes it achromatic. Input/output are linear RGB in gamut g.
func Desaturate(rgb Vec3, g Gamut, f float64) Vec3 {
	ch := OKLabToLCh(g.toLab(rgb))
	ch.C *= f
	return g.fromLab(ch.ToLab())
}

// CompressToGamut maps an out-of-gamut linear RGB color onto the boundary of
// gamut g at constant OKLab lightness and hue (chroma reduction by bisection).
// In-gamut colors are returned unchanged apart from a final clamp.
func CompressToGamut(rgb Vec3, g Gamut) Vec3 {
	if InDisplayGamut(rgb) {
		return ClampVec3(rgb)
	}
	lab := g.toLab(rgb)
	ch := OKLabToLCh(lab)

	inGamut := func(c float64) bool {
		probe := LCh{L: ch.L, C: c, H: ch.H}.ToLab()
		return InDisplayGamut(g.fromLab(probe))
	}

	lo, hi := 0.0, ch.C
	if inGamut(lo) == false {
		// Achromatic point must be in gamut for a valid display; guard anyway.
		return ClampVec3(g.fromLab(Vec3{X: ch.L}))
	}
	for i := 0; i < 32; i++ {
		mid := (lo + hi) * 0.5
		if inGamut(mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	out := g.fromLab(LCh{L: ch.L, C: lo, H: ch.H}.ToLab())
	return ClampVec3(out)
}
