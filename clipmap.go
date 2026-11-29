package main

import "math"

// Vec3 is a world-space vector. Y is up.
type Vec3 struct{ X, Y, Z float64 }

func (a Vec3) sub(b Vec3) Vec3 { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) cross(b Vec3) Vec3 {
	return Vec3{
		a.Y*b.Z - a.Z*b.Y,
		a.Z*b.X - a.X*b.Z,
		a.X*b.Y - a.Y*b.X,
	}
}
func (a Vec3) normalized() Vec3 {
	l := math.Hypot(math.Hypot(a.X, a.Y), a.Z)
	if l == 0 {
		return a
	}
	return Vec3{a.X / l, a.Y / l, a.Z / l}
}

// Vertex carries everything the software rasterizer needs.
type Vertex struct {
	Pos    Vec3
	Normal Vec3
	Col    RGB
	Skirt  bool
}

// Triangle stores global vertex indices.
type Triangle struct{ V [3]int }

// Seam describes one cross-level boundary edge for crack diagnostics.
type Seam struct {
	Level     int
	A, B, Mid Vec3 // coarse edge endpoints and the fine midpoint vertex
	Gap       float64
}

// Level is one ring of the clipmap. Grid holds top-surface vertex indices.
type Level struct {
	Index   int
	Spacing float64
	Half    int
	Grid    [][]int
}

// Clipmap is the full multi-level terrain mesh around a camera center.
type Clipmap struct {
	Levels      []Level
	Vertices    []Vertex
	Triangles   []Triangle
	Seams       []Seam
	Center      Vec3
	SkirtDepth  float64
	MaxGap      float64
	BaseSpacing float64
	HasSkirts   bool
	heightFn    func(x, z float64) float64
}

const gridHalf = 8 // 17x17 vertices per level, 16x16 cells

// snapCenter aligns the center to the coarsest lattice so every level's
// inner hole exactly coincides with the next finer level's outer rim.
func snapCenter(cx, cz, coarsest float64) (float64, float64) {
	return math.Round(cx/coarsest) * coarsest, math.Round(cz/coarsest) * coarsest
}

// BuildClipmap constructs levels whose rings do not overlap: level 0 is a
// full fine square; every coarser level omits the inner region covered by the
// finer level. When withSkirts is true each level's outer rim drops a skirt.
func BuildClipmap(t *Terrain, cx, cz float64, levelCount int, baseSpacing float64, withSkirts bool) *Clipmap {
	coarsest := baseSpacing * float64(int(1)<<(levelCount-1))
	cx, cz = snapCenter(cx, cz, coarsest)

	cm := &Clipmap{
		Center:      Vec3{cx, 0, cz},
		BaseSpacing: baseSpacing,
		HasSkirts:   withSkirts,
		heightFn:    t.Height,
	}

	cm.analyzeSeams(t, cx, cz, levelCount, baseSpacing)
	if withSkirts {
		cm.SkirtDepth = cm.MaxGap*1.5 + 0.5
	}

	for i := 0; i < levelCount; i++ {
		cm.buildLevel(t, i, baseSpacing*float64(int(1)<<i), cx, cz, withSkirts)
	}
	if withSkirts {
		for i := 0; i < levelCount-1; i++ {
			lvl := cm.Levels[i]
			cm.addInnerSkirt(lvl.Grid, len(lvl.Grid))
		}
	}
	return cm
}

func (cm *Clipmap) addVertex(v Vertex) int {
	cm.Vertices = append(cm.Vertices, v)
	return len(cm.Vertices) - 1
}

// TerrainHeightAt exposes the shared world-space height function through a
// built clipmap, used by tests to prove frame-independent elevation.
func (cm *Clipmap) TerrainHeightAt(x, z float64) float64 {
	return cm.heightFn(x, z)
}

func (cm *Clipmap) addTri(a, b, c int) {
	cm.Triangles = append(cm.Triangles, Triangle{[3]int{a, b, c}})
}

