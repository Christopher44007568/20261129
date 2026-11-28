package colorfx

// Vec3 is a generic triple of float64 color components.
type Vec3 struct {
	X, Y, Z float64
}

// Mat3 is a row-major 3x3 matrix.
type Mat3 struct {
	R0, R1, R2 Vec3
}

// Mul applies the matrix to v.
func (m Mat3) Mul(v Vec3) Vec3 {
	return Vec3{
		X: m.R0.X*v.X + m.R0.Y*v.Y + m.R0.Z*v.Z,
		Y: m.R1.X*v.X + m.R1.Y*v.Y + m.R1.Z*v.Z,
		Z: m.R2.X*v.X + m.R2.Y*v.Y + m.R2.Z*v.Z,
	}
}

func (m Mat3) row(i int) Vec3 {
	switch i {
	case 0:
		return m.R0
	case 1:
		return m.R1
	default:
		return m.R2
	}
}

func (m Mat3) at(i, j int) float64 {
	r := m.row(i)
	switch j {
	case 0:
		return r.X
	case 1:
		return r.Y
	default:
		return r.Z
	}
}
