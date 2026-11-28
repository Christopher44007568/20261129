package main

import "math"

type TraceSample struct {
	Color    Vec3
	Specular Vec3
	Cover    float64
	Mask     float64
	Heat     float64
}

type Shader struct {
	Scene *Scene

	keyDir  Vec3
	fillDir Vec3
	viewDir Vec3
	boxDir  Vec3
	keyCol  Vec3
	fillCol Vec3
}

func NewShader(scene *Scene) *Shader {
	return &Shader{
		Scene:   scene,
		keyDir:  Vec3{X: -0.48, Y: 0.72, Z: 0.58}.Unit(),
		fillDir: Vec3{X: 0.76, Y: 0.24, Z: 0.58}.Unit(),
		viewDir: Vec3{X: 0, Y: scene.SinE, Z: scene.CosE}.Unit(),
		boxDir:  Vec3{X: -0.40, Y: 0.62, Z: 0.68}.Unit(),
		keyCol:  Vec3{X: 1.00, Y: 0.955, Z: 0.84},
		fillCol: Vec3{X: 0.57, Y: 0.75, Z: 0.94},
	}
}

func (sh *Shader) Trace(u, v float64, pixel int, specOnly bool) TraceSample {
	scene := sh.Scene
	body := scene.traceBody(u, v)
	top, hasTop := scene.traceTop(u, v)

	useTop := hasTop && (!body.Valid || top.T < body.T-1e-5)
	if useTop {
		inner := scene.Profile.TopInnerRadius()
		rho := math.Hypot(top.Point.X, top.Point.Z)
		if rho <= inner {
			c := sh.shadeCavity(top, rho/inner)
			if specOnly {
				return TraceSample{Cover: 1, Specular: Vec3{}}
			}
			return TraceSample{Color: c, Cover: 1}
		}
		s := sh.shadeSurface(top.Normal, top.Theta, top.Y, true)
		if specOnly {
			return TraceSample{Cover: 1, Specular: s.specular}
		}
		return TraceSample{Color: s.color, Specular: s.specular, Cover: 1, Mask: s.mask, Heat: s.heat}
	}

	if body.Valid {
		s := sh.shadeSurface(body.Normal, body.Theta, body.Y, false)
		if specOnly {
			return TraceSample{Cover: 1, Specular: s.specular}
		}
		return TraceSample{Color: s.color, Specular: s.specular, Cover: 1, Mask: s.mask, Heat: s.heat}
	}

	if specOnly {
		return TraceSample{}
	}
	return TraceSample{Color: sh.background(u, v, pixel)}
}

type surfaceShade struct {
	color    Vec3
	specular Vec3
	mask     float64
	heat     float64
}

func (sh *Shader) shadeSurface(baseNormal Vec3, theta, y float64, rim bool) surfaceShade {
	scene := sh.Scene
	crack := scene.Cracks.Sample(theta, y)
	_, dr, _ := scene.Profile.At(y)

	thetaTangent := Vec3{X: math.Cos(theta), Y: 0, Z: -math.Sin(theta)}
	yTangent := Vec3{
		X: dr * math.Sin(theta),
		Y: 1,
		Z: dr * math.Cos(theta),
	}.Unit()

	normal := baseNormal
	const grooveNormalScale = 0.0041
	normal = normal.Add(thetaTangent.Mul(crack.GradX * grooveNormalScale))
	normal = normal.Add(yTangent.Mul(crack.GradY * grooveNormalScale))

	// Fine glaze undulation is deliberately sub-pixel in amplitude. It makes
	// the reflected softbox breathe over the body without becoming a pattern.
	microA := 0.010*math.Sin(11*theta+4.7*y) + 0.005*math.Sin(23*theta-8.1*y+0.9)
	microB := 0.008*math.Sin(5*theta-9.2*y+1.7) + 0.004*math.Sin(17*theta+6.4*y)
	normal = normal.Add(thetaTangent.Mul(microA)).Add(yTangent.Mul(microB)).Unit()

	ndv := math.Max(normal.Dot(sh.viewDir), 0)
	ndlKey := math.Max(normal.Dot(sh.keyDir), 0)
	ndlFill := math.Max(normal.Dot(sh.fillDir), 0)
	cavity := 1 - 0.76*math.Pow(crack.Depth, 0.68)
	cavity = math.Max(cavity, 0.16)

	mottle := 0.955 +
		0.038*math.Sin(3.0*theta+4.2*y+0.4) +
		0.020*math.Sin(8.0*theta-2.8*y+1.1) +
		0.012*math.Sin(15.0*theta+7.0*y)
	albedo := Vec3{
		X: 0.485 * mottle,
		Y: 0.655 * mottle,
		Z: 0.575 * mottle,
	}

	ambient := 0.165 + 0.075*(0.5+0.5*normal.Y)
	diffuse := albedo.Mul(ambient)
	diffuse = diffuse.Add(albedo.MulVec(sh.keyCol).Mul(ndlKey * 1.32))
	diffuse = diffuse.Add(albedo.MulVec(sh.fillCol).Mul(ndlFill * 0.40))
	diffuse = diffuse.Mul(cavity)

	// A little light transported through the glaze gives the celadon its
	// soft, cloudy body rather than a plastic surface.
	transmitted := albedo.MulVec(sh.fillCol).Mul(0.035 * math.Max(-normal.Y+0.45, 0))
	diffuse = diffuse.Add(transmitted.Mul(cavity))

	halfKey := sh.keyDir.Add(sh.viewDir).Unit()
	ndh := math.Max(normal.Dot(halfKey), 0)
	sharp := math.Pow(ndh, 250) * 3.25
	broad := math.Pow(ndh, 28) * 0.15
	fresnel := 0.045 + 0.955*math.Pow(1-ndv, 5)
	specOcclusion := 1 - 0.50*math.Pow(crack.Depth, 0.75)

	reflectDir := normal.Mul(2 * normal.Dot(sh.viewDir)).Sub(sh.viewDir).Unit()
	sky := environment(reflectDir)
	box := math.Pow(math.Max(reflectDir.Dot(sh.boxDir), 0), 64) * 1.10
	reflection := sky.Add(Vec3{X: 1.0, Y: 0.96, Z: 0.86}.Mul(box))
	reflection = reflection.Mul(fresnel * 0.72 * specOcclusion)

	specular := sh.keyCol.Mul(sharp * specOcclusion)
	specular = specular.Add(sh.fillCol.Mul(broad * (0.35 + 0.65*fresnel) * specOcclusion))
	specular = specular.Add(reflection)

	color := diffuse.Add(specular)
	grooveTint := Vec3{X: 0.020, Y: 0.038, Z: 0.032}.Mul(math.Pow(crack.Depth, 1.35))
	color = color.Mul(1 - 0.30*math.Pow(crack.Depth, 1.12)).Add(grooveTint)
	color = color.Mul(1 - 0.045*crack.Halo)
	if rim {
		color = color.Mul(1.015)
	}

	heat := (sharp + broad + box*0.7) * cavity
	if rim {
		heat *= 0.55
	}
	return surfaceShade{
		color:    color,
		specular: specular,
		mask:     crack.Depth,
		heat:     heat,
	}
}

