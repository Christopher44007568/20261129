package inkwash

import "math"

type noise struct {
	seed uint64
}

func (n *noise) hash(x, y int) float64 {
	h := uint64(uint32(x))*0x9e3779b185ebca87 ^ uint64(uint32(y))*0xc2b2ae3d27d4eb4f
	h ^= n.seed + 0x165667b19e3779f9
	h ^= h >> 30
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 27
	h *= 0x94d049bb133111eb
	h ^= h >> 31
	return float64(h>>11) / float64(uint64(1)<<53)
}

func (n *noise) value(x, y float64) float64 {
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	fx := x - float64(x0)
	fy := y - float64(y0)
	ux := fx * fx * (3 - 2*fx)
	uy := fy * fy * (3 - 2*fy)
	a := n.hash(x0, y0)
	b := n.hash(x0+1, y0)
	c := n.hash(x0, y0+1)
	d := n.hash(x0+1, y0+1)
	return mix(mix(a, b, ux), mix(c, d, ux), uy)
}

func (n *noise) fbm(x, y float64, octaves int, lacunarity, gain float64) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for i := 0; i < octaves; i++ {
		sum += n.value(x, y) * amp
		norm += amp
		x = x*lacunarity + 17.31
		y = y*lacunarity - 9.73
		amp *= gain
	}
	return sum / norm
}

func (n *noise) ridged(x, y float64, octaves int) float64 {
	sum, amp, norm := 0.0, 0.5, 0.0
	for i := 0; i < octaves; i++ {
		v := 1 - math.Abs(n.value(x, y)*2-1)
		v *= v
		sum += v * amp
		norm += amp
		x = x*2.03 + 5.17
		y = y*2.03 - 3.41
		amp *= 0.52
	}
	return sum / norm
}

func (n *noise) warp(x, y, amount float64) (float64, float64) {
	return x + (n.value(x*0.7+13.1, y*0.7-5.3)-0.5)*amount,
		y + (n.value(x*0.7-8.7, y*0.7+11.9)-0.5)*amount
}

func fbm1(n *noise, x float64, octaves int) float64 {
	return n.fbm(x, 0.37, octaves, 2.07, 0.5)
}
