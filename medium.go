package main

import "math"

// Medium describes the optical properties of a volume: its index of
// refraction and its wavelength-dependent absorption (Beer-Lambert).
//
// When Pleo is true, the absorption depends on the ray direction relative
// to the crystal's three optical axes, which produces pleochroism: the
// transmitted colour changes with viewing direction.
type Medium struct {
	Name  string
	IOR   float64
	Pleo  bool
	Sigma Vec3 // uniform absorption coefficient (used when !Pleo)

	// Directional absorption coefficients along the local X, Y, Z axes.
	SigX, SigY, SigZ Vec3

	// Optional spatial modulation of the absorption, used for colour zoning.
	Zone func(p Vec3) float64
}

// Air is the surrounding, non-absorbing medium.
var Air = &Medium{Name: "air", IOR: 1.0}

// Absorption returns the RGB absorption coefficient for a ray travelling
// along dir (world space). The weights use squared direction components,
// matching how strongly each optical axis contributes along the path.
func (m *Medium) Absorption(dir Vec3) Vec3 {
	if !m.Pleo {
		return m.Sigma
	}
	wx := dir.X * dir.X
	wy := dir.Y * dir.Y
	wz := dir.Z * dir.Z
	w := wx + wy + wz
	if w == 0 {
		return m.SigX
	}
	sx := m.SigX.Scale(wx / w)
	sy := m.SigY.Scale(wy / w)
	sz := m.SigZ.Scale(wz / w)
	return sx.Add(sy).Add(sz)
}

// ZoneScale returns the spatial absorption multiplier at point p.
func (m *Medium) ZoneScale(p Vec3) float64 {
	if m.Zone == nil {
		return 1.0
	}
	z := m.Zone(p)
	return math.Max(0, z)
}

// Beer applies Beer-Lambert attenuation over distance d along dir.
func Beer(m *Medium, dir Vec3, d float64, p Vec3) Vec3 {
	sigma := m.Absorption(dir).Scale(m.ZoneScale(p))
	return Vec3{
		math.Exp(-sigma.X * d),
		math.Exp(-sigma.Y * d),
		math.Exp(-sigma.Z * d),
	}
}
