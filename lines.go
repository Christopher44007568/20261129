package main

import (
	"math"
	"math/rand"
)

type SpeedLine struct {
	Points []Vec2
	Widths []float64
	Alpha  float64
	Tint   int
}

type LineConfig struct {
	Seed      int64
	Center    Vec2
	MaxRadius float64
}

// GenerateSpeedLines samples the outer silhouette along the trailing side of
// the motion vector. Each stroke begins just beyond the body and travels
// outward along a velocity-scaled fan. At rest, Effect reaches zero and no
// strokes are produced.
func GenerateSpeedLines(mask SubjectMask, motion MotionField, cfg LineConfig) []SpeedLine {
	if motion.Effect < 0.012 {
		return nil
	}
	d := motion.Direction()
	if d.Len() < 0.5 {
		return nil
	}
	tail := d.Mul(-1)
	effect := clamp(motion.Effect, 0, 1)
	count := int(math.Round(10 + 86*math.Pow(effect, 0.82)))
	spread := lerp(1.42, 0.82, math.Sqrt(effect))
	rng := rand.New(rand.NewSource(cfg.Seed ^ int64(effect*1e6)))
	lines := make([]SpeedLine, 0, count+4)

	for i := 0; i < count; i++ {
		theta := (rng.Float64()*2 - 1) * spread
		outward := tail.Rotate(theta)
		edge, ok := findOuterEdge(mask, cfg.Center, outward, cfg.MaxRadius, 3.0)
		if !ok {
			continue
		}
		gap := 5 + rng.Float64()*18
		start := cfg.Center.Add(outward.Mul(edge + gap))
		heavy := rng.Float64() < 0.14
		length := (52 + 540*math.Pow(effect, 0.92)) * (0.42 + 1.05*rng.Float64())
		length *= 0.84 + 0.16*math.Cos(theta)
		if heavy {
			length *= 1.12
		}
		bend := (rng.Float64()*2 - 1) * length * (0.055 + 0.05*(1-effect))
		curve := outward.Perp().Mul(bend)
		p1 := start.Add(outward.Mul(length * 0.48)).Add(curve.Mul(0.35))
		p2 := start.Add(outward.Mul(length)).Add(curve)
		points := make([]Vec2, 0, 8)
		for j := 0; j < 8; j++ {
			t := float64(j) / 7
			q := quadratic(start, p1, p2, t)
			points = append(points, q)
		}
		startWidth := (0.65 + 2.8*effect) * (0.55 + rng.Float64()*0.95)
		if heavy {
			startWidth *= 1.65
		}
		widths := make([]float64, len(points))
		for j := range widths {
			t := float64(j) / float64(len(widths)-1)
			widths[j] = startWidth * (1 - 0.93*t) * (0.86 + 0.14*math.Sin(t*math.Pi))
		}
		if !mask.ClearSegment(start, p2, startWidth*0.5) {
			continue
		}
		if !mask.FaceClearSegment(start, p2, startWidth*0.5) {
			continue
		}
		alpha := (0.18 + 0.52*effect) * (0.62 + rng.Float64()*0.48)
		if heavy {
			alpha = math.Min(0.92, alpha+0.09)
		}
		tint := 0
		if rng.Float64() < 0.12 {
			tint = 1
		}
		lines = append(lines, SpeedLine{
			Points: points, Widths: widths,
			Alpha: clamp(alpha, 0, 0.86), Tint: tint,
		})
	}
	return lines
}

func findOuterEdge(mask SubjectMask, center, dir Vec2, maxRadius, step float64) (float64, bool) {
	if dir.Len() < 1e-9 {
		return 0, false
	}
	dir = dir.Normalized()
	prev := maxRadius
	for r := maxRadius; r >= 0; r -= step {
		p := center.Add(dir.Mul(r))
		if !mask.Clear(p, 1.5) {
			return prev + step*0.5, prev > 0
		}
		prev = r
	}
	return 0, false
}

func quadratic(a, b, c Vec2, t float64) Vec2 {
	u := 1 - t
	return a.Mul(u * u).Add(b.Mul(2 * u * t)).Add(c.Mul(t * t))
}
