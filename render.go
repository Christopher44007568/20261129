package main

import (
	"math"
	"sort"
)

const (
	clsHidden = iota
	clsSecondary
	clsPrimary
)

type Camera struct {
	Right, Up, Dir Vec3
	Scale          float64
	CX, CY         float64
}

func (cam *Camera) project(p Vec3) (x, y, depth float64) {
	return cam.CX + p.Dot(cam.Right)*cam.Scale,
		cam.CY - p.Dot(cam.Up)*cam.Scale,
		p.Dot(cam.Dir)
}

type seg struct {
	x0, y0, x1, y1 float64
	depth          float64
	class          int
	tint           Color
}

func rayHit(o, d Vec3, tris [][3]Vec3) bool {
	for _, t := range tris {
		e1 := t[1].Sub(t[0])
		e2 := t[2].Sub(t[0])
		pv := d.Cross(e2)
		det := e1.Dot(pv)
		if det > -1e-12 && det < 1e-12 {
			continue
		}
		inv := 1 / det
		tv := o.Sub(t[0])
		u := tv.Dot(pv) * inv
		if u < -1e-9 || u > 1+1e-9 {
			continue
		}
		qv := tv.Cross(e1)
		v := d.Dot(qv) * inv
		if v < -1e-9 || u+v > 1+1e-9 {
			continue
		}
		if e2.Dot(qv)*inv > 1e-6 {
			return true
		}
	}
	return false
}

func viewBasis() (right, up, dir Vec3) {
	dir = V(-0.62, 0.62, -0.48).Norm()
	right = dir.Cross(V(0, 0, 1)).Norm()
	up = right.Cross(dir).Norm()
	return
}

func fitCamera(w, h int, parts []*Part, offs []Vec3) Camera {
	right, up, dir := viewBasis()
	cam := Camera{Right: right, Up: up, Dir: dir}
	minX, maxX := math.Inf(1), math.Inf(-1)
	minY, maxY := math.Inf(1), math.Inf(-1)
	for i, p := range parts {
		for _, v := range p.Mesh.Verts {
			wp := v.Add(p.Pos).Add(offs[i])
			x := wp.Dot(right)
			y := wp.Dot(up)
			minX = math.Min(minX, x)
			maxX = math.Max(maxX, x)
			minY = math.Min(minY, y)
			maxY = math.Max(maxY, y)
		}
	}
	margin := 70.0
	sx := (float64(w) - 2*margin) / (maxX - minX)
	sy := (float64(h) - 2*margin) / (maxY - minY)
	cam.Scale = math.Min(sx, sy)
	cam.CX = float64(w)/2 - (minX+maxX)/2*cam.Scale
	cam.CY = float64(h)/2 + (minY+maxY)/2*cam.Scale
	return cam
}

func collectSegs(parts []*Part, offs []Vec3, cam *Camera) []seg {
	world := make([][]Vec3, len(parts))
	tris := make([][][3]Vec3, len(parts))
	for i, p := range parts {
		off := p.Pos.Add(offs[i])
		wv := make([]Vec3, len(p.Mesh.Verts))
		for j, v := range p.Mesh.Verts {
			wv[j] = v.Add(off)
		}
		world[i] = wv
		wt := make([][3]Vec3, len(p.Mesh.Tris))
		for j, t := range p.Mesh.Tris {
			wt[j] = [3]Vec3{t[0].Add(off), t[1].Add(off), t[2].Add(off)}
		}
		tris[i] = wt
	}
	const K = 24
	eps := 0.5
	rayDir := cam.Dir.Scale(-1)
	var segs []seg
	for pi, p := range parts {
		wv := world[pi]
		for _, e := range p.Mesh.Edges {
			f0 := p.Mesh.Faces[e.F0].Normal.Dot(cam.Dir) < 0
			f1 := !f0
			if e.F1 >= 0 {
				f1 = p.Mesh.Faces[e.F1].Normal.Dot(cam.Dir) < 0
			}
			silhouette := f0 != f1
			if !e.Sharp && !silhouette {
				continue
			}
			a, b := wv[e.A], wv[e.B]
			occ := make([]bool, K)
			for k := 0; k < K; k++ {
				s := (float64(k) + 0.5) / K
				pt := a.Add(b.Sub(a).Scale(s))
				o := pt.Add(rayDir.Scale(eps))
				for pj := range parts {
					if rayHit(o, rayDir, tris[pj]) {
						occ[k] = true
						break
					}
				}
			}
			k := 0
			for k < K {
				j := k
				for j+1 < K && occ[j+1] == occ[k] {
					j++
				}
				s0 := float64(k) / K
				s1 := float64(j+1) / K
				pa := a.Add(b.Sub(a).Scale(s0))
				pb := a.Add(b.Sub(a).Scale(s1))
				x0, y0, _ := cam.project(pa)
				x1, y1, _ := cam.project(pb)
				mid := a.Add(b.Sub(a).Scale((s0 + s1) / 2))
				_, _, dep := cam.project(mid)
				class := clsHidden
				if !occ[k] {
					if silhouette {
						class = clsPrimary
					} else {
						class = clsSecondary
					}
				}
				segs = append(segs, seg{x0, y0, x1, y1, dep, class, p.Tint})
				k = j + 1
			}
		}
	}
	return segs
}

