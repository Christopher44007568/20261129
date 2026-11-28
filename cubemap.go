package main

import "math"

// Cubemap stores six square faces of NxN float pixels.
type Cubemap struct {
	N     int
	Faces [numFaces]*FImage
}

// BuildCubemap converts an equirectangular panorama into a cubemap by
// sampling the panorama along each texel's direction.
func BuildCubemap(pano *FImage, n int) *Cubemap {
	c := &Cubemap{N: n}
	for f := 0; f < numFaces; f++ {
		c.Faces[f] = NewFImage(n, n)
		for j := 0; j < n; j++ {
			for i := 0; i < n; i++ {
				s := (float64(i) + 0.5) / float64(n)
				t := (float64(j) + 0.5) / float64(n)
				d := faceDir(f, s, t).Norm()
				u, v := dirToEquirect(d)
				r, g, b := pano.SampleEquirect(u, v)
				c.Faces[f].Set(i, j, r, g, b)
			}
		}
	}
	return c
}

// texel returns the color of texel (i,j) on the given face. Indices may
// fall outside [0,N-1]; in that case the texel's direction is computed
// from its out-of-range face coordinates and re-projected onto the face
// it actually belongs to. This cross-face lookup is what keeps bilinear
// filtering continuous across edges — no clamp streaks, no bright
// lines, no flipped orientation, and no flicker when the camera rotates.
func (c *Cubemap) texel(face, i, j int) (r, g, b float64) {
	n := c.N
	if i >= 0 && i < n && j >= 0 && j < n {
		return c.Faces[face].At(i, j)
	}
	s := (float64(i) + 0.5) / float64(n)
	t := (float64(j) + 0.5) / float64(n)
	d := faceDir(face, s, t).Norm()
	f2, s2, t2 := dirFace(d)
	i2 := int(math.Floor(s2 * float64(n)))
	j2 := int(math.Floor(t2 * float64(n)))
	if i2 < 0 {
		i2 = 0
	}
	if i2 > n-1 {
		i2 = n - 1
	}
	if j2 < 0 {
		j2 = 0
	}
	if j2 > n-1 {
		j2 = n - 1
	}
	return c.Faces[f2].At(i2, j2)
}

// Sample bilinearly samples the cubemap along direction d. Filtering is
// seamless across face boundaries because texel() resolves out-of-range
// taps through the neighbouring face.
func (c *Cubemap) Sample(d Vec3) (r, g, b float64) {
	face, s, t := dirFace(d.Norm())
	n := float64(c.N)
	x := s*n - 0.5
	y := t*n - 0.5
	i0 := int(math.Floor(x))
	j0 := int(math.Floor(y))
	fx := x - float64(i0)
	fy := y - float64(j0)
	c00r, c00g, c00b := c.texel(face, i0, j0)
	c10r, c10g, c10b := c.texel(face, i0+1, j0)
	c01r, c01g, c01b := c.texel(face, i0, j0+1)
	c11r, c11g, c11b := c.texel(face, i0+1, j0+1)
	lerp := func(a, b, f float64) float64 { return a + (b-a)*f }
	r = lerp(lerp(c00r, c10r, fx), lerp(c01r, c11r, fx), fy)
	g = lerp(lerp(c00g, c10g, fx), lerp(c01g, c11g, fx), fy)
	b = lerp(lerp(c00b, c10b, fx), lerp(c01b, c11b, fx), fy)
	return r, g, b
}
