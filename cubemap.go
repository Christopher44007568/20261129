package main

import "math"

// faceDef describes one cube face orientation. The convention is internal:
// the same mapping is used for baking and sampling, so it stays consistent.
type faceDef struct {
	Fwd, Right, Up Vec3
}

var cubeFaces = [6]faceDef{
	{V(1, 0, 0), V(0, 0, -1), V(0, 1, 0)},  // +X
	{V(-1, 0, 0), V(0, 0, 1), V(0, 1, 0)},  // -X
	{V(0, 1, 0), V(1, 0, 0), V(0, 0, -1)},  // +Y
	{V(0, -1, 0), V(1, 0, 0), V(0, 0, 1)},  // -Y
	{V(0, 0, 1), V(1, 0, 0), V(0, 1, 0)},   // +Z
	{V(0, 0, -1), V(-1, 0, 0), V(0, 1, 0)}, // -Z
}

// dirFromFaceUV maps a face-local uv in [0,1]^2 to a world direction.
func dirFromFaceUV(face int, u, v float64) Vec3 {
	f := cubeFaces[face]
	s := 2*u - 1
	t := 1 - 2*v
	return f.Fwd.Add(f.Right.Mul(s)).Add(f.Up.Mul(t)).Norm()
}

// dirToFaceUV selects the major-axis face and projects d onto it.
func dirToFaceUV(d Vec3) (face int, u, v float64) {
	ax, ay, az := math.Abs(d.X), math.Abs(d.Y), math.Abs(d.Z)
	switch {
	case ax >= ay && ax >= az:
		if d.X > 0 {
			face = 0
		} else {
			face = 1
		}
	case ay >= ax && ay >= az:
		if d.Y > 0 {
			face = 2
		} else {
			face = 3
		}
	default:
		if d.Z > 0 {
			face = 4
		} else {
			face = 5
		}
	}
	f := cubeFaces[face]
	ma := d.Dot(f.Fwd)
	s := d.Dot(f.Right) / ma
	t := d.Dot(f.Up) / ma
	return face, (s + 1) * 0.5, (1 - t) * 0.5
}

// Cubemap stores six faces plus a full mip chain for roughness filtering.
type Cubemap struct {
	Size   int
	Levels [][][]Vec3 // [mip][face][y*size+x]
}

func NewCubemap(size int) *Cubemap {
	c := &Cubemap{Size: size}
	for s := size; s >= 1; s >>= 1 {
		mip := make([][]Vec3, 6)
		for f := range mip {
			mip[f] = make([]Vec3, s*s)
		}
		c.Levels = append(c.Levels, mip)
	}
	return c
}

func (c *Cubemap) Set(face, x, y int, col Vec3) {
	c.Levels[0][face][y*c.Size+x] = col
}

// sampleLevel bilinearly samples one face at one mip, clamping at edges.
func (c *Cubemap) sampleLevel(level, face int, u, v float64) Vec3 {
	size := c.Size >> level
	data := c.Levels[level][face]
	x := u*float64(size) - 0.5
	y := v*float64(size) - 0.5
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	fx := x - float64(x0)
	fy := y - float64(y0)
	cl := func(i int) int {
		if i < 0 {
			return 0
		}
		if i > size-1 {
			return size - 1
		}
		return i
	}
	xa, xb := cl(x0), cl(x0+1)
	ya, yb := cl(y0), cl(y0+1)
	top := lerpV(data[ya*size+xa], data[ya*size+xb], fx)
	bot := lerpV(data[yb*size+xa], data[yb*size+xb], fx)
	return lerpV(top, bot, fy)
}

// BuildMips generates the mip chain with a 2x2 box filter per face.
func (c *Cubemap) BuildMips() {
	for l := 1; l < len(c.Levels); l++ {
		size := c.Size >> l
		srcSize := size * 2
		for f := 0; f < 6; f++ {
			dst := c.Levels[l][f]
			src := c.Levels[l-1][f]
			for y := 0; y < size; y++ {
				for x := 0; x < size; x++ {
					i := (y*2)*srcSize + x*2
					sum := src[i].Add(src[i+1]).Add(src[i+srcSize]).Add(src[i+srcSize+1])
					dst[y*size+x] = sum.Mul(0.25)
				}
			}
		}
	}
}

// adjacentFace returns the neighboring face across the edge that direction d
// (known to sit on the border of its own major-axis face) points toward.
func adjacentFace(d Vec3) int {
	ax, ay, az := math.Abs(d.X), math.Abs(d.Y), math.Abs(d.Z)
	switch {
	case ax >= ay && ax >= az:
		ax = 0
	case ay >= az:
		ay = 0
	default:
		az = 0
	}
	switch {
	case ax >= ay && ax >= az:
		if d.X > 0 {
			return 0
		}
		return 1
	case ay >= ax && ay >= az:
		if d.Y > 0 {
			return 2
		}
		return 3
	default:
		if d.Z > 0 {
			return 4
		}
		return 5
	}
}

// FixSeams averages every border texel with its counterpart on the adjacent
// face, for every mip level. Filtering then never crosses a hard face edge,
// so rough (low-mip) reflections do not amplify face seams into visible cuts.
func (c *Cubemap) FixSeams() {
	for l := range c.Levels {
		size := c.Size >> l
		for f := 0; f < 6; f++ {
			data := c.Levels[l][f]
			for y := 0; y < size; y++ {
				for x := 0; x < size; x++ {
					if x != 0 && y != 0 && x != size-1 && y != size-1 {
						continue
					}
					u := (float64(x) + 0.5) / float64(size)
					v := (float64(y) + 0.5) / float64(size)
					d := dirFromFaceUV(f, u, v)
					f2 := adjacentFace(d)
					fd := cubeFaces[f2]
					ma := d.Dot(fd.Fwd)
					if ma < 1e-6 {
						// Degenerate case (face normal at 1x1 mip):
						// no unique neighbor, leave the texel as is.
						continue
					}
					u2 := (d.Dot(fd.Right)/ma + 1) * 0.5
					v2 := (1 - d.Dot(fd.Up)/ma) * 0.5
					x2 := int(clamp(u2*float64(size), 0, float64(size-1)))
					y2 := int(clamp(v2*float64(size), 0, float64(size-1)))
					other := c.Levels[l][f2]
					avg := data[y*size+x].Add(other[y2*size+x2]).Mul(0.5)
					data[y*size+x] = avg
					other[y2*size+x2] = avg
				}
			}
		}
	}
}

// SampleDir samples the cubemap with roughness-driven mip selection and
// linear interpolation between the two nearest mip levels.
func (c *Cubemap) SampleDir(d Vec3, roughness float64) Vec3 {
	maxLevel := float64(len(c.Levels) - 1)
	level := clamp01(roughness) * maxLevel
	l0 := int(level)
	l1 := l0 + 1
	if l1 > int(maxLevel) {
		l1 = int(maxLevel)
	}
	frac := level - float64(l0)
	face, u, v := dirToFaceUV(d)
	a := c.sampleLevel(l0, face, u, v)
	b := c.sampleLevel(l1, face, u, v)
	return lerpV(a, b, frac)
}
