package main

import (
	"math"
	"math/rand"
)

// Tri is a render triangle. If Tex is non-nil the triangle is an impostor
// fragment: UV is interpolated and the texture supplies alpha and color.
type Tri struct {
	P     [3]V3
	Col   [3]float64
	Alpha float64
	UV    [3][2]float64
	Tex   *ImpostorTex
}

func (t Tri) Normal() V3 {
	return Norm(Cross(Sub(t.P[1], t.P[0]), Sub(t.P[2], t.P[0])))
}

// Ellipse is one canopy blob of the impostor silhouette, in UV space.
type Ellipse struct{ CX, CY, RX, RY float64 }

// ImpostorTex is the procedural alpha/color texture of a far-LOD billboard.
type ImpostorTex struct {
	Ellipses            []Ellipse
	TrunkX0, TrunkX1    float64
	TrunkY1             float64
	CanopyCol, TrunkCol [3]float64
}

func (t *ImpostorTex) canopyCov(u, v float64) float64 {
	cov := 0.0
	for _, e := range t.Ellipses {
		dx := (u - e.CX) / e.RX
		dy := (v - e.CY) / e.RY
		d := dx*dx + dy*dy
		c := clamp((1-d)*6, 0, 1) // soft edge
		if c > cov {
			cov = c
		}
	}
	return cov
}

// Alpha returns silhouette coverage at (u,v); v=0 is the ground.
func (t *ImpostorTex) Alpha(u, v float64) float64 {
	a := t.canopyCov(u, v)
	if u >= t.TrunkX0 && u <= t.TrunkX1 && v <= t.TrunkY1 {
		if a < 1 {
			a = 1
		}
	}
	return a
}

// Color returns the shaded RGB at (u,v).
func (t *ImpostorTex) Color(u, v float64) (r, g, b float64) {
	cov := t.canopyCov(u, v)
	shade := 0.7 + 0.45*v // canopy lit from above
	cr := clamp(t.CanopyCol[0]*shade, 0, 1)
	cg := clamp(t.CanopyCol[1]*shade, 0, 1)
	cb := clamp(t.CanopyCol[2]*shade, 0, 1)
	r = t.TrunkCol[0]*(1-cov) + cr*cov
	g = t.TrunkCol[1]*(1-cov) + cg*cov
	b = t.TrunkCol[2]*(1-cov) + cb*cov
	return r, g, b
}

// Tree holds a near-LOD mesh plus everything needed for its impostor.
type Tree struct {
	Base   V3
	Height float64
	Radius float64 // canopy horizontal radius (world)
	TrunkR float64
	Mesh   []Tri
	Tex    *ImpostorTex
}

var (
	trunkCol  = [3]float64{0.32, 0.22, 0.13}
	canopyCol = [3]float64{0.16, 0.38, 0.12}
)

// GenTree builds a low-poly tree: tapered cylinder trunk + stacked cones.
func GenTree(base V3, height float64, rng *rand.Rand) *Tree {
	t := &Tree{
		Base:   base,
		Height: height,
		Radius: height * 0.30,
		TrunkR: height * 0.045,
	}
	green := canopyCol
	jit := 0.9 + rng.Float64()*0.25
	green[0] *= jit
	green[1] *= jit
	green[2] *= jit

	// Trunk: 6-sided tapered cylinder, two rings, plus top cap.
	const sides = 6
	y0, y1 := 0.0, height*0.5
	r0, r1 := t.TrunkR, t.TrunkR*0.6
	for i := 0; i < sides; i++ {
		a0 := 2 * math.Pi * float64(i) / sides
		a1 := 2 * math.Pi * float64(i+1) / sides
		p00 := Add(base, V3{math.Cos(a0) * r0, y0, math.Sin(a0) * r0})
		p01 := Add(base, V3{math.Cos(a1) * r0, y0, math.Sin(a1) * r0})
		p10 := Add(base, V3{math.Cos(a0) * r1, y1, math.Sin(a0) * r1})
		p11 := Add(base, V3{math.Cos(a1) * r1, y1, math.Sin(a1) * r1})
		t.Mesh = append(t.Mesh,
			Tri{P: [3]V3{p00, p01, p11}, Col: trunkCol, Alpha: 1},
			Tri{P: [3]V3{p00, p11, p10}, Col: trunkCol, Alpha: 1},
			Tri{P: [3]V3{p10, p11, Add(base, V3{0, y1, 0})}, Col: trunkCol, Alpha: 1},
		)
	}

	// Canopy: three stacked 8-sided cones. Apexes stay within Height so the
	// impostor quad (Height tall) exactly contains the near mesh silhouette.
	const csides = 8
	cones := []struct{ cy, r, h float64 }{
		{0.50, 1.0, 0.40},
		{0.66, 0.78, 0.34},
		{0.82, 0.52, 0.18},
	}
	for _, c := range cones {
		cy := c.cy * height
		r := c.r * t.Radius
		apex := Add(base, V3{0, cy + c.h*height, 0})
		for i := 0; i < csides; i++ {
			a0 := 2 * math.Pi * float64(i) / csides
			a1 := 2 * math.Pi * float64(i+1) / csides
			b0 := Add(base, V3{math.Cos(a0) * r, cy, math.Sin(a0) * r})
			b1 := Add(base, V3{math.Cos(a1) * r, cy, math.Sin(a1) * r})
			t.Mesh = append(t.Mesh, Tri{P: [3]V3{b0, b1, apex}, Col: green, Alpha: 1})
		}
	}

	// Impostor texture mirrors the mesh silhouette (trunk + 3 blobs).
	t.Tex = &ImpostorTex{
		Ellipses: []Ellipse{
			{0.5, 0.60, 0.46, 0.20},
			{0.5, 0.76, 0.36, 0.16},
			{0.5, 0.88, 0.24, 0.12},
		},
		TrunkX0:   0.5 - t.TrunkR/(2*t.Radius),
		TrunkX1:   0.5 + t.TrunkR/(2*t.Radius),
		TrunkY1:   0.5,
		CanopyCol: green,
		TrunkCol:  trunkCol,
	}
	return t
}

// ImpostorTris builds a cylindrical billboard (rotates around Y only, so the
// trunk base stays glued to its ground point). The quad spans exactly the
// near mesh's world-space bounding cylinder (2R wide, H tall, bottom at the
// trunk base), so it can never project larger than the near mesh.
func (t *Tree) ImpostorTris(cam Camera, alpha float64) []Tri {
	toCam := Sub(cam.Pos, t.Base)
	toCam.Y = 0
	toCam = Norm(toCam)
	right := Norm(Cross(V3{0, 1, 0}, toCam))
	r := Scale(right, t.Radius)
	b0 := Sub(t.Base, r)
	b1 := Add(t.Base, r)
	up := V3{0, t.Height, 0}
	t0 := Add(b0, up)
	t1 := Add(b1, up)
	mk := func(a, b, c V3, uva, uvb, uvc [2]float64) Tri {
		return Tri{P: [3]V3{a, b, c}, Alpha: alpha,
			UV: [3][2]float64{uva, uvb, uvc}, Tex: t.Tex}
	}
	return []Tri{
		mk(b0, b1, t1, [2]float64{0, 0}, [2]float64{1, 0}, [2]float64{1, 1}),
		mk(b0, t1, t0, [2]float64{0, 0}, [2]float64{1, 1}, [2]float64{0, 1}),
	}
}
