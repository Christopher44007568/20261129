package main

import (
	"image"
	"image/color"
	"math"
)

// Camera and lighting are identical for every thumbnail so that geometry,
// not presentation, differs between cells.
var (
	camPos   = Vec3{0, 1.6, 3.4}
	camLook  = Vec3{0, 0, 0}
	keyLight = Vec3{-0.55, 0.75, 0.45}.Norm()
	rimLight = Vec3{0.5, 0.3, -0.8}.Norm()
)

const camFovDeg = 32.0

func toRGB(c Vec3) color.RGBA {
	return color.RGBA{
		uint8(clampf(c.X, 0, 1)*255 + 0.5),
		uint8(clampf(c.Y, 0, 1)*255 + 0.5),
		uint8(clampf(c.Z, 0, 1)*255 + 0.5),
		255,
	}
}

// background returns the unified studio backdrop colour at pixel (x,y).
func background(x, y, w, h int) Vec3 {
	t := float64(y) / float64(h-1)
	top := Vec3{0.32, 0.34, 0.38}
	bottom := Vec3{0.16, 0.17, 0.20}
	c := top.Mul(1 - t).Add(bottom.Mul(t))
	// subtle radial vignette
	dx := float64(x)/float64(w-1) - 0.5
	dy := float64(y)/float64(h-1) - 0.5
	v := 1.0 - 0.35*(dx*dx+dy*dy)*2.0
	return c.Mul(v)
}

// checkerboard placeholder for missing materials: magenta + warm grey,
// deliberately far from pure black so the asset stays readable.
func checkerColor(u, v float64) Vec3 {
	cells := 8.0
	iu := int(math.Floor(u * cells))
	iv := int(math.Floor(v * cells))
	if (iu+iv)%2 == 0 {
		return Vec3{0.85, 0.25, 0.75}
	}
	return Vec3{0.55, 0.55, 0.58}
}

func shade(base Vec3, n Vec3) Vec3 {
	amb := 0.22
	diff := math.Max(0, n.Dot(keyLight)) * 0.75
	rim := math.Max(0, n.Dot(rimLight)) * 0.25
	l := amb + diff + rim
	// specular from key light
	view := camPos.Sub(camLook).Norm()
	half := keyLight.Add(view).Norm()
	spec := math.Pow(math.Max(0, n.Dot(half)), 32) * 0.35
	return base.Mul(l).Add(Vec3{spec, spec, spec})
}

// RenderThumbnail rasterises the asset normalised into a unit sphere,
// centred in a size x size frame with the shared camera and lighting.
func RenderThumbnail(a Asset, size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			c := background(x, y, size, size)
			img.SetRGBA(x, y, toRGB(c))
		}
	}
	m := a.Mesh
	if len(m.Verts) == 0 || len(m.Faces) == 0 {
		return img
	}

	// normalise: centre at origin, fit bounding sphere to radius 1
	min, max := m.Verts[0], m.Verts[0]
	for _, v := range m.Verts {
		min.X = math.Min(min.X, v.X)
		min.Y = math.Min(min.Y, v.Y)
		min.Z = math.Min(min.Z, v.Z)
		max.X = math.Max(max.X, v.X)
		max.Y = math.Max(max.Y, v.Y)
		max.Z = math.Max(max.Z, v.Z)
	}
	center := min.Add(max).Mul(0.5)
	radius := 0.0
	for _, v := range m.Verts {
		if d := v.Sub(center).Len(); d > radius {
			radius = d
		}
	}
	if radius < 1e-9 {
		radius = 1
	}

	// camera basis
	fwd := camLook.Sub(camPos).Norm()
	right := fwd.Cross(Vec3{0, 1, 0}).Norm()
	up := right.Cross(fwd)
	focal := 1.0 / math.Tan(camFovDeg*math.Pi/360.0)
	// leave margin so the sphere fits comfortably
	margin := 1.18

	zbuf := make([]float64, size*size)
	for i := range zbuf {
		zbuf[i] = math.Inf(1)
	}

	project := func(p Vec3) (float64, float64, float64) {
		// world -> normalised unit-sphere space, then fixed camera transform
		w := p.Sub(center).Mul(1.0 / (radius * margin))
		d := w.Sub(camPos)
		cx := d.Dot(right)
		cy := d.Dot(up)
		cz := d.Dot(fwd)
		sx := (float64(size) / 2) * (1 + cx*focal/cz)
		sy := (float64(size) / 2) * (1 - cy*focal/cz)
		return sx, sy, cz
	}

	for _, f := range m.Faces {
		p0 := m.Verts[f[0]]
		p1 := m.Verts[f[1]]
		p2 := m.Verts[f[2]]
		x0, y0, z0 := project(p0)
		x1, y1, z1 := project(p1)
		x2, y2, z2 := project(p2)
		rasterTri(img, zbuf, size,
			x0, y0, z0, x1, y1, z1, x2, y2, z2,
			m, f)
	}
	return img
}
