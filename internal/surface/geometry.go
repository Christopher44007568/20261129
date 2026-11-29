package surface

import "math"

// Groove is a pressed trench represented by a dense polyline.
type Groove struct {
	Points []Vec2  // dense centerline samples
	Width  float64 // flat-bottom half width
	Depth  float64 // vertical depth of the trough
	Burr   float64 // height of the displaced rim burr
	// cumulative arc length at each polyline sample
	arc []float64
}

// GrooveQuery describes the relationship of a point to the nearest groove.
type GrooveQuery struct {
	Dist     float64 // unsigned distance to centerline
	Normal   Vec2    // unit normal pointing from centerline toward the point
	Tangent  Vec2    // centerline tangent at nearest sample
	Arc      float64 // arc length of nearest sample
	Width    float64
	Depth    float64
	Burr     float64
	Hit      bool
	GrooveID int
}

// Scratch is a single fine directional abrasion segment.
type Scratch struct {
	A, B   Vec2
	Width  float64 // half width of the V cut
	Depth  float64 // depth of the cut
	Raised float64 // height of the burr ridge thrown up beside the cut
	Phase  float64 // per-scratch jaggedness phase
	Jag    float64 // lateral jaggedness amplitude
	Dir2D  Vec2    // unit direction A -> B
}

// ScratchQuery is the closest scratch contribution at a point.
type ScratchQuery struct {
	Dist   float64 // perpendicular distance to segment
	T      float64 // parametric position along segment [0,1]
	Seg    *Scratch
	Hit    bool
	Inside bool // within the cut width
}

const (
	domainSize = 1024.0
	hashCell   = 96.0
)

// BuildGrooves constructs two parallel, pressed S-shaped trenches.
func BuildGrooves() []*Groove {
	centers := []float64{300, 440}
	grooves := make([]*Groove, 0, len(centers))
	for gi, cy := range centers {
		pts := make([]Vec2, 0, 220)
		const samples = 220
		for i := 0; i <= samples; i++ {
			t := float64(i) / samples
			x := -160 + t*(domainSize+320)
			// S-curve: roughly 1.5 periods across the plate with a mild drift.
			y := cy + 250*math.Sin(t*3*math.Pi-math.Pi*0.55) + 70*t
			pts = append(pts, Vec2{x, y})
		}
		g := &Groove{
			Points: pts,
			Width:  30,
			Depth:  0.6,
			Burr:   0.18,
		}
		if gi == 1 {
			g.Width = 27
			g.Depth = 0.54
		}
		g.arc = make([]float64, len(pts))
		for i := 1; i < len(pts); i++ {
			g.arc[i] = g.arc[i-1] + pts[i].Sub(pts[i-1]).Len()
		}
		grooves = append(grooves, g)
	}
	return grooves
}

func segmentInfo(p, a, b Vec2) (dist, t float64, closest Vec2) {
	ab := b.Sub(a)
	l2 := ab.Dot(ab)
	t = clamp(p.Sub(a).Dot(ab)/l2, 0, 1)
	closest = a.Add(ab.Scale(t))
	d := p.Sub(closest)
	return d.Len(), t, closest
}

// SpatialHash accelerates nearest-segment queries for grooves and scratches.
type SpatialHash struct {
	cell    float64
	grooves []*Groove
	gCells  map[uint64][]int // cell -> groove polyline segment indices (global id)
	gSegOf  []int            // global segment id -> groove index
	scratch []*Scratch
	sCells  map[uint64][]int
}

func cellKey(cx, cy int) uint64 {
	return uint64(uint32(cx))<<32 | uint64(uint32(cy))
}

// BuildSpatialHash hashes every polyline segment and every scratch segment.
func BuildSpatialHash(grooves []*Groove, scratches []*Scratch) *SpatialHash {
	h := &SpatialHash{
		cell:    hashCell,
		grooves: grooves,
		gCells:  map[uint64][]int{},
		sCells:  map[uint64][]int{},
		scratch: scratches,
	}
	gid := 0
	for gi, g := range grooves {
		for i := 0; i+1 < len(g.Points); i++ {
			h.gSegOf = append(h.gSegOf, gi)
			h.insertLine(g.Points[i], g.Points[i+1], func(k uint64) {
				h.gCells[k] = append(h.gCells[k], gid)
			})
			gid++
		}
	}
	for si, s := range scratches {
		pad := s.Width + s.Jag + 8
		h.insertLinePad(s.A, s.B, pad, func(k uint64) {
			h.sCells[k] = append(h.sCells[k], si)
		})
	}
	return h
}

func (h *SpatialHash) insertLine(a, b Vec2, add func(uint64)) {
	h.insertLinePad(a, b, 4, add)
}

func (h *SpatialHash) insertLinePad(pa, pb Vec2, pad float64, add func(uint64)) {
	x0 := int(math.Floor((math.Min(pa.X, pb.X) - pad) / h.cell))
	x1 := int(math.Floor((math.Max(pa.X, pb.X) + pad) / h.cell))
	y0 := int(math.Floor((math.Min(pa.Y, pb.Y) - pad) / h.cell))
	y1 := int(math.Floor((math.Max(pa.Y, pb.Y) + pad) / h.cell))
	for cx := x0; cx <= x1; cx++ {
		for cy := y0; cy <= y1; cy++ {
			add(cellKey(cx, cy))
		}
	}
}
