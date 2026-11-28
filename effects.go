package main

import (
	"image"
	"math"
	"math/rand"
)

var dryConcrete = rgb{0.6, 0.585, 0.56}

// paintConcrete fills every face with multi-scale concrete mottling and
// slightly darkens its geometric edges so the surface silhouette reads.
func paintConcrete(img *image.RGBA, s *Surface, nz *valueNoise, sc *Scene) {
	for y := 0; y < sc.H; y++ {
		for x := 0; x < sc.W; x++ {
			i := s.idx(x, y)
			fid := s.face[i]
			if fid == 0 {
				continue
			}
			fx, fy := float64(x), float64(y)
			cloud := nz.fbm(fx*0.012, fy*0.012, 4)
			mid := nz.fbm(fx*0.05, fy*0.05, 3)
			fine := nz.at(fx*0.75, fy*0.75)
			tone := 0.82 + (cloud-0.5)*0.24 + (mid-0.5)*0.12 + (fine-0.5)*0.05

			face := s.faces[fid]
			shade := face.Tint
			c := dryConcrete.scaled(tone)
			c.r *= shade[0]
			c.g *= shade[1]
			c.b *= shade[2]

			edgeDark := clamp01(1 - s.edge[i]/22)
			c = c.scaled(1 - edgeDark*0.18)
			setRGB(img, x, y, c)
		}
	}
}

// paintAggregates scatters sand/grit grains and small pebbles. Every grain
// is rejected unless its center lies inside concrete geometry.
func paintAggregates(img *image.RGBA, s *Surface, rng *rand.Rand, sc *Scene) {
	for k := 0; k < sc.Aggregates; k++ {
		x := rng.Intn(sc.W)
		y := rng.Intn(sc.H)
		fid := s.FaceAt(x, y)
		if fid == 0 {
			continue
		}
		radius := 0.7 + rng.Float64()*1.6
		if rng.Float64() < 0.08 {
			radius += 1.2
		}
		var grain rgb
		switch rng.Intn(3) {
		case 0: // quartz / light sand
			grain = rgb{0.82, 0.8, 0.74}
		case 1: // tan sand
			grain = rgb{0.66, 0.59, 0.47}
		default: // dark grit
			grain = rgb{0.34, 0.32, 0.3}
		}
		r2 := radius * radius
		for dy := -int(radius) - 1; dy <= int(radius)+1; dy++ {
			for dx := -int(radius) - 1; dx <= int(radius)+1; dx++ {
				px, py := x+dx, y+dy
				if s.FaceAt(px, py) != fid {
					continue
				}
				d2 := float64(dx*dx + dy*dy)
				if d2 > r2 {
					continue
				}
				c := getRGB(img, px, py)
				// Circular falloff keeps grains rounded instead of square.
				cov := 1 - d2/(r2+0.001)
				alpha := 0.35 + cov*0.45
				setRGB(img, px, py, blend(c, grain, alpha))
			}
		}
	}
}

// darkenWet applies capillary water darkening on concrete only; it is used
// before overlay layers paint their own wetness-aware colors.
func darkenWet(c rgb, w float64) rgb {
	k := 1 - w*0.4
	out := c.scaled(k)
	out.b += w * 0.04
	out.g += w * 0.015
	return rgb{clamp01(out.r), clamp01(out.g), clamp01(out.b)}
}

// applyWetness darkens the concrete base and adds a damp sheen gradient.
func applyWetness(img *image.RGBA, s *Surface, wet []float64, sc *Scene) {
	for y := 0; y < sc.H; y++ {
		for x := 0; x < sc.W; x++ {
			i := s.idx(x, y)
			if s.face[i] == 0 || wet[i] <= 0.01 {
				continue
			}
			setRGB(img, x, y, darkenWet(getRGB(img, x, y), wet[i]))
		}
	}
}

func absf(v float64) float64 { return math.Abs(v) }
