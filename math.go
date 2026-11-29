package main

import "math"

type Vec3 struct {
	X, Y, Z float64
}

func V3(x, y, z float64) Vec3 { return Vec3{x, y, z} }

func (a Vec3) Add(b Vec3) Vec3 { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3 { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Mul(b Vec3) Vec3 { return Vec3{a.X * b.X, a.Y * b.Y, a.Z * b.Z} }
func (a Vec3) Scale(s float64) Vec3 {
	return Vec3{a.X * s, a.Y * s, a.Z * s}
}

func (a Vec3) Dot(b Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{
		a.Y*b.Z - a.Z*b.Y,
		a.Z*b.X - a.X*b.Z,
		a.X*b.Y - a.Y*b.X,
	}
}
func (a Vec3) Length() float64 { return math.Sqrt(a.Dot(a)) }
func (a Vec3) Normalize() Vec3 {
	l := a.Length()
	if l < 1e-15 {
		return Vec3{0, 0, 1}
	}
	return a.Scale(1 / l)
}

func (a Vec3) Lerp(b Vec3, t float64) Vec3 { return a.Add(b.Sub(a).Scale(t)) }

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func saturate(x float64) float64 { return clamp(x, 0, 1) }

func mix(a, b, t float64) float64 { return a + (b-a)*t }

func smoothstep(a, b, x float64) float64 {
	t := saturate((x - a) / (b - a))
	return t * t * (3 - 2*t)
}

func luminance(c Vec3) float64 {
	return 0.2126*c.X + 0.7152*c.Y + 0.0722*c.Z
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func reflectDir(i, n Vec3) Vec3 {
	return i.Sub(n.Scale(2 * i.Dot(n)))
}

func orthonormalBasis(n Vec3) (Vec3, Vec3) {
	var up Vec3
	if math.Abs(n.Y) < 0.999 {
		up = V3(0, 1, 0)
	} else {
		up = V3(1, 0, 0)
	}
	t := up.Cross(n).Normalize()
	b := n.Cross(t)
	return t, b
}

func dirToUV(d Vec3) (u, v float64) {
	d = d.Normalize()
	u = math.Atan2(d.Z, d.X)/(2*math.Pi) + 0.5
	v = math.Acos(clamp(d.Y, -1, 1)) / math.Pi
	return u, v
}

func uvToDir(u, v float64) Vec3 {
	phi := (u - 0.5) * 2 * math.Pi
	theta := v * math.Pi
	st := math.Sin(theta)
	return V3(math.Cos(phi)*st, math.Cos(theta), math.Sin(phi)*st)
}

func radicalInverse2(bits uint32) float64 {
	bits = (bits << 16) | (bits >> 16)
	bits = ((bits & 0x55555555) << 1) | ((bits & 0xAAAAAAAA) >> 1)
	bits = ((bits & 0x33333333) << 2) | ((bits & 0xCCCCCCCC) >> 2)
	bits = ((bits & 0x0F0F0F0F) << 4) | ((bits & 0xF0F0F0F0) >> 4)
	bits = ((bits & 0x00FF00FF) << 8) | ((bits & 0xFF00FF00) >> 8)
	return float64(bits) * 2.3283064365386963e-10
}

func hash32(x uint32) uint32 {
	x ^= x >> 16
	x *= 0x7feb352d
	x ^= x >> 15
	x *= 0x846ca68b
	x ^= x >> 16
	return x
}

func hash01(x uint32) float64 {
	return float64(hash32(x)) * 2.3283064365386963e-10
}

func hammersley(i, n uint32, seed uint32) (float64, float64) {
	u1 := (float64(i) + 0.5) / float64(n)
	u2 := radicalInverse2(i)
	u1 = u1 + hash01(seed) - math.Floor(u1+hash01(seed))
	u2 = u2 + hash01(seed^0x9e3779b9) - math.Floor(u2+hash01(seed^0x9e3779b9))
	return u1, u2
}

func sampleGGX(n, t, b Vec3, alpha, u1, u2 float64) Vec3 {
	a2 := alpha * alpha
	phi := 2 * math.Pi * u1
	cosTheta := math.Sqrt((1 - u2) / (1 + (a2-1)*u2))
	sinTheta := math.Sqrt(maxf(0, 1-cosTheta*cosTheta))
	h := t.Scale(math.Cos(phi) * sinTheta).
		Add(b.Scale(math.Sin(phi) * sinTheta)).
		Add(n.Scale(cosTheta))
	return h.Normalize()
}
