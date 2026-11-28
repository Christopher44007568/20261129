package main

import (
	"math"
	"math/rand"
)

// valueNoise implements deterministic, allocation-free 2D value noise.
// Only the Go standard library is used (math/rand for the seed table).
type valueNoise struct {
	perm [512]int
}

func newValueNoise(seed int64) *valueNoise {
	r := rand.New(rand.NewSource(seed))
	var p [256]int
	for i := range p {
		p[i] = i
	}
	for i := 255; i > 0; i-- {
		j := r.Intn(i + 1)
		p[i], p[j] = p[j], p[i]
	}
	n := &valueNoise{}
	for i := 0; i < 512; i++ {
		n.perm[i] = p[i&255]
	}
	return n
}

func hash2i(n *valueNoise, ix, iy int) float64 {
	h := n.perm[(n.perm[ix&255]+iy)&255]
	return float64(h) / 255.0
}

func smooth(t float64) float64 { return t * t * (3 - 2*t) }

func (n *valueNoise) at(x, y float64) float64 {
	ix := int(math.Floor(x))
	iy := int(math.Floor(y))
	fx := smooth(x - float64(ix))
	fy := smooth(y - float64(iy))

	a := hash2i(n, ix, iy)
	b := hash2i(n, ix+1, iy)
	c := hash2i(n, ix, iy+1)
	d := hash2i(n, ix+1, iy+1)

	top := a + (b-a)*fx
	bot := c + (d-c)*fx
	return top + (bot-top)*fy
}

// fbm returns fractal Brownian motion normalized to roughly [0,1].
func (n *valueNoise) fbm(x, y float64, octaves int) float64 {
	amp, freq, sum, norm := 1.0, 1.0, 0.0, 0.0
	for i := 0; i < octaves; i++ {
		sum += n.at(x*freq, y*freq) * amp
		norm += amp
		amp *= 0.5
		freq *= 2.03
	}
	return sum / norm
}