func (cm *Clipmap) buildLevel(t *Terrain, index int, spacing, cx, cz float64, withSkirts bool) {
	n := gridHalf*2 + 1
	grid := make([][]int, n)
	for j := 0; j < n; j++ {
		grid[j] = make([]int, n)
		for k := 0; k < n; k++ {
			x := cx + float64(j-gridHalf)*spacing
			z := cz + float64(k-gridHalf)*spacing
			grid[j][k] = cm.addVertex(Vertex{
				Pos: Vec3{x, t.Height(x, z), z},
				Col: TerrainColor(t, x, z),
			})
		}
	}
	cm.Levels = append(cm.Levels, Level{index, spacing, gridHalf, grid})

	// Emit surface cells. Coarser levels skip the inner covered region.
	for j := 0; j < n-1; j++ {
		for k := 0; k < n-1; k++ {
			if index > 0 && j >= gridHalf/2 && j < gridHalf+gridHalf/2 &&
				k >= gridHalf/2 && k < gridHalf+gridHalf/2 {
				continue
			}
			a := grid[j][k]
			b := grid[j+1][k]
			c := grid[j+1][k+1]
			d := grid[j][k+1]
			cm.addTri(a, c, b)
			cm.addTri(a, d, c)
		}
	}

	if withSkirts {
		cm.addOuterSkirt(grid, n)
	}
}

// addOuterSkirt hangs a wall from the level's outer perimeter. It drops
// outward and below the measured worst T-junction gap, sealing the world edge.
func (cm *Clipmap) addOuterSkirt(grid [][]int, n int) {
	type edge struct{ a, b int }
	var edges []edge
	for j := 0; j < n-1; j++ {
		edges = append(edges, edge{grid[j][0], grid[j+1][0]})
		edges = append(edges, edge{grid[j+1][n-1], grid[j][n-1]})
	}
	for k := 0; k < n-1; k++ {
		edges = append(edges, edge{grid[n-1][k], grid[n-1][k+1]})
		edges = append(edges, edge{grid[0][k+1], grid[0][k]})
	}

	depth := cm.SkirtDepth
	// A tiny outward nudge keeps the wall from z-fighting the adjacent ring.
	for _, e := range edges {
		pa := cm.Vertices[e.a].Pos
		pb := cm.Vertices[e.b].Pos
		oa := horizontalOutward(pa, cm.Center)
		ob := horizontalOutward(pb, cm.Center)
		const slant = 0.04
		da := Vec3{pa.X + oa.X*slant, pa.Y - depth, pa.Z + oa.Z*slant}
		db := Vec3{pb.X + ob.X*slant, pb.Y - depth, pb.Z + ob.Z*slant}
		na := cm.addVertex(Vertex{Pos: da, Col: colorSkirt, Skirt: true,
			Normal: Vec3{0, -1, 0}})
		nb := cm.addVertex(Vertex{Pos: db, Col: colorSkirt, Skirt: true,
			Normal: Vec3{0, -1, 0}})
		// Winding keeps the wall facing outward from the terrain surface.
		cm.addTri(e.a, nb, na)
		cm.addTri(e.a, e.b, nb)
	}
}

// addInnerSkirt seals the T-junction against the next coarser level. For
// every pair of adjacent rim vertices (the endpoints of one coarse edge), it
// inserts a plug vertex directly below the coarse-edge midpoint, lower than
// both the coarse edge and the finer midpoint vertex. Two triangles fan from
// that plug to the rim edge, closing the opening at the midpoint regardless
// of viewing angle, while the outer wall handles the vertical rim drops.
func (cm *Clipmap) addInnerSkirt(grid [][]int, n int) {
	type edge struct{ a, b int }
	var edges []edge
	for j := 0; j < n-1; j++ {
		edges = append(edges, edge{grid[j][0], grid[j+1][0]})
		edges = append(edges, edge{grid[j+1][n-1], grid[j][n-1]})
	}
	for k := 0; k < n-1; k++ {
		edges = append(edges, edge{grid[n-1][k], grid[n-1][k+1]})
		edges = append(edges, edge{grid[0][k+1], grid[0][k]})
	}

	depth := cm.SkirtDepth
	for _, e := range edges {
		pa := cm.Vertices[e.a].Pos
		pb := cm.Vertices[e.b].Pos
		mx, mz := (pa.X+pb.X)/2, (pa.Z+pb.Z)/2
		// Place the plug slightly inward (toward center) and well below the
		// coarse edge so it never peeks above the terrain.
		inward := Vec3{cm.Center.X - mx, 0, cm.Center.Z - mz}.normalized()
		const inset = 0.15
		plugY := math.Min(pa.Y, pb.Y) - depth
		plug := cm.addVertex(Vertex{
			Pos:    Vec3{mx + inward.X*inset, plugY, mz + inward.Z*inset},
			Col:    colorSkirt,
			Skirt:  true,
			Normal: Vec3{0, -1, 0},
		})
		cm.addTri(e.a, plug, e.b)
		// A lower plug chain gives the wall thickness down to skirt depth.
		lowA := cm.addVertex(Vertex{
			Pos:    Vec3{pa.X, pa.Y - depth, pa.Z},
			Col:    colorSkirt,
			Skirt:  true,
			Normal: Vec3{0, -1, 0},
		})
		lowB := cm.addVertex(Vertex{
			Pos:    Vec3{pb.X, pb.Y - depth, pb.Z},
			Col:    colorSkirt,
			Skirt:  true,
			Normal: Vec3{0, -1, 0},
		})
		cm.addTri(e.a, lowA, plug)
		cm.addTri(plug, lowA, lowB)
		cm.addTri(plug, lowB, e.b)
	}
}

