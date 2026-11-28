package weave

import (
	"math"

	"fabricball/internal/vec3"
)

// Evaluate looks up fabric data on a sphere centered at the origin. Both yarn
// directions are intrinsic sphere tangents, so no screen-space coordinate or
// camera basis participates in the texture lookup.
func Evaluate(p Params, point, geometricNormal vec3.V, radius float64) Surface {
	field := evalSphere(p, point, geometricNormal, radius)

	theta, phi := sphereCoordinates(point, radius)
	cp := math.Cos(phi)

	// Increasing longitude/easting direction: the weft direction.
	east := vec3.Normalize(vec3.New(-math.Sin(theta), 0, math.Cos(theta)))

	// Increasing latitude/northing direction: the warp direction.
	north := vec3.Normalize(vec3.New(
		-math.Sin(phi)*math.Cos(theta),
		cp,
		-math.Sin(phi)*math.Sin(theta),
	))

	// Near the poles east loses length. Stabilize it with an orthogonal
	// tangent while preserving continuity away from the tiny polar cap.
	if math.Abs(cp) < 1e-4 {
		east = vec3.Normalize(vec3.Cross(vec3.New(0, 1, 0), geometricNormal))
	}

	bump := p.Lift * 2.4 * p.BumpScale
	poleFade := math.Max(0, cp)
	n := vec3.Normalize(vec3.Sub(
		geometricNormal,
		vec3.Add(
			vec3.Scale(east, field.dhdu*bump*poleFade),
			vec3.Scale(north, field.dhdv*bump),
		),
	))

	return Surface{
		Albedo:     field.albedo,
		Normal:     n,
		Height:     field.height,
		WarpDir:    normalizeTangent(north, n),
		WeftDir:    normalizeTangent(east, n),
		Roughness:  p.Roughness,
		Anisotropy: p.Anisotropy,
		SpecLevel:  p.SpecLevel,
		BumpScale:  p.BumpScale,
		Sheen:      p.Sheen,
		SheenTint:  p.SheenTint,
	}
}

func normalizeTangent(d, n vec3.V) vec3.V {
	d = vec3.Sub(d, vec3.Scale(n, vec3.Dot(d, n)))
	return vec3.Normalize(d)
}
