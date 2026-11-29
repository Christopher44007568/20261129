package surface

import "math"

// NormalField holds tangent-space normals and analytic derivatives.
type NormalField struct {
	N  int
	NX []float64
	NY []float64
	NZ []float64
	DX []float64 // height derivative along x
	DY []float64
}

// BuildNormals derives normals from the height field with central differences.
// The z scale exaggerates micro relief enough for visible scratch highlights
// while keeping the large trench geometry physically consistent.
func BuildNormals(hf *HeightField, zScale float64) *NormalField {
	n := hf.N
	nf := &NormalField{
		N:  n,
		NX: make([]float64, n*n),
		NY: make([]float64, n*n),
		NZ: make([]float64, n*n),
		DX: make([]float64, n*n),
		DY: make([]float64, n*n),
	}
	at := func(x, y int) float64 {
		if x < 0 {
			x = 0
		} else if x >= n {
			x = n - 1
		}
		if y < 0 {
			y = 0
		} else if y >= n {
			y = n - 1
		}
		return hf.H[y*n+x]
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := y*n + x
			dx := (at(x+1, y) - at(x-1, y)) * 0.5 * zScale
			dy := (at(x, y+1) - at(x, y-1)) * 0.5 * zScale
			// normal of height field z = h(x,y): (-dx,-dy,1) normalized
			inv := 1 / math.Sqrt(1+dx*dx+dy*dy)
			nf.DX[i], nf.DY[i] = dx, dy
			nf.NX[i] = -dx * inv
			nf.NY[i] = -dy * inv
			nf.NZ[i] = inv
		}
	}
	return nf
}