func (sh *Shader) shadeCavity(hit SurfaceHit, ratio float64) Vec3 {
	theta := hit.Theta
	deep := smoothstep(0.10, 0.98, ratio)
	inner := mixVec(Vec3{X: 0.105, Y: 0.145, Z: 0.121}, Vec3{X: 0.010, Y: 0.020, Z: 0.016}, deep)
	wall := smoothstep(0.72, 1.0, ratio)
	front := 0.5 + 0.5*math.Cos(theta)
	inner = inner.Mul(0.84 + 0.50*wall*front)
	glint := math.Pow(math.Max(math.Sin(theta*2.0+0.35), 0), 14) * wall * 0.025
	return inner.Add(Vec3{X: glint * 0.55, Y: glint, Z: glint * 0.78})
}

func environment(r Vec3) Vec3 {
	t := smoothstep(-0.55, 0.88, r.Y)
	top := Vec3{X: 0.31, Y: 0.37, Z: 0.39}
	horizon := Vec3{X: 0.105, Y: 0.125, Z: 0.132}
	floor := Vec3{X: 0.045, Y: 0.050, Z: 0.048}
	if t < 0.45 {
		return mixVec(floor, horizon, smoothstep(0, 0.45, t))
	}
	return mixVec(horizon, top, smoothstep(0.45, 1, t))
}

func (sh *Shader) background(u, v float64, pixel int) Vec3 {
	ny := clamp(v/2.35, 0, 1)
	base := mixVec(
		Vec3{X: 0.015, Y: 0.019, Z: 0.020},
		Vec3{X: 0.041, Y: 0.048, Z: 0.049},
		smoothstep(0.06, 0.88, ny),
	)
	glow := math.Exp(-(u*u/(0.60*0.60) + (v-1.12)*(v-1.12)/(0.82*0.82)) * 1.5)
	base = base.Add(Vec3{X: 0.024, Y: 0.029, Z: 0.028}.Mul(glow))

	dx := u / 0.50
	dy := (v - 0.010) / 0.054
	contact := math.Exp(-(dx*dx+dy*dy)*1.55) * 0.78
	base = base.Mul(1 - contact)

	vignette := 1 - 0.28*smoothstep(0.42, 1.05, math.Hypot(u/0.95, (v-1.06)/1.32))
	base = base.Mul(vignette)
	grain := (hash01(uint32(pixel)*747796405+0x9e3779b9) - 0.5) * 0.0012
	return base.Add(Vec3{X: grain, Y: grain, Z: grain})
}

func toneMap(c Vec3) Vec3 {
	aces := func(x float64) float64 {
		x = math.Max(x, 0)
		return (x * (2.51*x + 0.03)) / (x*(2.43*x+0.59) + 0.14)
	}
	return Vec3{X: aces(c.X), Y: aces(c.Y), Z: aces(c.Z)}
}
