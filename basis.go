package main

import "math"

// Light 描述一盏方向光：Dir 指向光源（单位向量），Strength 为线性强度。
type Light struct {
	Dir      Vec3
	Strength float32
}

// MakeLight 由方位角/仰角构造方向光。
// azimuth=0 指向右侧，pi/2 指向下，pi 指向左侧。
func MakeLight(azimuth, elevation, strength float32) Light {
	ce := float32(math.Cos(float64(elevation)))
	return Light{
		Dir: Vec3{
			X: ce * float32(math.Cos(float64(azimuth))),
			Y: ce * float32(math.Sin(float64(azimuth))),
			Z: float32(math.Sin(float64(elevation))),
		}.normalized(),
		Strength: strength,
	}
}

// basisAzimuths 是 8 张光照基图对应的方位角，均匀覆盖整圈。
var basisAzimuths = []float32{
	0, math.Pi / 4, math.Pi / 2, 3 * math.Pi / 4,
	math.Pi, 5 * math.Pi / 4, 3 * math.Pi / 2, 7 * math.Pi / 4,
}

// BasisLibrary 持有预计算的方向光照基图。每张基图只含"光照 × 几何"
// 信息（法线响应 + 方向遮挡），不含任何颜色纹理，因此混合基图只会
// 移动光影，绝不会移动纹理。
type BasisLibrary struct {
	W, H     int
	Elev     float32
	Azimuths []float32
	Maps     [][]float32
}

// BuildBasis 为每个方位角渲染一张辐照基图。
func BuildBasis(normals []Vec3, height []float32, w, h int, elevation, softness float32) *BasisLibrary {
	lib := &BasisLibrary{
		W:        w,
		H:        h,
		Elev:     elevation,
		Azimuths: append([]float32(nil), basisAzimuths...),
		Maps:     make([][]float32, len(basisAzimuths)),
	}
	for k, az := range basisAzimuths {
		light := MakeLight(az, elevation, 1)
		visibility := DirectionalOcclusion(height, w, h, light.Dir, elevation, softness)
		m := make([]float32, w*h)
		for p, n := range normals {
			diffuse := clampf(n.dot(light.Dir), 0, 1)
			m[p] = diffuse * visibility[p]
		}
		lib.Maps[k] = m
	}
	return lib
}

// angularDistance 返回两个方位角之间的最小夹角（[0, pi]）。
func angularDistance(a, b float32) float32 {
	d := float32(math.Abs(float64(a - b)))
	if d > math.Pi {
		d = 2*math.Pi - d
	}
	return d
}

// Irradiance 用方向权重混合光照基图，得到目标灯光下的逐像素辐照度。
// 权重基于方位角距离的余弦幂（只在 ±90° 内非零），并做归一化，
// 使得任意目标方向都能得到能量一致、随角度平滑旋转的光影场。
func (lib *BasisLibrary) Irradiance(light Light) []float32 {
	const exponent = 4
	az := float32(math.Atan2(float64(light.Dir.Y), float64(light.Dir.X)))
	if az < 0 {
		az += 2 * math.Pi
	}

	weights := make([]float32, len(lib.Maps))
	var wsum float32
	for k, baz := range lib.Azimuths {
		d := angularDistance(az, baz)
		if d < math.Pi/2 {
			weights[k] = float32(math.Pow(math.Cos(float64(d)), exponent))
			wsum += weights[k]
		}
	}
	if wsum <= 0 {
		wsum = 1
	}

	out := make([]float32, lib.W*lib.H)
	for k, m := range lib.Maps {
		c := light.Strength * weights[k] / wsum
		for p := range out {
			out[p] += m[p] * c
		}
	}
	return out
}
