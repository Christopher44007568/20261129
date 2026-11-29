package main

import "math"

const (
	maxBounce      = 14
	maxReflections = 3
	rayBias        = 1e-3
)

// mediumStack tracks nested volumes, outermost last is the current one.
type mediumStack []*Medium

func (s mediumStack) current() *Medium {
	if len(s) == 0 {
		return Air
	}
	return s[len(s)-1]
}

func (s mediumStack) push(m *Medium) mediumStack {
	out := make(mediumStack, 0, len(s)+1)
	out = append(out, s...)
	return append(out, m)
}

func (s mediumStack) pop() mediumStack {
	if len(s) == 0 {
		return s
	}
	return s[:len(s)-1]
}

// Tracer owns the scene objects and the procedural studio environment.
type Tracer struct {
	Objects []Object
}

// refract returns the transmitted direction and ok=false on total
// internal reflection. n must point against the incoming direction.
func refract(incident, n Vec3, eta float64) (Vec3, bool) {
	cosI := -incident.Dot(n)
	sin2T := eta * eta * (1 - cosI*cosI)
	if sin2T > 1 {
		return Vec3{}, false
	}
	cosT := math.Sqrt(1 - sin2T)
	return incident.Scale(eta).Add(n.Scale(eta*cosI - cosT)), true
}

// fresnel is Schlick's approximation, using the true cosine.
func fresnel(incident, n Vec3, etaI, etaT float64) float64 {
	cosI := -incident.Dot(n)
	r0 := (etaI - etaT) / (etaI + etaT)
	r0 *= r0
	x := 1 - cosI
	return r0 + (1-r0)*x*x*x*x*x
}

func reflect(incident, n Vec3) Vec3 {
	return incident.Add(n.Scale(2 * -incident.Dot(n)))
}

// Trace follows a ray through nested media, applying Beer-Lambert
// absorption along every segment and Fresnel splitting at each surface.
func (t *Tracer) Trace(r Ray, stack mediumStack, depth, reflections int) Vec3 {
	if depth <= 0 {
		// Rays that exhaust the bounce budget carry no further energy;
		// returning full environment light here would let long internal
		// paths terminate in white and wash the whole crystal out.
		return Vec3{}
	}

	var hit Hit
	found := false
	for _, obj := range t.Objects {
		var h Hit
		if obj.Intersect(r, &h) && h.T > epsilon && (!found || h.T < hit.T) {
			hit, found = h, true
		}
	}
	if !found {
		return Environment(r.Dir)
	}

	medium := stack.current()

	// Volume attenuation over the segment travelled inside medium.
	through := Vec3{1, 1, 1}
	if medium != Air {
		mid := r.At(hit.T * 0.5)
		through = Beer(medium, r.Dir, hit.T, mid)
	}

	// Orient the normal against the incoming ray.
	n := hit.Normal
	if n.Dot(r.Dir) > 0 {
		n = n.Scale(-1)
	}

	if hit.Opaque {
		if reflections >= maxReflections {
			return Vec3{}
		}
		refl := reflect(r.Dir, n)
		origin := hit.Point.Add(refl.Scale(rayBias))
		return hit.Tint.Mul(through.Mul(t.Trace(Ray{origin, refl}, stack, depth-1, reflections+1)))
	}

	entering := r.Dir.Dot(hit.Normal) < 0
	etaI := medium.IOR
	var etaT float64
	var nextStack mediumStack
	if entering {
		etaT = hit.Interior.IOR
		nextStack = stack.push(hit.Interior)
	} else {
		parent := Air
		if len(stack) >= 2 {
			parent = stack[len(stack)-2]
		}
		etaT = parent.IOR
		nextStack = stack.pop()
	}
	eta := etaI / etaT
	fr := fresnel(r.Dir, n, etaI, etaT)
	// Long internal reflection chains are physically real but would
	// dominate the image in a deterministic (non-sampled) tracer. Tame
	// them with a depth-dependent reflection weight so transmitted light
	// and discrete inclusions remain visible instead of dissolving into
	// a dark, mirror-like clutter.
	fr *= math.Exp(-float64(maxBounce-depth) * 0.12)

	// Reflected branch stays in the current medium.
	reflDir := reflect(r.Dir, n)
	reflRay := Ray{hit.Point.Add(reflDir.Scale(rayBias)), reflDir}
	var reflCol Vec3
	if reflections >= maxReflections {
		reflCol = Vec3{}
	} else {
		reflCol = t.Trace(reflRay, stack, depth-1, reflections+1)
	}

	refrDir, ok := refract(r.Dir, n, eta)
	if !ok {
		// Total internal reflection. Once the reflection budget is spent
		// the path terminates instead of bouncing forever.
		if reflections >= maxReflections {
			return Vec3{}
		}
		return through.Mul(reflCol)
	}
	refrRay := Ray{hit.Point.Add(refrDir.Scale(rayBias)), refrDir}
	refrCol := t.Trace(refrRay, nextStack, depth-1, reflections)

	return through.Mul(reflCol.Scale(fr).Add(refrCol.Scale(1 - fr)))
}

// Environment is a procedural studio: a dark gradient backdrop, a broad
// cool reflector and several compact softboxes. Lights are small and
// weighted low in reflection so they sparkle on facets without washing
// out internal colour and inclusions.
func Environment(dir Vec3) Vec3 {
	d := dir.Norm()
	t := clamp01(d.Y*0.5 + 0.5)
	// Deep studio backdrop with a cool horizon glow. The lower hemisphere
	// stays dark so pavilion facets read as crisp internal reflections,
	// while the upper hemisphere is luminous enough to reveal body colour.
	base := Vec3{0.09, 0.1, 0.13}.Lerp(Vec3{0.42, 0.44, 0.5}, t)
	if d.Y < 0 {
		base = Vec3{0.05, 0.055, 0.075}.Lerp(Vec3{0.1, 0.11, 0.14}, clamp01(-d.Y))
	}

	soft := func(center Vec3, radius float64, intensity float64) float64 {
		x := math.Acos(clamp01(d.Dot(center.Norm()))) / radius
		if x >= 1 {
			return 0
		}
		q := 1 - smoothstep(0, 1, x)
		return intensity * q * q
	}

	// A family of small, bright softboxes. Refraction through different
	// facets therefore lands on different lights, producing the lively
	// sparkle of a real cut stone without a single dominant white sheet.
	col := base
	// A broad cool reflector low behind the gem lights internal
	// reflections, so body colour stays consistent across facets.
	col = col.Add(Vec3{0.55, 0.72, 0.95}.Scale(
		soft(Vec3{0.0, -0.45, -0.89}, 0.85, 1.1)))
	lights := []struct {
		pos       Vec3
		radius    float64
		intensity float64
		tint      Vec3
	}{
		{Vec3{-0.6, 0.8, 0.4}, 0.2, 2.4, Vec3{1, 1, 1}},
		{Vec3{0.65, 0.6, 0.5}, 0.18, 1.6, Vec3{0.92, 0.96, 1}},
		{Vec3{0.0, 0.9, -0.5}, 0.22, 1.8, Vec3{1, 1, 1}},
	}
	for _, l := range lights {
		col = col.Add(l.tint.Scale(soft(l.pos, l.radius, l.intensity)))
	}
	return col
}

func smoothstep(a, b, x float64) float64 {
	u := clamp01((x - a) / (b - a))
	return u * u * (3 - 2*u)
}