func horizontalOutward(p, center Vec3) Vec3 {
	return Vec3{p.X - center.X, 0, p.Z - center.Z}.normalized()
}

// ComputeNormals derives smooth terrain normals from surface triangles.
// Skirt triangles are excluded so wall geometry cannot flatten the terrain
// shading at the rims; skirt vertices keep their preset outward normals.
func (cm *Clipmap) ComputeNormals() {
	accum := make([]Vec3, len(cm.Vertices))
	for _, tri := range cm.Triangles {
		if cm.Vertices[tri.V[0]].Skirt || cm.Vertices[tri.V[1]].Skirt ||
			cm.Vertices[tri.V[2]].Skirt {
			continue
		}
		a := cm.Vertices[tri.V[0]].Pos
		b := cm.Vertices[tri.V[1]].Pos
		c := cm.Vertices[tri.V[2]].Pos
		n := b.sub(a).cross(c.sub(a)).normalized()
		for _, idx := range tri.V {
			accum[idx] = Vec3{accum[idx].X + n.X, accum[idx].Y + n.Y, accum[idx].Z + n.Z}
		}
	}
	for i := range cm.Vertices {
		if cm.Vertices[i].Skirt {
			continue
		}
		cm.Vertices[i].Normal = accum[i].normalized()
	}
}

// analyzeSeams walks every cross-level boundary. Each coarse edge spans two
// fine cells and has a fine vertex at its midpoint; the vertical difference
// between the coarse straight edge and that midpoint is the T-junction gap.
func (cm *Clipmap) analyzeSeams(t *Terrain, cx, cz float64, levelCount int, baseSpacing float64) {
	for fine := 0; fine < levelCount-1; fine++ {
		coarse := fine + 1
		fs := baseSpacing * float64(int(1)<<fine)
		cs := fs * 2
		lo := -gridHalf * cs // inner rim coordinates relative to center
		hi := gridHalf * cs

		emit := func(ax, az, bx, bz, mx, mz float64) {
			ha := t.Height(ax, az)
			hb := t.Height(bx, bz)
			hmFine := t.Height(mx, mz)
			hmCoarse := (ha + hb) / 2 // linear interpolation on coarse edge
			gap := math.Abs(hmFine - hmCoarse)
			if gap > cm.MaxGap {
				cm.MaxGap = gap
			}
			cm.Seams = append(cm.Seams, Seam{
				Level: coarse,
				A:     Vec3{ax, ha, az},
				B:     Vec3{bx, hb, bz},
				Mid:   Vec3{mx, hmFine, mz},
				Gap:   gap,
			})
		}

		count := gridHalf // coarse edges per boundary side
		for s := 0; s < count; s++ {
			// North/south rims, varying x.
			x0 := cx + lo + float64(s)*cs
			xm := x0 + fs
			x1 := x0 + cs
			emit(x0, cz+lo, x1, cz+lo, xm, cz+lo)
			emit(x1, cz+hi, x0, cz+hi, xm, cz+hi)
			// West/east rims, varying z.
			z0 := cz + lo + float64(s)*cs
			zm := z0 + fs
			z1 := z0 + cs
			emit(cx+lo, z1, cx+lo, z0, cx+lo, zm)
			emit(cx+hi, z0, cx+hi, z1, cx+hi, zm)
		}
	}
}