var (
	colPrimary   = RGB(0.94, 0.97, 1.00)
	colSecondary = RGB(0.58, 0.76, 0.95)
	colHidden    = RGBA(0.46, 0.72, 1.00, 0.95)
	colCenter    = RGBA(1.00, 0.76, 0.34, 0.60)
)

func depthLevels(segs []seg) (dmin, dmax float64) {
	dmin, dmax = math.Inf(1), math.Inf(-1)
	for _, s := range segs {
		dmin = math.Min(dmin, s.depth)
		dmax = math.Max(dmax, s.depth)
	}
	if dmax-dmin < 1e-9 {
		dmax = dmin + 1
	}
	return
}

func quantDepth(depth, dmin, dmax float64) float64 {
	t := (depth - dmin) / (dmax - dmin)
	return math.Round(t*5) / 5
}

func drawSegs(c *Canvas, segs []seg, ss float64) {
	dmin, dmax := depthLevels(segs)
	for class := clsHidden; class <= clsPrimary; class++ {
		var group []seg
		for _, s := range segs {
			if s.class == class {
				group = append(group, s)
			}
		}
		sort.Slice(group, func(i, j int) bool { return group[i].depth > group[j].depth })
		for _, s := range group {
			q := quantDepth(s.depth, dmin, dmax)
			switch class {
			case clsPrimary:
				v := 1.0 - 0.26*q
				col := colPrimary.Scale(v)
				col.R *= s.tint.R
				col.G *= s.tint.G
				col.B *= s.tint.B
				c.line(s.x0, s.y0, s.x1, s.y1, 3.0*ss, col)
			case clsSecondary:
				v := 0.78 - 0.24*q
				col := colSecondary.Scale(v)
				col.R *= s.tint.R
				col.G *= s.tint.G
				col.B *= s.tint.B
				c.line(s.x0, s.y0, s.x1, s.y1, 1.6*ss, col)
			default:
				v := 0.74 - 0.26*q
				col := colHidden.Scale(v)
				c.dashLine(s.x0, s.y0, s.x1, s.y1, 1.2*ss, col,
					[]float64{8 * ss, 5 * ss})
			}
		}
	}
}

func drawCenterline(c *Canvas, cam *Camera, ss float64) {
	x0, y0, _ := cam.project(V(0, 0, -46))
	x1, y1, _ := cam.project(V(0, 0, 300))
	c.dashLine(x0, y0, x1, y1, 1.0*ss, colCenter,
		[]float64{16 * ss, 5 * ss, 3 * ss, 5 * ss})
}

func drawTags(c *Canvas, parts []*Part, offs []Vec3, cam *Camera, ss float64) {
	labelCol := RGB(1.0, 0.82, 0.45)
	leaderCol := RGBA(1.0, 0.82, 0.45, 0.75)
	type tag struct {
		ax, ay, lx, ly float64
		name           string
	}
	var tags []tag
	for i, p := range parts {
		if p.Tag == "" {
			continue
		}
		anchor := p.Pos.Add(offs[i])
		ax, ay, _ := cam.project(anchor)
		tags = append(tags, tag{ax, ay, ax + 90*ss, ay - 8*ss, p.Tag})
	}
	sort.Slice(tags, func(i, j int) bool { return tags[i].ly < tags[j].ly })
	for i := 1; i < len(tags); i++ {
		if tags[i].ly-tags[i-1].ly < 20*ss {
			tags[i].ly = tags[i-1].ly + 20*ss
		}
	}
	for _, t := range tags {
		ax, ay := t.ax, t.ay
		ly := t.ly
		tw := textWidth(t.name, 2*ss)
		lx := t.ax + 90*ss
		endX := lx - 6*ss
		if t.ax > float64(c.W)/2 {
			lx = t.ax - 90*ss - tw
			endX = lx + tw + 6*ss
		}
		c.disc(ax, ay, 2.2*ss, leaderCol)
		c.line(ax, ay, endX, ly+3*ss, 0.9*ss, leaderCol)
		drawText(c, lx, ly-4*ss, t.name, 2*ss, labelCol)
	}
}

func renderScene(parts []*Part, offT []float64, w, h int, ss float64) *Canvas {
	c := NewCanvas(w, h, colPaper)
	drawPaper(c, ss)
	offs := make([]Vec3, len(parts))
	for i, p := range parts {
		offs[i] = p.Explode.Scale(offT[i])
	}
	cam := fitCamera(w, h, parts, offs)
	segs := collectSegs(parts, offs, &cam)
	drawCenterline(c, &cam, ss)
	drawSegs(c, segs, ss)
	drawTags(c, parts, offs, &cam, ss)
	return c
}
