package weave

import (
	"math"

	"fabricball/internal/noise"
	"fabricball/internal/vec3"
)

type sphereField struct {
	albedo vec3.V
	height float64
	dhdu   float64
	dhdv   float64
}

func sphereCoordinates(point vec3.V, radius float64) (theta, phi float64) {
	theta = math.Atan2(point.Z, point.X)
	phi = math.Asin(clampUnit(point.Y / radius))
	return theta, phi
}

func clampUnit(x float64) float64 {
	if x < -1 {
		return -1
	}
	if x > 1 {
		return 1
	}
	return x
}

// evalSphere defines warp and weft directly on the sphere's intrinsic
// parameterization. u is longitude and v is latitude, so both yarn families
// are continuous through the date line and remain attached while the cloth
// bends or the camera rotates.
func evalSphere(p Params, point, geometricNormal vec3.V, radius float64) sphereField {
	theta, phi := sphereCoordinates(point, radius)

	scaleU := radius * math.Cos(phi)
	worldU := theta * scaleU
	worldV := phi * radius
	warpCount := int(math.Round(2 * math.Pi * radius / p.WarpPitch))
	weftCount := int(math.Round(math.Pi * radius / p.WeftPitch))

	wp, wi := periodicThreadPhase(theta, warpCount, p.PeriodJitter, p.JitterFreq, phi, 0.0)
	fp, fi := sphereThreadPhase(worldV, p.WeftPitch, p.PeriodJitter, p.JitterFreq, radius, theta, phi, p.JitterFreq, 11.7, weftCount)
	warpCross := math.Sin(math.Pi * wp)
	weftCross := math.Sin(math.Pi * fp)
	warpCrown := math.Pow(math.Max(0, warpCross), 0.65)
	weftCrown := math.Pow(math.Max(0, weftCross), 0.65)
	height := evalSphereHeightAtPoint(p, point, radius)

	poleFade := math.Max(0, math.Cos(phi))
	warpWeight := (warpCrown + 0.001) / (warpCrown + weftCrown + 0.002)
	warpWeight *= poleFade
	warpTint := 1 + p.ThreadTint*(noise.Value1(float64(wi)*3.91+worldV*p.SlubFreq*0.35)-0.5)*2
	weftTint := 1 + p.ThreadTint*(noise.Value1(float64(fi)*4.77+worldU*p.SlubFreq*0.35+31)-0.5)*2
	albedo := vec3.Lerp(
		vec3.Scale(p.WeftColor, weftTint),
		vec3.Scale(p.WarpColor, warpTint),
		warpWeight,
	)

	const eps = 0.006
	du := sphereHeight(p, point, radius, eps, 0)
	dv := sphereHeight(p, point, radius, 0, eps)

	return sphereField{
		albedo: albedo,
		height: height,
		dhdu:   du / (2 * eps * scaleU),
		dhdv:   dv / (2 * eps * radius),
	}
}

func sphereHeight(p Params, point vec3.V, radius, dTheta, dPhi float64) float64 {
	theta, phi := sphereCoordinates(point, radius)
	theta += dTheta
	phi = clampUnit(phi + dPhi)
	r := radius
	q := vec3.New(
		r*math.Cos(phi)*math.Cos(theta),
		r*math.Sin(phi),
		r*math.Cos(phi)*math.Sin(theta),
	)
	return evalSphereHeightAtPoint(p, q, r)
}

func evalSphereHeightAtPoint(p Params, point vec3.V, radius float64) float64 {
	theta, phi := sphereCoordinates(point, radius)
	scaleU := radius * math.Cos(phi)
	worldU := theta * scaleU
	worldV := phi * radius
	warpCount := int(math.Round(2 * math.Pi * radius / p.WarpPitch))
	weftCount := int(math.Round(math.Pi * radius / p.WeftPitch))

	wp, wi := periodicThreadPhase(theta, warpCount, p.PeriodJitter, p.JitterFreq, phi, 0.0)
	fp, fi := sphereThreadPhase(worldV, p.WeftPitch, p.PeriodJitter, p.JitterFreq, radius, theta, phi, p.JitterFreq, 11.7, weftCount)

	warpCross := math.Sin(math.Pi * wp)
	weftCross := math.Sin(math.Pi * fp)
	warpSlub := 1 + p.Slub*(slubFor(wi, worldV, p.SlubFreq)-0.5)*2
	weftSlub := 1 + p.Slub*(slubFor(fi, worldU, p.SlubFreq)-0.5)*2
	warpCrown := math.Pow(math.Max(0, warpCross), 0.65)
	weftCrown := math.Pow(math.Max(0, weftCross), 0.65)

	parity := float64(((wi % 2) + (fi % 2) + 2) % 2)
	warpSign := 1 - 2*parity
	poleFade := math.Max(0, math.Cos(phi))
	height := p.Lift*warpSign*(math.Sin(math.Pi*wp)-math.Sin(math.Pi*fp))*0.28*poleFade +
		p.Profile*warpCrown*warpSlub*1.18*poleFade +
		p.Profile*weftCrown*weftSlub*1.18
	fuzz := periodicFBM(theta+19.1, phi-7.3, p.FuzzFreq, 3) - 0.5
	return height + fuzz*p.Fuzz
}
