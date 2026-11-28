package main

import (
	"image"
	"image/png"
	"math"
	"os"
)

// addGround adds a large ground quad (two triangles).
func addGround(ren *Renderer) {
	g := [3]float64{0.22, 0.32, 0.16}
	p := []V3{{-80, 0, 20}, {80, 0, 20}, {80, 0, -140}, {-80, 0, -140}}
	ren.Add(Tri{P: [3]V3{p[0], p[1], p[2]}, Col: g, Alpha: 1})
	ren.Add(Tri{P: [3]V3{p[0], p[2], p[3]}, Col: g, Alpha: 1})
}

// projectToGround casts p to y=0.02 along the light direction.
func projectToGround(p V3) V3 {
	l := Scale(LightDir, -1) // from sun toward scene
	t := (p.Y - 0.02) / (-l.Y)
	return Add(p, Scale(l, t))
}

// addShadow adds a translucent shadow proxy. Near LOD uses a canopy
// octagon fan + trunk quad (10 tris); far LOD a single blob quad +
// trunk quad (4 tris). Returns the triangle count.
func addShadow(ren *Renderer, t *Tree, detailed bool) int {
	dark := [3]float64{0.04, 0.07, 0.04}
	const alpha = 0.35
	center := Add(t.Base, V3{0, t.Height * 0.7, 0})
	n := 0

	if detailed {
		const seg = 8
		c := projectToGround(center)
		ring := make([]V3, seg)
		for i := 0; i < seg; i++ {
			a := 2 * math.Pi * float64(i) / seg
			ring[i] = projectToGround(Add(center,
				V3{math.Cos(a) * t.Radius, 0, math.Sin(a) * t.Radius}))
		}
		for i := 0; i < seg; i++ {
			ren.Add(Tri{P: [3]V3{c, ring[i], ring[(i+1)%seg]}, Col: dark, Alpha: alpha})
			n++
		}
	} else {
		c := projectToGround(center)
		r := t.Radius
		q := []V3{
			Add(c, V3{-r, 0, -r * 0.7}), Add(c, V3{r, 0, -r * 0.7}),
			Add(c, V3{r, 0, r * 0.7}), Add(c, V3{-r, 0, r * 0.7}),
		}
		ren.Add(Tri{P: [3]V3{q[0], q[1], q[2]}, Col: dark, Alpha: alpha})
		ren.Add(Tri{P: [3]V3{q[0], q[2], q[3]}, Col: dark, Alpha: alpha})
		n += 2
	}

	// Trunk shadow quad (both LODs).
	b := t.TrunkR
	top := Add(t.Base, V3{0, t.Height * 0.5, 0})
	p0 := Add(t.Base, V3{-b, 0.02, 0})
	p1 := Add(t.Base, V3{b, 0.02, 0})
	p2 := projectToGround(Add(top, V3{b, 0, 0}))
	p3 := projectToGround(Add(top, V3{-b, 0, 0}))
	ren.Add(Tri{P: [3]V3{p0, p1, p2}, Col: dark, Alpha: alpha})
	ren.Add(Tri{P: [3]V3{p0, p2, p3}, Col: dark, Alpha: alpha})
	return n + 2
}

func savePNG(path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}
