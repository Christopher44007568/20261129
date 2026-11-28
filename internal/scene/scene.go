package scene

import (
	"math"
	"sort"
)

// Layer tags the semantic role of a scene pixel. The render pipeline treats
// key layers (route / warning) differently from ordinary background layers.
type Layer uint8

const (
	LayerBackground Layer = iota
	LayerPaper
	LayerWater
	LayerPark
	LayerUrban
	LayerRoadMinor
	LayerGlare
	LayerRouteEdge
	LayerRouteCore
	LayerWarningEdge
	LayerWarningFill
	LayerPanel
)

// IsKey reports whether a layer belongs to the protected route / warning set.
func (l Layer) IsKey() bool {
	switch l {
	case LayerRouteEdge, LayerRouteCore, LayerWarningEdge, LayerWarningFill:
		return true
	default:
		return false
	}
}

// IsWarning reports whether a layer is a warning marker.
func (l Layer) IsWarning() bool {
	return l == LayerWarningEdge || l == LayerWarningFill
}

// Pixel is one supersampled scene sample: semantic layer plus absolute
// linear-light Rec.2020 color expressed in cd/m^2 (nits).
type Pixel struct {
	Layer Layer
	R     float64
	G     float64
	B     float64
}

// Scene is the resolution-independent, device-neutral map description.
type Scene struct {
	W, H  int // supersampled dimensions (2x the output resolution)
	Pix   []Pixel
	Scale int // supersampling factor
}

// Width returns the output (downsampled) width.
func (s *Scene) Width() int { return s.W / s.Scale }

// Height returns the output (downsampled) height.
func (s *Scene) Height() int { return s.H / s.Scale }

func (s *Scene) set(x, y int, l Layer, r, g, b float64) {
	if x < 0 || y < 0 || x >= s.W || y >= s.H {
		return
	}
	s.Pix[y*s.W+x] = Pixel{Layer: l, R: r, G: g, B: b}
}

// nits converts a normalized linear Rec.2020 color (1.0 == SDR reference
// white) into absolute luminance units.
func nits(r, g, b, level float64) (float64, float64, float64) {
	return r * level, g * level, b * level
}

func fill(sc *Scene, l Layer, r, g, b float64) {
	for i := range sc.Pix {
		sc.Pix[i] = Pixel{Layer: l, R: r, G: g, B: b}
	}
}

func fillRect(sc *Scene, x0, y0, x1, y1 int, l Layer, r, g, b float64) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			sc.set(x, y, l, r, g, b)
		}
	}
}

func fillEllipse(sc *Scene, cx, cy, rx, ry int, l Layer, r, g, b float64) {
	for y := cy - ry; y <= cy+ry; y++ {
		for x := cx - rx; x <= cx+rx; x++ {
			dx := float64(x-cx) / float64(rx)
			dy := float64(y-cy) / float64(ry)
			if dx*dx+dy*dy <= 1 {
				sc.set(x, y, l, r, g, b)
			}
		}
	}
}

func fillPolygon(sc *Scene, pts [][2]int, l Layer, r, g, b float64) {
	if len(pts) < 3 {
		return
	}
	minY, maxY := pts[0][1], pts[0][1]
	for _, p := range pts {
		minY = min(minY, p[1])
		maxY = max(maxY, p[1])
	}
	type edge struct {
		yTop, yBot int
		xAtMinY    float64
		slope      float64 // dx per dy
	}
	var edges []edge
	for i := 0; i < len(pts); i++ {
		a := pts[i]
		c := pts[(i+1)%len(pts)]
		if a[1] == c[1] {
			continue // horizontal edges are implicit
		}
		lo, hi := a, c
		if lo[1] > hi[1] {
			lo, hi = hi, lo
		}
		edges = append(edges, edge{
			yTop:    lo[1],
			yBot:    hi[1],
			xAtMinY: float64(lo[0]),
			slope:   float64(c[0]-a[0]) / float64(c[1]-a[1]),
		})
	}
	for y := minY; y <= maxY; y++ {
		var xs []float64
		for _, e := range edges {
			// Half-open rule [yTop, yBot) avoids double-painting shared vertices.
			if y >= e.yTop && y < e.yBot {
				xs = append(xs, e.xAtMinY+e.slope*float64(y-e.yTop))
			}
		}
		sort.Float64s(xs)
		for i := 0; i+1 < len(xs); i += 2 {
			x0 := int(math.Ceil(xs[i] - 0.5))
			x1 := int(math.Ceil(xs[i+1] - 0.5))
			for x := x0; x < x1; x++ {
				sc.set(x, y, l, r, g, b)
			}
		}
	}
}
