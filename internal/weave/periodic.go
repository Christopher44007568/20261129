package weave

import (
	"math"

	"fabricball/internal/noise"
)

func slubFor(index int, along float64, freq float64) float64 {
	return noise.Value1(float64(index)*1.713 + along*freq)
}

// periodicFBM is periodic in theta with period 2*pi. The cosine/sine pair
// gives the noise field identical values at both sides of the longitude seam,
// while phi remains a normal continuous latitude coordinate.
func periodicFBM(theta, phi, frequency float64, octaves int) float64 {
	angle := theta * frequency
	a := math.Cos(angle)
	b := math.Sin(angle)
	sum := 0.0
	amp := 1.0
	norm := 0.0
	scale := 1.0
	for i := 0; i < octaves; i++ {
		sum += noise.Value3(a*scale*1.7+3.1, b*scale*1.7-2.4, phi*frequency*scale+8.2) * amp
		norm += amp
		amp *= 0.5
		scale *= 2.03
	}
	return sum / norm
}

func sphereThreadPhase(coord, pitch, jitter, jfreq, meanRadius float64, theta, phi, frequency float64, seed float64, count int) (phase float64, index int) {
	wander := periodicFBM(theta+seed, phi+seed*0.37, frequency, 3) - 0.5
	shifted := coord/pitch + wander*jitter
	idx := math.Floor(shifted)
	phase = shifted - idx
	return phase, int(idx) % count
}

// periodicThreadPhase places count yarns around a full longitude turn. The
// returned phase and index are both periodic across the theta = +/-pi seam.
func periodicThreadPhase(theta float64, count int, jitter, jfreq float64, phi, seed float64) (phase float64, index int) {
	normalized := (theta + math.Pi) / (2 * math.Pi) * float64(count)
	poleFade := math.Max(0, math.Cos(phi))
	wander := (periodicFBM(theta+seed, phi+seed*0.37, jfreq, 3) - 0.5) * poleFade
	shifted := normalized + wander*jitter
	idx := math.Floor(shifted)
	index = int(idx) % count
	if index < 0 {
		index += count
	}
	return shifted - idx, index
}
