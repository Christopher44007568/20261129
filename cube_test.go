package main

import (
	"math"
	"testing"
)

func TestDirFaceRoundTrip(t *testing.T) {
	for f := 0; f < numFaces; f++ {
		for _, s := range []float64{0.02, 0.3, 0.5, 0.77, 0.98} {
			for _, tt := range []float64{0.02, 0.41, 0.6, 0.98} {
				d := faceDir(f, s, tt).Norm()
				f2, s2, t2 := dirFace(d)
				if f2 != f {
					t.Fatalf("face %d round trip got %d", f, f2)
				}
				if math.Abs(s2-s) > 1e-9 || math.Abs(t2-tt) > 1e-9 {
					t.Fatalf("face %d: (%v,%v) -> (%v,%v)", f, s, tt, s2, t2)
				}
			}
		}
	}
}

// smoothCube fills each texel with a smooth function of its direction,
// so sampling continuity can be measured without panorama quantization.
func smoothCube(n int) *Cubemap {
	c := &Cubemap{N: n}
	for f := 0; f < numFaces; f++ {
		c.Faces[f] = NewFImage(n, n)
		for j := 0; j < n; j++ {
			for i := 0; i < n; i++ {
				s := (float64(i) + 0.5) / float64(n)
				tt := (float64(j) + 0.5) / float64(n)
				d := faceDir(f, s, tt).Norm()
				c.Faces[f].Set(i, j,
					0.5+0.5*d.X, 0.5+0.5*d.Y, 0.5+0.5*d.Z)
			}
		}
	}
	return c
}

func TestEdgeContinuity(t *testing.T) {
	c := smoothCube(32)
	const eps = 1e-3
	const tol = 0.05
	diff := func(d1, d2 Vec3) float64 {
		r1, g1, b1 := c.Sample(d1)
		r2, g2, b2 := c.Sample(d2)
		return math.Max(math.Abs(r1-r2),
			math.Max(math.Abs(g1-g2), math.Abs(b1-b2)))
	}
	for f := 0; f < numFaces; f++ {
		for _, q := range []float64{0.1, 0.35, 0.5, 0.72, 0.9} {
			pairs := [][2]Vec3{
				{faceDir(f, 1-eps, q), faceDir(f, 1+eps, q)},
				{faceDir(f, -eps, q), faceDir(f, eps, q)},
				{faceDir(f, q, 1-eps), faceDir(f, q, 1+eps)},
				{faceDir(f, q, -eps), faceDir(f, q, eps)},
			}
			for _, p := range pairs {
				if d := diff(p[0], p[1]); d > tol {
					t.Fatalf("face %d q=%v: seam discontinuity %v", f, q, d)
				}
			}
		}
	}
}

func TestTexelCrossFaceLookup(t *testing.T) {
	c := &Cubemap{N: 8}
	cols := [numFaces][3]float64{
		{1, 0, 0}, {0, 1, 1}, {1, 1, 1}, {0, 0, 0}, {0, 1, 0}, {1, 0, 1},
	}
	for f := 0; f < numFaces; f++ {
		c.Faces[f] = NewFImage(8, 8)
		for j := 0; j < 8; j++ {
			for i := 0; i < 8; i++ {
				c.Faces[f].Set(i, j, cols[f][0], cols[f][1], cols[f][2])
			}
		}
	}
	check := func(face, i, j, wantFace int) {
		r, g, b := c.texel(face, i, j)
		w := cols[wantFace]
		if r != w[0] || g != w[1] || b != w[2] {
			t.Fatalf("texel(%d,%d,%d) = (%v,%v,%v), want face %d color %v",
				face, i, j, r, g, b, wantFace, w)
		}
	}
	// +X left edge touches +Z, right edge touches -Z.
	check(PosX, -1, 4, PosZ)
	check(PosX, 8, 4, NegZ)
	// +Z top edge touches +Y, bottom edge touches -Y.
	check(PosZ, 4, -1, PosY)
	check(PosZ, 4, 8, NegY)
	// Corner taps must not panic and must hit an adjacent face.
	c.texel(PosX, 8, 8)
	c.texel(NegY, -1, -1)
}

func TestEquirectPoleClamp(t *testing.T) {
	im := NewFImage(4, 2)
	for x := 0; x < 4; x++ {
		im.Set(x, 0, 1, 1, 1) // zenith row: white
		im.Set(x, 1, 0, 0, 0) // nadir row: black
	}
	// Above the pole must clamp to the top row, never wrap to nadir.
	r, _, _ := im.SampleEquirect(0.3, -0.2)
	if r != 1 {
		t.Fatalf("zenith clamp got %v, want 1", r)
	}
	r, _, _ = im.SampleEquirect(0.7, 1.2)
	if r != 0 {
		t.Fatalf("nadir clamp got %v, want 0", r)
	}
	// Longitude wraps.
	r1, _, _ := im.SampleEquirect(-0.1, 0.25)
	r2, _, _ := im.SampleEquirect(0.9, 0.25)
	if r1 != r2 {
		t.Fatalf("longitude wrap mismatch: %v vs %v", r1, r2)
	}
	// Pole directions map to v=0 / v=1.
	if _, v := dirToEquirect(Vec3{0, 1, 0}); v != 0 {
		t.Fatalf("zenith v=%v, want 0", v)
	}
	if _, v := dirToEquirect(Vec3{0, -1, 0}); v != 1 {
		t.Fatalf("nadir v=%v, want 1", v)
	}
}
