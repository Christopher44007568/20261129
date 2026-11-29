package surface

import (
	"math"
	"math/rand/v2"
)

// WetField describes standing water: a coverage mask plus a flat liquid normal
// that overrides the metal micro-normal wherever a film or droplet is present.
type WetField struct {
	N     int
	Water []float64 // 0 = dry metal, 1 = full liquid cover
	Level []float64 // smoothed fill height used for shading
	LNX   []float64 // liquid surface normal x
	LNY   []float64
	LNZ   []float64
	Noise *HashGrid
}

type droplet struct {
	c        Vec2
	r        float64
	strength float64
}

// BuildWet fills the pressed trenches, then sprinkles droplets and thin films.
func BuildWet(hf *HeightField, rng *rand.Rand) *WetField {
	n := hf.N
	wf := &WetField{
		N:     n,
		Water: make([]float64, n*n),
		Level: make([]float64, n*n),
		Noise: hf.Noise,
	}

	drops := make([]droplet, 0, 260)
	for i := 0; i < 240; i++ {
		drops = append(drops, droplet{
			c: Vec2{
				X: rng.Float64() * domainSize,
				Y: rng.Float64() * domainSize,
			},
			r:        2.2 + rng.Float64()*7.5,
			strength: 0.55 + rng.Float64()*0.45,
		})
	}

	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := hf.idx(x, y)
			p := Vec2{float64(x), float64(y)}

			// pooled water follows the pressed channel interior.
			pool := hf.Groove[i]
			film := 0.0
			for _, d := range drops {
				dd := p.Sub(d.c).Len()
				if dd < d.r*1.25 {
					v := math.Exp(-2.5 * sq(dd/d.r))
					if v > film {
						film = v * d.strength
					}
				}
			}
			// thin irregular damp patches over flat metal.
			damp := (hf.Noise.Fbm(p.X*0.02+40, p.Y*0.02-15, 2.0, 0.5, 3) + 1) * 0.5
			damp = smoothstep(0.72, 0.95, damp) * 0.35

			cover := clamp(pool*0.92+film+damp, 0, 1)
			wf.Water[i] = cover
			wf.Level[i] = cover * hf.H[i]
		}
	}

	// smooth the liquid cover so free surfaces read as continuous, level water
	wf.Level = boxBlur(wf.Water, 3)
	wf.buildLiquidNormals()
	return wf
}

// buildLiquidNormals treats the liquid cover as a shallow lens height: its
// gradient gives the meniscus curvature, so droplets show a convex highlight
// while pooled trench water stays nearly flat.
func (wf *WetField) buildLiquidNormals() {
	n := wf.N
	wf.LNX = make([]float64, n*n)
	wf.LNY = make([]float64, n*n)
	wf.LNZ = make([]float64, n*n)
	at := func(x, y int) float64 {
		if x < 0 {
			x = 0
		} else if x >= n {
			x = n - 1
		}
		if y < 0 {
			y = 0
		} else if y >= n {
			y = n - 1
		}
		return wf.Level[y*n+x]
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := y*n + x
			dx := (at(x+1, y) - at(x-1, y)) * 0.5
			dy := (at(x, y+1) - at(x, y-1)) * 0.5
			// convex lens: stronger curvature for discrete droplets than pools
			k := 4.5
			inv := 1 / math.Sqrt(1+(dx*k)*(dx*k)+(dy*k)*(dy*k))
			wf.LNX[i] = -dx * k * inv
			wf.LNY[i] = -dy * k * inv
			wf.LNZ[i] = inv
		}
	}
}

func boxBlur(src []float64, radius int) []float64 {
	n := len(src)
	side := int(math.Sqrt(float64(n)))
	tmp := make([]float64, n)
	out := make([]float64, n)
	at := func(x, y int) float64 {
		if x < 0 {
			x = 0
		} else if x >= side {
			x = side - 1
		}
		if y < 0 {
			y = 0
		} else if y >= side {
			y = side - 1
		}
		return src[y*side+x]
	}
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			s := 0.0
			c := 0.0
			for k := -radius; k <= radius; k++ {
				s += at(x+k, y)
				c++
			}
			tmp[y*side+x] = s / c
		}
	}
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			s := 0.0
			c := 0.0
			for k := -radius; k <= radius; k++ {
				s += tmp[func() int {
					yy := y + k
					if yy < 0 {
						yy = 0
					} else if yy >= side {
						yy = side - 1
					}
					return yy*side + x
				}()]
				c++
			}
			out[y*side+x] = s / c
		}
	}
	return out
}

// WetNormal returns the liquid surface normal: nearly flat in pooled areas with
// a gentle meniscus curvature, otherwise the untouched metal normal.
func (wf *WetField) WetNormal(i int, nfx, nfy, nfz float64) (float64, float64, float64) {
	cover := wf.Water[i]
	if cover <= 0.02 {
		return nfx, nfy, nfz
	}
	// blend the metal micro-normal toward the liquid lens normal; deep pools
	// flatten out (high nz), droplet rims keep the meniscus tilt.
	k := clamp(cover*1.15, 0, 1)
	nx := lerp(nfx, wf.LNX[i], k)
	ny := lerp(nfy, wf.LNY[i], k)
	nz := lerp(nfz, wf.LNZ[i], k)
	inv := 1 / math.Sqrt(nx*nx+ny*ny+nz*nz)
	return nx * inv, ny * inv, nz * inv
}
