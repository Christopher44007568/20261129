package impostor

import "math"

type Camera struct {
	Position Vec3
	Target   Vec3
	Up       Vec3
	FovY     float64
	Aspect   float64
	Width    int
	Height   int
}

func OrbitCamera(yawDeg, pitchDeg, distance float64, width, height int) Camera {
	yaw := yawDeg * math.Pi / 180
	pitch := pitchDeg * math.Pi / 180
	target := V3(0, 0.05, 0)
	pos := target.Add(V3(
		math.Sin(yaw)*math.Cos(pitch)*distance,
		math.Sin(pitch)*distance,
		math.Cos(yaw)*math.Cos(pitch)*distance,
	))
	return Camera{
		Position: pos,
		Target:   target,
		Up:       V3(0, 1, 0),
		FovY:     36 * math.Pi / 180,
		Aspect:   float64(width) / float64(height),
		Width:    width,
		Height:   height,
	}
}

type CameraBasis struct {
	Forward Vec3
	Right   Vec3
	Up      Vec3
	TanY    float64
}

func (c Camera) Basis() CameraBasis {
	forward := c.Target.Sub(c.Position).Normalize()
	right := forward.Cross(c.Up).Normalize()
	up := right.Cross(forward).Normalize()
	return CameraBasis{
		Forward: forward,
		Right:   right,
		Up:      up,
		TanY:    math.Tan(c.FovY * 0.5),
	}
}

func (c Camera) ToView(p Vec3) Vec3 {
	b := c.Basis()
	d := p.Sub(c.Position)
	return V3(d.Dot(b.Right), d.Dot(b.Up), d.Dot(b.Forward))
}

func (c Camera) ProjectView(v Vec3) (x, y, depth float64, ok bool) {
	if v.Z <= 1e-5 {
		return 0, 0, 0, false
	}
	tanY := math.Tan(c.FovY * 0.5)
	ndcX := v.X / (v.Z * tanY * c.Aspect)
	ndcY := v.Y / (v.Z * tanY)
	return (ndcX*0.5 + 0.5) * float64(c.Width),
		(0.5 - ndcY*0.5) * float64(c.Height),
		v.Z, true
}

func (c Camera) RayDirection(px, py int) Vec3 {
	return c.RayVector(px, py).Normalize()
}

func (c Camera) RayVector(px, py int) Vec3 {
	b := c.Basis()
	x := (float64(px)+0.5)/float64(c.Width)*2 - 1
	y := 1 - (float64(py)+0.5)/float64(c.Height)*2
	return b.Right.Mul(x * b.TanY * c.Aspect).
		Add(b.Up.Mul(y * b.TanY)).
		Add(b.Forward)
}

func (c Camera) WorldAtDepth(px, py int, depth float64) Vec3 {
	return c.Position.Add(c.RayVector(px, py).Mul(depth))
}
