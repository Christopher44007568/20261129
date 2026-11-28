package main

import (
	"math"
	"math/rand"
)

type crackSeed struct {
	Theta float64
	Y     float64
	ID    int
}

type CrackNetwork struct {
	Profile *Profile
	Seeds   []crackSeed
}

type CrackSample struct {
	Depth   float64
	Halo    float64
	Width   float64
	EdgeVar float64
	GradX   float64
	GradY   float64
}

func NewCrackNetwork(profile *Profile, seed int64) *CrackNetwork {
	rng := rand.New(rand.NewSource(seed))
	const targetSpacing = 0.175
	rows := int(math.Ceil(profile.Height / targetSpacing))
	seeds := make([]crackSeed, 0, 260)
	id := 0
	for row := 0; row < rows; row++ {
		y := (float64(row) + 0.5 + (rng.Float64()-0.5)*0.34) / float64(rows) * profile.Height
		y = clamp(y, 0.018, profile.Height-0.018)
		circumference := 2 * math.Pi * profile.Radius(y)
		cols := int(math.Round(circumference / targetSpacing))
		if cols < 8 {
			cols = 8
		}
		rowOffset := rng.Float64()
		for col := 0; col < cols; col++ {
			jitter := (rng.Float64() - 0.5) * 0.52
			theta := (float64(col) + 0.5 + rowOffset + jitter) / float64(cols) * 2 * math.Pi
			seeds = append(seeds, crackSeed{
				Theta: wrapAngle(theta),
				Y:     y,
				ID:    id,
			})
			id++
		}
	}
	return &CrackNetwork{Profile: profile, Seeds: seeds}
}

// Sample evaluates a seamless Voronoi crack field on the cylindrical surface.
// F2-F1 is a continuous measure of distance to a cell boundary. Widths vary
// per edge and along each edge, while the theta wrap makes every cell closed.
func (c *CrackNetwork) Sample(theta, y float64) CrackSample {
	theta = wrapAngle(theta)
	radius := c.Profile.Radius(y)
	const big = 1e30
	d1, d2 := big, big
	var p1, p2 crackSeed
	for _, s := range c.Seeds {
		dTheta := wrapAngle(theta-s.Theta) * radius
		dY := y - s.Y
		d2i := dTheta*dTheta + dY*dY
		if d2i < d1 {
			d2, p2 = d1, p1
			d1, p1 = d2i, s
		} else if d2i < d2 {
			d2, p2 = d2i, s
		}
	}
	if p2.ID == 0 && p1.ID == 0 {
		return CrackSample{}
	}
	r1 := math.Sqrt(d1)
	r2 := math.Sqrt(d2)
	boundary := r2 - r1

	a, b := p1.ID, p2.ID
	if a > b {
		a, b = b, a
	}
	edgeHash := hash01(hash2i(a, b) ^ 0x51ed270b)
	phase := edgeHash * 2 * math.Pi
	freqY := 3.0 + 9.0*edgeHash
	freqT := 2 + int(edgeHash*7)
	widthNoise := 0.50*math.Sin(freqY*y+phase+float64(freqT)*theta) +
		0.28*math.Sin((freqY*1.9+2.0)*y-phase+float64(freqT+3)*theta) +
		0.14*math.Sin((freqY*0.57+1.0)*y+phase*0.7-float64(freqT+5)*theta)
	widthScale := clamp(0.90+0.31*widthNoise, 0.52, 1.34)
	halfWidth := (0.0017 + 0.0043*math.Pow(edgeHash, 2.1)) * widthScale
	fullWidth := 2 * halfWidth

	if boundary >= fullWidth {
		halo := math.Exp(-(boundary-fullWidth)/(fullWidth*3.6+0.0012)) * 0.34
		return CrackSample{Halo: halo, Width: fullWidth, EdgeVar: edgeHash}
	}

	s := clamp(boundary/fullWidth, 0, 1)
	depth := 1 - s*s*(3-2*s)
	dhdb := 0.0
	if fullWidth > 1e-9 {
		dhdb = -6 * s * (1 - s) / fullWidth
	}

	// Gradient of F2-F1 in local physical surface coordinates.
	gx1 := (wrapAngle(theta-p1.Theta) * radius) / math.Max(r1, 1e-9)
	gy1 := (y - p1.Y) / math.Max(r1, 1e-9)
	gx2 := (wrapAngle(theta-p2.Theta) * radius) / math.Max(r2, 1e-9)
	gy2 := (y - p2.Y) / math.Max(r2, 1e-9)
	gx := gx2 - gx1
	gy := gy2 - gy1

	return CrackSample{
		Depth:   depth,
		Halo:    1,
		Width:   fullWidth,
		EdgeVar: edgeHash,
		GradX:   dhdb * gx,
		GradY:   dhdb * gy,
	}
}

func (c *CrackNetwork) WidthStats() (min, max, mean float64) {
	min, max = math.Inf(1), 0
	mean = 0
	for _, s := range c.Seeds {
		for _, t := range []crackSeed{
			c.Seeds[(s.ID+1)%len(c.Seeds)],
			c.Seeds[(s.ID+7)%len(c.Seeds)],
		} {
			a, b := s.ID, t.ID
			if a > b {
				a, b = b, a
			}
			h := hash01(hash2i(a, b) ^ 0x51ed270b)
			w := 2 * (0.0017 + 0.0043*math.Pow(h, 2.1))
			if w < min {
				min = w
			}
			if w > max {
				max = w
			}
			mean += w
		}
	}
	mean /= float64(2 * len(c.Seeds))
	return min, max, mean
}
