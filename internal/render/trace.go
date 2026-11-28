package render

import (
	"math"
	"runtime"

	"fabricball/internal/vec3"
	"fabricball/internal/weave"
)

func runtimeWorkers() int {
	n := runtime.NumCPU()
	if n < 1 {
		return 1
	}
	if n > 8 {
		return 8
	}
	return n
}

func (r Renderer) trace(ray Ray, material weave.Params) vec3.V {
	if hit, ok := r.Sphere.Intersect(ray); ok {
		surf := weave.Evaluate(material, vec3.Sub(hit.Point, r.Sphere.Center), hit.Normal, r.Sphere.Radius)
		viewDir := vec3.Scale(ray.Direction, -1)
		shadow := r.softShadow(hit.Point)
		return shade(surf, viewDir, r.Light.Direction, r.Light, shadow)
	}

	if t, ok := r.Ground.Intersect(ray); ok {
		return r.groundColor(ray, t)
	}
	return r.background(ray)
}

func (r Renderer) softShadow(point vec3.V) float64 {
	offset := vec3.Add(point, vec3.Scale(r.Light.Direction, 0.02))
	ray := Ray{Origin: offset, Direction: vec3.Scale(r.Light.Direction, -1)}
	if _, blocked := r.Sphere.Intersect(ray); blocked {
		return 0.78
	}
	return 1
}

func (r Renderer) groundColor(ray Ray, t float64) vec3.V {
	p := vec3.Add(ray.Origin, vec3.Scale(ray.Direction, t))
	dx := p.X - r.Sphere.Center.X
	dz := p.Z - r.Sphere.Center.Z
	dist := math.Sqrt(dx*dx + dz*dz)

	base := vec3.New(0.205, 0.198, 0.185)
	contact := math.Exp(-(dist*dist)/0.48) * 0.24
	lightSide := 0.035 * clamp(1-dist/2.2, 0, 1)
	return vec3.Add(
		vec3.Sub(base, vec3.New(contact, contact, contact)),
		vec3.New(lightSide, lightSide, lightSide),
	)
}

func (r Renderer) background(ray Ray) vec3.V {
	h := clamp(ray.Direction.Y*0.5+0.5, 0, 1)
	top := vec3.New(0.31, 0.34, 0.39)
	bottom := vec3.New(0.18, 0.175, 0.17)
	return vec3.Lerp(bottom, top, h)
}
