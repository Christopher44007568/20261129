package main

import "math"

type EnvImage struct {
	W, H int
	Px   []Vec3
}

func newEnvImage(w, h int) *EnvImage {
	return &EnvImage{W: w, H: h, Px: make([]Vec3, w*h)}
}

func (im *EnvImage) At(x, y int) Vec3 {
	x = (x%im.W + im.W) % im.W
	y = int(clamp(float64(y), 0, float64(im.H-1)))
	return im.Px[y*im.W+x]
}

func (im *EnvImage) Set(x, y int, c Vec3) {
	im.Px[y*im.W+x] = c
}

func (im *EnvImage) SampleUV(u, v float64) Vec3 {
	fx := u*float64(im.W) - 0.5
	fy := v*float64(im.H) - 0.5
	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	tx := fx - float64(x0)
	ty := fy - float64(y0)

	c00 := im.At(x0, y0)
	c10 := im.At(x0+1, y0)
	c01 := im.At(x0, y0+1)
	c11 := im.At(x0+1, y0+1)
	c0 := c00.Lerp(c10, tx)
	c1 := c01.Lerp(c11, tx)
	return c0.Lerp(c1, ty)
}

func (im *EnvImage) SampleDir(d Vec3) Vec3 {
	u, v := dirToUV(d)
	return im.SampleUV(u, v)
}

func (im *EnvImage) TexelSolidAngle(x, y int) float64 {
	v0 := float64(y) / float64(im.H)
	v1 := float64(y+1) / float64(im.H)
	theta0 := v0 * math.Pi
	theta1 := v1 * math.Pi
	return (2 * math.Pi / float64(im.W)) * (math.Cos(theta0) - math.Cos(theta1))
}

func (im *EnvImage) MeanRGB() Vec3 {
	var sum Vec3
	var wsum float64
	for y := 0; y < im.H; y++ {
		sa := im.TexelSolidAngle(0, y)
		for x := 0; x < im.W; x++ {
			sum = sum.Add(im.Px[y*im.W+x].Scale(sa))
			wsum += sa
		}
	}
	return sum.Scale(1 / wsum)
}

func (im *EnvImage) MeanLuminance() float64 {
	return luminance(im.MeanRGB())
}

func (im *EnvImage) PeakLuminance() float64 {
	peak := 0.0
	for _, c := range im.Px {
		peak = maxf(peak, luminance(c))
	}
	return peak
}

func (im *EnvImage) Scale(s float64) {
	for i := range im.Px {
		im.Px[i] = im.Px[i].Scale(s)
	}
}

var (
	sunDir      = V3(-0.22, 0.34, 0.91).Normalize()
	warmBoxDir  = V3(-0.76, 0.30, 0.57).Normalize()
	cyanBoxDir  = V3(0.74, 0.31, 0.59).Normalize()
	magentaDir  = V3(0.36, 0.62, -0.70).Normalize()
	amberBarDir = V3(0.45, 0.13, 0.88).Normalize()
)

func angularGaussian(d, center Vec3, sigma float64) float64 {
	ang := math.Acos(clamp(d.Dot(center), -1, 1))
	return math.Exp(-0.5 * (ang / sigma) * (ang / sigma))
}

func panelMask(d, center, axisU, axisV Vec3, halfU, halfV, feather float64) float64 {
	cu := d.Dot(center)
	if cu <= 0 {
		return 0
	}
	u := math.Atan2(d.Dot(axisU), cu)
	v := math.Atan2(d.Dot(axisV), cu)
	mu := 1 - smoothstep(halfU-feather, halfU+feather, math.Abs(u))
	mv := 1 - smoothstep(halfV-feather, halfV+feather, math.Abs(v))
	return mu * mv
}

func analyticRadiance(d Vec3) Vec3 {
	y := clamp(d.Y, -1, 1)

	horizonColor := V3(0.090, 0.112, 0.150)
	zenithColor := V3(0.0035, 0.0065, 0.0160)
	groundColor := V3(0.006, 0.007, 0.010)
	groundHorizon := V3(0.060, 0.041, 0.026)

	var base Vec3
	if y >= 0 {
		t := math.Pow(y, 0.42)
		base = horizonColor.Lerp(zenithColor, t)
	} else {
		t := math.Pow(-y, 0.34)
		base = groundHorizon.Lerp(groundColor, t)
	}

	horizon := math.Exp(-0.5 * (y / 0.030) * (y / 0.030))
	base = base.Add(V3(0.085, 0.070, 0.050).Scale(horizon))
	base = base.Add(V3(0.020, 0.040, 0.060).Scale(math.Exp(-0.5 * (y / 0.20) * (y / 0.20))))

	ringTheta := math.Acos(clamp(y, -1, 1))
	ring := math.Exp(-0.5 * math.Pow((ringTheta-0.82)/0.024, 2))
	ringGlow := math.Exp(-0.5 * math.Pow((ringTheta-0.82)/0.090, 2))
	base = base.Add(V3(1.45, 1.75, 2.10).Scale(ring))
	base = base.Add(V3(0.16, 0.22, 0.30).Scale(ringGlow))

	sunCore := angularGaussian(d, sunDir, 0.0105)
	sunGlow := angularGaussian(d, sunDir, 0.095)
	base = base.Add(V3(220, 176, 116).Scale(sunCore))
	base = base.Add(V3(2.6, 1.75, 0.90).Scale(sunGlow))

	wu, wv := orthonormalBasis(warmBoxDir)
	warm := panelMask(d, warmBoxDir, wu, wv, 0.34, 0.19, 0.075)
	base = base.Add(V3(5.8, 3.45, 1.85).Scale(warm))

	cu, cv := orthonormalBasis(cyanBoxDir)
	cyan := panelMask(d, cyanBoxDir, cu, cv, 0.060, 0.31, 0.040)
	base = base.Add(V3(0.70, 2.85, 6.20).Scale(cyan))

	mu, mv := orthonormalBasis(magentaDir)
	magenta := panelMask(d, magentaDir, mu, mv, 0.040, 0.15, 0.025)
	base = base.Add(V3(1.60, 0.08, 2.10).Scale(magenta))

	aU, aV := orthonormalBasis(amberBarDir)
	amber := panelMask(d, amberBarDir, aU, aV, 0.025, 0.42, 0.018)
	base = base.Add(V3(5.6, 1.75, 0.30).Scale(amber))

	az := math.Atan2(d.Z, d.X)
	strip := math.Exp(-0.5 * math.Pow(wrapPi(az-0.72)/0.020, 2))
	strip *= smoothstep(-0.28, -0.05, y) * (1 - smoothstep(0.45, 0.72, y))
	base = base.Add(V3(0.42, 2.4, 4.1).Scale(strip))

	signal := angularGaussian(d, V3(0.50, 0.12, 0.86).Normalize(), 0.007)
	base = base.Add(V3(38, 5.0, 0.25).Scale(signal))
	return base
}

func wrapPi(a float64) float64 {
	for a > math.Pi {
		a -= 2 * math.Pi
	}
	for a < -math.Pi {
		a += 2 * math.Pi
	}
	return a
}

func buildEnvironment(w, h int) *EnvImage {
	im := newEnvImage(w, h)
	const ss = 3
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var c Vec3
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					u := (float64(x) + (float64(sx)+0.5)/ss) / float64(w)
					v := (float64(y) + (float64(sy)+0.5)/ss) / float64(h)
					c = c.Add(analyticRadiance(uvToDir(u, v)))
				}
			}
			im.Set(x, y, c.Scale(1.0/(ss*ss)))
		}
	}
	return im
}
