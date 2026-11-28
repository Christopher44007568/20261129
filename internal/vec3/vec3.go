package vec3

import "math"

// V is a 3D vector in object or world space. All fabric texture lookups are
// driven by these coordinates so the weave is anchored to the cloth itself,
// never to screen pixels.
type V struct {
	X, Y, Z float64
}

func New(x, y, z float64) V { return V{X: x, Y: y, Z: z} }

func Add(a, b V) V           { return V{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func Sub(a, b V) V           { return V{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func Scale(a V, s float64) V { return V{a.X * s, a.Y * s, a.Z * s} }
func Dot(a, b V) float64     { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

func Cross(a, b V) V {
	return V{
		X: a.Y*b.Z - a.Z*b.Y,
		Y: a.Z*b.X - a.X*b.Z,
		Z: a.X*b.Y - a.Y*b.X,
	}
}

func Length(a V) float64 { return math.Sqrt(Dot(a, a)) }

func Normalize(a V) V {
	l := Length(a)
	if l < 1e-12 {
		return V{}
	}
	return Scale(a, 1/l)
}

func Lerp(a, b V, t float64) V {
	return V{
		X: a.X + (b.X-a.X)*t,
		Y: a.Y + (b.Y-a.Y)*t,
		Z: a.Z + (b.Z-a.Z)*t,
	}
}

// Clamp01 constrains each component to [0,1].
func Clamp01(a V) V {
	return V{clamp01(a.X), clamp01(a.Y), clamp01(a.Z)}
}

// Mul multiplies components pairwise, useful for albedo*lighting.
func Mul(a, b V) V { return V{a.X * b.X, a.Y * b.Y, a.Z * b.Z} }

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}
