package main

import (
	"math"
	"sort"
)

type Light struct {
	Azimuth   float64 // radians, around +Y
	Elevation float64 // radians above the water plane
}

func (l Light) ToSun() Vec3 {
	ce := math.Cos(l.Elevation)
	return Vec3{
		X: ce * math.Cos(l.Azimuth),
		Y: math.Sin(l.Elevation),
		Z: ce * math.Sin(l.Azimuth),
	}.Normalize()
}

type CausticConfig struct {
	Resolution     int
	SurfaceSamples int
	FieldRadius    float64
	FloorRadius    float64
	Depth          float64
	WaterIOR       float64
}

func DefaultCausticConfig(resolution int) CausticConfig {
	n := resolution * 3
	if n < 480 {
		n = 480
	}
	if n > 1100 {
		n = 1100
	}
	return CausticConfig{
		Resolution:     resolution,
		SurfaceSamples: n,
		FieldRadius:    1.70,
		FloorRadius:    1.04,
		Depth:          2.45,
		WaterIOR:       1.333,
	}
}

// CausticMap stores relative irradiance on the pool floor.  Values are not
// quantized to 8 bit, so several caustic samples can accumulate coherently.
type CausticMap struct {
	Width, Height int
	Values        []float64
	Mean          float64
	Max           float64
}

// AccumulateCaustics forward-traces a dense set of parallel rays through the
// fixed water surface.  A source sample deposits its energy at the refracted
// ray's intersection with the pool floor.  Compressed regions naturally
// receive many samples and become bright caustic curves.
func AccumulateCaustics(field HeightField, light Light, cfg CausticConfig) CausticMap {
	w, h := cfg.Resolution, cfg.Resolution
	values := make([]float64, w*h)
	toSun := light.ToSun()
	incoming := toSun.Mul(-1)
	eta := 1.0 / cfg.WaterIOR
	depthY := -cfg.Depth

	n := cfg.SurfaceSamples
	step := 2 * cfg.FieldRadius / float64(n)
	invFloorSpan := float64(w) / (2 * cfg.FloorRadius)
	sunCos := math.Max(math.Sin(light.Elevation), 0.08)

	for iz := 0; iz < n; iz++ {
		z := -cfg.FieldRadius + (float64(iz)+0.5)*step
		for ix := 0; ix < n; ix++ {
			x := -cfg.FieldRadius + (float64(ix)+0.5)*step
			height := field.At(x, z)
			normal := field.Normal(x, z)
			refracted, ok := refractDir(incoming, normal, eta)
			if !ok || refracted.Y > -1e-5 {
				continue
			}
			// Directional-light irradiance on the sloped surface.
			weight := math.Max(-incoming.Dot(normal), 0.035) / sunCos
			t := (depthY - height) / refracted.Y
			bx := x + refracted.X*t
			bz := z + refracted.Z*t
			fx := (bx+cfg.FloorRadius)*invFloorSpan - 0.5
			fz := (bz+cfg.FloorRadius)*invFloorSpan - 0.5
			splatBilinear(values, w, h, fx, fz, weight)
		}
	}

	// A tiny kernel removes grid aliasing while leaving the folded caustic
	// filaments intact.
	values = blur5(values, w, h)
	values = blur5(values, w, h)
	mean, maxV := statistics(values)
	return CausticMap{Width: w, Height: h, Values: values, Mean: mean, Max: maxV}
}

func splatBilinear(dst []float64, w, h int, x, y, weight float64) {
	if x < 0 || y < 0 || x > float64(w-1) || y > float64(h-1) {
		return
	}
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	tx, ty := x-float64(x0), y-float64(y0)
	x1, y1 := x0+1, y0+1
	if x1 >= w {
		x1 = w - 1
	}
	if y1 >= h {
		y1 = h - 1
	}
	dst[y0*w+x0] += weight * (1 - tx) * (1 - ty)
	dst[y0*w+x1] += weight * tx * (1 - ty)
	dst[y1*w+x0] += weight * (1 - tx) * ty
	dst[y1*w+x1] += weight * tx * ty
}

func blur5(src []float64, w, h int) []float64 {
	tmp := make([]float64, len(src))
	dst := make([]float64, len(src))
	kernel := [5]float64{1, 4, 6, 4, 1}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sum := 0.0
			for k := -2; k <= 2; k++ {
				xx := x + k
				if xx < 0 {
					xx = 0
				} else if xx >= w {
					xx = w - 1
				}
				sum += src[y*w+xx] * kernel[k+2]
			}
			tmp[y*w+x] = sum / 16
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sum := 0.0
			for k := -2; k <= 2; k++ {
				yy := y + k
				if yy < 0 {
					yy = 0
				} else if yy >= h {
					yy = h - 1
				}
				sum += tmp[yy*w+x] * kernel[k+2]
			}
			dst[y*w+x] = sum / 16
		}
	}
	return dst
}

func statistics(values []float64) (mean, maxV float64) {
	if len(values) == 0 {
		return 0, 0
	}
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		mean += v
		if v > maxV {
			maxV = v
		}
	}
	return mean / float64(len(values)), maxV
}

func upperPercentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	copyVals := make([]float64, len(values))
	copy(copyVals, values)
	sort.Float64s(copyVals)
	i := int(p * float64(len(copyVals)-1))
	return copyVals[i]
}

// Sample returns normalized caustic irradiance.  Average illumination is 1.
func (m CausticMap) Sample(u, v float64) float64 {
	if m.Mean <= 0 || len(m.Values) == 0 {
		return 0
	}
	x := u*float64(m.Width) - 0.5
	y := v*float64(m.Height) - 0.5
	if x < 0 || y < 0 || x > float64(m.Width-1) || y > float64(m.Height-1) {
		return 0
	}
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	tx, ty := x-float64(x0), y-float64(y0)
	x1, y1 := x0+1, y0+1
	if x1 >= m.Width {
		x1 = m.Width - 1
	}
	if y1 >= m.Height {
		y1 = m.Height - 1
	}
	a := m.Values[y0*m.Width+x0] * (1 - tx) * (1 - ty)
	b := m.Values[y0*m.Width+x1] * tx * (1 - ty)
	c := m.Values[y1*m.Width+x0] * (1 - tx) * ty
	d := m.Values[y1*m.Width+x1] * tx * ty
	return (a + b + c + d) / m.Mean
}
