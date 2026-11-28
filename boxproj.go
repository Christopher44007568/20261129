package main

// proxyFade is the distance (in world units) over which parallax correction
// fades out when the shading point lies outside the proxy box. Fading
// instead of hard-switching keeps the corrected/uncorrected boundary smooth.
const proxyFade = 0.75

// insideBox reports whether p lies inside (or on) the box.
func insideBox(p, bmin, bmax Vec3) bool {
	return p.X >= bmin.X && p.X <= bmax.X &&
		p.Y >= bmin.Y && p.Y <= bmax.Y &&
		p.Z >= bmin.Z && p.Z <= bmax.Z
}

// outsideDist returns 0 for points inside the box, otherwise the distance
// from p to the nearest point on the box surface.
func outsideDist(p, bmin, bmax Vec3) float64 {
	dx := maxf(bmin.X-p.X, 0) + maxf(p.X-bmax.X, 0)
	dy := maxf(bmin.Y-p.Y, 0) + maxf(p.Y-bmax.Y, 0)
	dz := maxf(bmin.Z-p.Z, 0) + maxf(p.Z-bmax.Z, 0)
	return maxf(dx, maxf(dy, dz))
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func minf(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func safeInv(x float64) float64 {
	if x > 1e-12 {
		return 1 / x
	}
	if x < -1e-12 {
		return 1 / x
	}
	return 1e30
}

// rayBox intersects a ray with an AABB. It returns the parametric distance
// to the relevant box face: the exit face when p is inside, the entry face
// when p is outside and the ray reaches the box.
func rayBox(p, r, bmin, bmax Vec3) (float64, bool) {
	ix, iy, iz := safeInv(r.X), safeInv(r.Y), safeInv(r.Z)
	t1x, t2x := (bmin.X-p.X)*ix, (bmax.X-p.X)*ix
	t1y, t2y := (bmin.Y-p.Y)*iy, (bmax.Y-p.Y)*iy
	t1z, t2z := (bmin.Z-p.Z)*iz, (bmax.Z-p.Z)*iz
	tnear := maxf(minf(t1x, t2x), maxf(minf(t1y, t2y), minf(t1z, t2z)))
	tfar := minf(maxf(t1x, t2x), minf(maxf(t1y, t2y), maxf(t1z, t2z)))
	if tfar < 1e-6 || tnear > tfar {
		return 0, false
	}
	if tnear > 0 {
		return tnear, true
	}
	return tfar, true
}

// boxProject maps a reflection ray to a parallax-corrected cubemap
// direction. The ray is intersected with the proxy box and the hit point is
// re-centered on the cubemap capture position. When the shading point lies
// outside the proxy (or the ray misses the box entirely) the result blends
// back to the plain reflection direction, so the transition never cuts hard
// and a camera crossing the proxy boundary never sees black.
func boxProject(p, r, bmin, bmax, center Vec3) Vec3 {
	rn := r.Norm()
	w := 1 - clamp01(outsideDist(p, bmin, bmax)/proxyFade)
	t, ok := rayBox(p, rn, bmin, bmax)
	if !ok || w <= 0 {
		return rn
	}
	hit := p.Add(rn.Mul(t))
	corrected := hit.Sub(center).Norm()
	return lerpV(rn, corrected, w).Norm()
}
