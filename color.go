package impostor

import "math"

type Color struct {
	R, G, B float64
}

func C(r, g, b float64) Color { return Color{r, g, b} }

func (a Color) Add(b Color) Color     { return C(a.R+b.R, a.G+b.G, a.B+b.B) }
func (a Color) Scale(s float64) Color { return C(a.R*s, a.G*s, a.B*s) }
func (a Color) Mul(b Color) Color     { return C(a.R*b.R, a.G*b.G, a.B*b.B) }
func (a Color) Lerp(b Color, t float64) Color {
	return C(a.R+(b.R-a.R)*t, a.G+(b.G-a.G)*t, a.B+(b.B-a.B)*t)
}

func (c Color) Clamp() Color {
	return C(clamp(c.R, 0, 1), clamp(c.G, 0, 1), clamp(c.B, 0, 1))
}

func (c Color) SRGB() (uint8, uint8, uint8) {
	c = c.Clamp()
	to := func(v float64) uint8 {
		v = math.Pow(v, 1/2.2)
		return uint8(clamp(v*255+0.5, 0, 255))
	}
	return to(c.R), to(c.G), to(c.B)
}
