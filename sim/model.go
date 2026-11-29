package sim

import "math"

// Grid dimensions. W covers a full longitude wrap, H runs north pole to south
// pole. Both must be even so equators and seam centers land on cell rows.
const (
	GridW = 720
	GridH = 360
)

// Surface is the discretized steel shell on which corrosion evolves.
// Indexing is row-major: idx = y*GridW + x, x wraps, y does not.
type Surface struct {
	W int
	H int

	// Static structure.
	Seal   []bool    // sealed seam cells: moisture and rust can never cross
	Damage []float64 // coating damage in [0,1] (scratches, pits, shoulders)
	Humid  []float64 // static humidity mask in [0,1]
	DownY  []float64

	// Evolving fields.
	Rust     []float64 // active oxide level in [0,1]
	Age      []float64 // accumulated weathering time once rusted, in steps
	Spalled  []bool    // rust crust flaked off, exposing pitted carbon steel
	SpallAge []float64
	Moist    []float64 // dynamic moisture film in [0,1]

	// Buffers for double-buffered updates.
	rustNext  []float64
	moistNext []float64

	Rng *PCG
}

// NewSurface allocates an empty surface and builds its static structure.
func NewSurface(seed uint64) *Surface {
	n := GridW * GridH
	s := &Surface{
		W:         GridW,
		H:         GridH,
		Seal:      make([]bool, n),
		Damage:    make([]float64, n),
		Humid:     make([]float64, n),
		DownY:     make([]float64, n),
		Rust:      make([]float64, n),
		Age:       make([]float64, n),
		Spalled:   make([]bool, n),
		SpallAge:  make([]float64, n),
		Moist:     make([]float64, n),
		rustNext:  make([]float64, n),
		moistNext: make([]float64, n),
		Rng:       NewPCG(seed),
	}
	s.buildDirections()
	s.buildSeams()
	s.buildHumidity(seed)
	s.buildDamage(seed)
	return s
}

func (s *Surface) idx(x, y int) int { return y*s.W + x }

// Clone returns an independent deep copy used for staging snapshots. The RNG
// is deliberately shared semantically by giving the clone its own stream with
// a derived state, so snapshots never mutate the running simulation.
func (s *Surface) Clone() *Surface {
	cp := &Surface{
		W:         s.W,
		H:         s.H,
		Seal:      append([]bool(nil), s.Seal...),
		Damage:    append([]float64(nil), s.Damage...),
		Humid:     append([]float64(nil), s.Humid...),
		DownY:     append([]float64(nil), s.DownY...),
		Rust:      append([]float64(nil), s.Rust...),
		Age:       append([]float64(nil), s.Age...),
		Spalled:   append([]bool(nil), s.Spalled...),
		SpallAge:  append([]float64(nil), s.SpallAge...),
		Moist:     append([]float64(nil), s.Moist...),
		rustNext:  make([]float64, len(s.Rust)),
		moistNext: make([]float64, len(s.Moist)),
		Rng:       NewPCG(uint64(len(s.Rust)) ^ 0x51A1),
	}
	return cp
}

// wrapX folds longitude around the sphere.
func (s *Surface) wrapX(x int) int {
	for x < 0 {
		x += s.W
	}
	for x >= s.W {
		x -= s.W
	}
	return x
}

// LatLon returns spherical coordinates: lon in [-pi, pi], lat in [-pi/2, pi/2].
func (s *Surface) LatLon(x, y int) (lon, lat float64) {
	lon = (float64(x)+0.5)/float64(s.W)*2*math.Pi - math.Pi
	lat = math.Pi/2 - (float64(y)+0.5)/float64(s.H)*math.Pi
	return lon, lat
}

// Point maps a cell to a unit-sphere position. +Y world space is "up", so the
// southern hemisphere (negative world Y) collects draining moisture.
func (s *Surface) Point(x, y int) (px, py, pz float64) {
	lon, lat := s.LatLon(x, y)
	cl := math.Cos(lat)
	px = cl * math.Cos(lon)
	py = math.Sin(lat)
	pz = cl * math.Sin(lon)
	return px, py, pz
}

// buildDirections stores the tangent-space projection of gravity at every
// cell. Grid +y travels toward the south pole where world Y decreases, so the
// signed component is negative; its magnitude follows cos(latitude).
func (s *Surface) buildDirections() {
	for y := 0; y < s.H; y++ {
		_, lat := s.LatLon(0, y)
		south := -math.Cos(lat)
		for x := 0; x < s.W; x++ {
			i := s.idx(x, y)
			s.DownY[i] = south
		}
	}
}
