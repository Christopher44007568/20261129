package surface

import "math/rand/v2"

// HashGrid stores per-integer-cell random gradients/values, giving a cheap
// deterministic value-noise implementation without any external dependency.
type HashGrid struct {
	perm [512]uint32
}

func NewHashGrid(seed uint64) *HashGrid {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	var p [256]uint32
	for i := range p {
		p[i] = uint32(i)
	}
	rng.Shuffle(256, func(i, j int) { p[i], p[j] = p[j], p[i] })
	g := &HashGrid{}
	for i := range g.perm {
		g.perm[i] = p[i&255]
	}
	return g
}

func hash11(p uint32, seed uint32) uint32 {
	p = p*374761393 + seed*668265263
	p = (p ^ (p >> 13)) * 1274126177
	return p ^ (p >> 16)
}

// unit returns a deterministic pseudo-random value in [-1,1] at an integer cell.
func (g *HashGrid) unit(ix, iy int) float64 {
	h := g.perm[(ix&255)+int(g.perm[iy&255])]
	h = hash11(h, 0x51ed270b)
	return float64(h)/float64(1<<31) - 1
}

func fade(t float64) float64 { return t * t * t * (t*(t*6-15) + 10) }

// Noise2 is smooth value noise in [-1,1], frequency 1 over one world unit.
func (g *HashGrid) Noise2(x, y float64) float64 {
	ix := int(mathFloor(x))
	iy := int(mathFloor(y))
	fx := x - float64(ix)
	fy := y - float64(iy)
	u := fade(fx)
	v := fade(fy)
	a := g.unit(ix, iy)
	b := g.unit(ix+1, iy)
	c := g.unit(ix, iy+1)
	d := g.unit(ix+1, iy+1)
	return lerp(lerp(a, b, u), lerp(c, d, u), v)
}

// Fbm is fractal Brownian motion, roughly in [-1,1].
func (g *HashGrid) Fbm(x, y, lacunarity, gain float64, octaves int) float64 {
	amp, freq, sum, norm := 1.0, 1.0, 0.0, 0.0
	for i := 0; i < octaves; i++ {
		sum += amp * g.Noise2(x*freq, y*freq)
		norm += amp
		amp *= gain
		freq *= lacunarity
	}
	return sum / norm
}

// Ridged returns ridge-like noise in [0,1], useful for burr jaggedness.
func (g *HashGrid) Ridged(x, y float64, octaves int) float64 {
	amp, freq, sum, norm := 1.0, 1.0, 0.0, 0.0
	for i := 0; i < octaves; i++ {
		n := 1 - absF(g.Noise2(x*freq, y*freq))
		sum += amp * n * n
		norm += amp
		amp *= 0.5
		freq *= 2.03
	}
	return sum / norm
}

func absF(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func mathFloor(x float64) int {
	i := int(x)
	if x < float64(i) {
		return i - 1
	}
	return i
}
