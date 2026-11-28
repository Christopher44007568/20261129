package main

import "math"

// Pt is a 2D screen-space point.
type Pt struct {
	X, Y float64
}

// Face describes one concrete surface polygon.
//
// Slope is the physical surface steepness in degrees: 0 is horizontal,
// 90 is vertical. Hanging marks an overhanging vertical face whose center
// can never grow moss because no moisture can linger there.
type Face struct {
	ID      int
	Poly    []Pt
	Slope   float64
	Hanging bool
	Elev    func(x, y float64) float64
	Tint    [3]float64
}

// Surface stores per-pixel geometric attributes for one rendered frame.
type Surface struct {
	W, H  int
	face  []int
	slope []float64
	edge  []float64
	elev  []float64
	faces map[int]*Face
}

func NewSurface(w, h int) *Surface {
	n := w * h
	return &Surface{
		W:     w,
		H:     h,
		face:  make([]int, n),
		slope: make([]float64, n),
		edge:  make([]float64, n),
		elev:  make([]float64, n),
		faces: map[int]*Face{},
	}
}

func (s *Surface) idx(x, y int) int { return y*s.W + x }

func (s *Surface) FaceAt(x, y int) int {
	if x < 0 || y < 0 || x >= s.W || y >= s.H {
		return -1
	}
	return s.face[s.idx(x, y)]
}

func (s *Surface) Face(id int) *Face { return s.faces[id] }

// Add rasterizes a face. When faces overlap, the first face written wins,
// which keeps every later effect strictly inside its own geometry.
func (s *Surface) Add(f *Face) {
	s.faces[f.ID] = f
	minX, minY, maxX, maxY := bounds(f.Poly)
	for py := minY; py <= maxY; py++ {
		for px := minX; px <= maxX; px++ {
			cx, cy := float64(px)+0.5, float64(py)+0.5
			if !inside(f.Poly, cx, cy) {
				continue
			}
			i := s.idx(px, py)
			if s.face[i] != 0 {
				continue
			}
			s.face[i] = f.ID
			s.slope[i] = f.Slope
			s.edge[i] = edgeDistance(f.Poly, cx, cy)
			if f.Elev != nil {
				s.elev[i] = f.Elev(cx, cy)
			}
		}
	}
}

func bounds(p []Pt) (minX, minY, maxX, maxY int) {
	minX, minY = 1<<30, 1<<30
	maxX, maxY = -(1 << 30), -(1 << 30)
	for _, q := range p {
		minX = minInt(minX, int(math.Floor(q.X)))
		minY = minInt(minY, int(math.Floor(q.Y)))
		maxX = maxInt(maxX, int(math.Ceil(q.X)))
		maxY = maxInt(maxY, int(math.Ceil(q.Y)))
	}
	return
}

// inside uses ray casting so it works for any simple polygon.
func inside(p []Pt, x, y float64) bool {
	hit := false
	for i, j := 0, len(p)-1; i < len(p); j, i = i, i+1 {
		a, b := p[j], p[i]
		if (a.Y > y) != (b.Y > y) &&
			x < (b.X-a.X)*(y-a.Y)/(b.Y-a.Y)+a.X {
			hit = !hit
		}
	}
	return hit
}

func edgeDistance(p []Pt, x, y float64) float64 {
	best := math.Inf(1)
	for i, j := 0, len(p)-1; i < len(p); j, i = i, i+1 {
		best = math.Min(best, distToSegment(x, y, p[j], p[i]))
	}
	return best
}

func distToSegment(px, py float64, a, b Pt) float64 {
	vx, vy := b.X-a.X, b.Y-a.Y
	wx, wy := px-a.X, py-a.Y
	l := vx*vx + vy*vy
	t := 0.0
	if l > 0 {
		t = (wx*vx + wy*vy) / l
		t = math.Max(0, math.Min(1, t))
	}
	dx, dy := wx-t*vx, wy-t*vy
	return math.Sqrt(dx*dx + dy*dy)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
