package surface

import "math"

// HeightField bundles the displaced surface with the mask channels needed for
// rendering and the composite mask sheet. All fields are 1024x1024 row-major.
type HeightField struct {
	N       int
	H       []float64 // final surface height
	Scratch []float64 // scratch-cut depth mask (0..1)
	Groove  []float64 // groove interior mask (0..1)
	Burr    []float64 // displaced burr / rim mask (0..1)
	DirX    []float64 // dominant feature tangent x (for direction masks)
	DirY    []float64 // dominant feature tangent y
	Noise   *HashGrid
}

func NewHeightField(n int, noise *HashGrid) *HeightField {
	sz := n * n
	return &HeightField{
		N:       n,
		H:       make([]float64, sz),
		Scratch: make([]float64, sz),
		Groove:  make([]float64, sz),
		Burr:    make([]float64, sz),
		DirX:    make([]float64, sz),
		DirY:    make([]float64, sz),
		Noise:   noise,
	}
}

func (f *HeightField) idx(x, y int) int { return y*f.N + x }

// grooveProfile evaluates one trench at a point through the spatial hash.
// Returns interior mask, burr mask, height contribution and tangent.
func grooveContrib(q GrooveQuery, noise *HashGrid, p Vec2) (inside, burr, h, tx, ty float64) {
	w := q.Width
	d := q.Dist
	// jagged rim: width and rim height undulate along the arc, with a higher
	// transverse frequency so the displaced burr stays fine rather than blocky.
	wob := noise.Fbm(q.Arc*0.06, d*0.12+3.1, 2.02, 0.5, 3)
	edge := w + wob*2.6

	inside = 1 - smoothstep(edge-3, edge+3, d)

	// raised, displaced rim burr on both shoulders of the trench.
	rimCenter := edge + 7
	rimBand := 11.0
	rimJitter := noise.Ridged(q.Arc*0.22, d*0.55+7.0, 3)
	burrShape := math.Exp(-0.5*sq((d-rimCenter)/rimBand)) * (0.55 + 0.75*rimJitter)
	burr = clamp(burrShape, 0, 1)

	// flat-bottom depression with slightly softened walls.
	trough := -q.Depth * (1 - smoothstep(edge-9, edge+2, d))
	// fine rippled tooling texture inside the pressed channel.
	ripple := noise.Fbm(p.X*0.08, p.Y*0.08, 2.0, 0.55, 3) * 0.03 * inside
	h = trough + q.Burr*burrShape + ripple
	tx, ty = q.Tangent.X, q.Tangent.Y
	return
}

func sq(x float64) float64 { return x * x }

// scratchContrib evaluates the V cut and its side burr for the nearest scratch.
func scratchContrib(q ScratchQuery, noise *HashGrid) (cut, burr, h float64) {
	s := q.Seg
	if s == nil {
		return 0, 0, 0
	}
	// taper both tips and modulate along the length so cuts are not uniform.
	taper := math.Sin(math.Pi * clamp(q.T, 0, 1))
	centerDev := s.Jag * noise.Noise2(q.T*18+s.Phase, s.Phase*0.13)
	d := math.Abs(q.Dist + centerDev)

	// V-shaped cut: deepest on the centerline, zero at the cut edge.
	cutEdge := s.Width * (0.75 + 0.5*taper)
	cutProfile := clamp(1-d/cutEdge, 0, 1)
	cut = cutProfile * taper
	h -= s.Depth * cut

	// burr ridge thrown up immediately beside the cut, strongest near tips.
	shoulder := cutEdge + s.Width*0.9
	side := math.Exp(-0.5 * sq((d-shoulder)/(s.Width*0.85+0.4)))
	burr = side * taper
	h += s.Raised * side * (0.6 + 0.8*taper)
	return
}

// Build evaluates every pixel, accumulating grooves then scratches.
func (f *HeightField) Build(hash *SpatialHash) {
	n := f.N
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := f.idx(x, y)
			p := Vec2{float64(x), float64(y)}

			// brushed metal base: strongly anisotropic, low-amplitude grain.
			brush := f.Noise.Fbm(p.X*0.012, p.Y*0.55, 2.1, 0.55, 3)
			grain := f.Noise.Noise2(p.X*0.9, p.Y*0.9) * 0.004
			base := 0.030*brush + grain
			h := base

			gq := hash.GrooveAt(p)
			gInside, gBurr, gH, gtx, gty := 0.0, 0.0, 0.0, 1.0, 0.0
			if gq.Hit && gq.Dist < gq.Width+40 {
				gInside, gBurr, gH, gtx, gty = grooveContrib(gq, f.Noise, p)
				h += gH
			}

			// Scratches are evaluated on warped coordinates so they drape
			// into the trench instead of crossing it as a flat decal.
			wp := hash.WarpPoint(p)
			sq2 := hash.ScratchAt(wp)
			sCut, sBurr, sH := 0.0, 0.0, 0.0
			if sq2.Hit {
				sCut, sBurr, sH = scratchContrib(sq2, f.Noise)
				// abrasion inside a pressed channel is partially submerged.
				sH *= 1 - 0.55*gInside
				sCut *= 1 - 0.35*gInside
				h += sH
			}

			f.H[i] = h
			f.Groove[i] = gInside
			f.Burr[i] = clamp(gBurr+sBurr*1.5, 0, 1)
			f.Scratch[i] = clamp(sCut*1.4, 0, 1)
			if gInside > 0.25 {
				f.DirX[i], f.DirY[i] = gtx, gty
			} else if sq2.Hit {
				f.DirX[i], f.DirY[i] = sq2.Seg.Dir2D.X, sq2.Seg.Dir2D.Y
			} else {
				f.DirX[i], f.DirY[i] = 1, 0
			}
		}
	}
}
