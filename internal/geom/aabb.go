package geom

import "math"

type AABB struct {
	Min, Max Vec3
}

func NewAABB(min, max Vec3) AABB {
	return AABB{Min: min, Max: max}
}

func (b AABB) Center() Vec3 {
	return b.Min.Add(b.Max).Mul(0.5)
}

func (b AABB) Size() Vec3 {
	return b.Max.Sub(b.Min)
}

func (b AABB) Expand(amount float64) AABB {
	d := Vec3{amount, amount, amount}
	return AABB{Min: b.Min.Sub(d), Max: b.Max.Add(d)}
}

func (b AABB) Contains(p Vec3, epsilon float64) bool {
	return p.X >= b.Min.X-epsilon && p.X <= b.Max.X+epsilon &&
		p.Y >= b.Min.Y-epsilon && p.Y <= b.Max.Y+epsilon &&
		p.Z >= b.Min.Z-epsilon && p.Z <= b.Max.Z+epsilon
}

func (b AABB) Intersects(o AABB, epsilon float64) bool {
	return b.Min.X <= o.Max.X+epsilon && b.Max.X >= o.Min.X-epsilon &&
		b.Min.Y <= o.Max.Y+epsilon && b.Max.Y >= o.Min.Y-epsilon &&
		b.Min.Z <= o.Max.Z+epsilon && b.Max.Z >= o.Min.Z-epsilon
}

func (b AABB) AreaXZ() float64 {
	s := b.Size()
	return math.Max(0, s.X) * math.Max(0, s.Z)
}
