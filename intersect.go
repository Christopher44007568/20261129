package main

import "math"

// intersect finds the nearest room plane or sphere hit along the ray.
func (sc *Scene) intersect(ro, rd Vec3) (Hit, bool) {
	best := Hit{T: 1e30}
	found := false

	// Room planes: axis, plane offset, normal, wall id.
	planes := []struct {
		off float64
		n   Vec3
		id  int
	}{
		{sc.RoomMin.Y, V(0, 1, 0), 0},  // floor
		{sc.RoomMax.Y, V(0, -1, 0), 1}, // ceiling
		{sc.RoomMin.X, V(1, 0, 0), 2},  // -X
		{sc.RoomMax.X, V(-1, 0, 0), 3}, // +X
		{sc.RoomMin.Z, V(0, 0, 1), 4},  // -Z
		{sc.RoomMax.Z, V(0, 0, -1), 5}, // +Z
	}
	for i, pl := range planes {
		var roC, rdC float64
		switch i {
		case 0, 1:
			roC, rdC = ro.Y, rd.Y
		case 2, 3:
			roC, rdC = ro.X, rd.X
		default:
			roC, rdC = ro.Z, rd.Z
		}
		if math.Abs(rdC) < 1e-12 {
			continue
		}
		t := (pl.off - roC) / rdC
		if t < 1e-4 || t > best.T {
			continue
		}
		p := ro.Add(rd.Mul(t))
		if p.X < sc.RoomMin.X-1e-4 || p.X > sc.RoomMax.X+1e-4 ||
			p.Y < sc.RoomMin.Y-1e-4 || p.Y > sc.RoomMax.Y+1e-4 ||
			p.Z < sc.RoomMin.Z-1e-4 || p.Z > sc.RoomMax.Z+1e-4 {
			continue
		}
		best = Hit{T: t, P: p, N: pl.n, Mat: sc.wallMaterial(pl.id, p)}
		found = true
	}

	for _, s := range sc.Spheres {
		oc := ro.Sub(s.C)
		b := oc.Dot(rd)
		c := oc.Dot(oc) - s.R*s.R
		disc := b*b - c
		if disc < 0 {
			continue
		}
		sq := math.Sqrt(disc)
		t := -b - sq
		if t < 1e-4 {
			t = -b + sq
		}
		if t < 1e-4 || t > best.T {
			continue
		}
		p := ro.Add(rd.Mul(t))
		n := p.Sub(s.C).Mul(1 / s.R)
		best = Hit{T: t, P: p, N: n, Mat: s.Mat}
		found = true
	}
	return best, found
}

// occluded reports whether anything blocks the segment toward a light.
func (sc *Scene) occluded(ro, rd Vec3, maxDist float64) bool {
	h, ok := sc.intersect(ro, rd)
	return ok && h.T < maxDist
}

// shadeDirect computes emissive plus Lambertian direct lighting with hard
// shadow rays and a small ambient term.
func (sc *Scene) shadeDirect(h Hit) Vec3 {
	if h.Mat.Emissive.X > 0 || h.Mat.Emissive.Y > 0 || h.Mat.Emissive.Z > 0 {
		return h.Mat.Emissive
	}
	out := h.Mat.Color.MulV(sc.Ambient)
	for _, l := range sc.Lights {
		toL := l.Pos.Sub(h.P)
		d2 := toL.Dot(toL)
		dist := math.Sqrt(d2)
		ldir := toL.Mul(1 / dist)
		ndl := h.N.Dot(ldir)
		if ndl <= 0 {
			continue
		}
		if sc.occluded(h.P.Add(h.N.Mul(1e-4)), ldir, dist-1e-3) {
			continue
		}
		out = out.Add(h.Mat.Color.MulV(l.Color).Mul(ndl / d2))
	}
	return out
}

// shadeReflective combines direct lighting with a parallax-corrected
// cubemap reflection weighted by Schlick fresnel.
func (sc *Scene) shadeReflective(h Hit, rd Vec3, cube *Cubemap) Vec3 {
	base := sc.shadeDirect(h)
	m := h.Mat
	if m.Reflectivity <= 0 {
		return base
	}
	cosT := clamp01(rd.Neg().Dot(h.N))
	fres := m.F0 + (1-m.F0)*math.Pow(1-cosT, 5)
	k := m.Reflectivity * fres
	rdir := reflect(rd, h.N)
	origin := h.P.Add(h.N.Mul(1e-4))
	pdir := boxProject(origin, rdir, sc.ProxyMin, sc.ProxyMax, sc.ProbeCenter)
	refl := cube.SampleDir(pdir, m.Roughness).MulV(m.Tint)
	return base.Mul(1 - k).Add(refl.Mul(k))
}
