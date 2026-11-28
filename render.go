package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// Canvas is a minimal software rasterizer.
type Canvas struct {
	Img *image.RGBA
	W   int
	H   int
}

func NewCanvas(w, h int, bg color.RGBA) *Canvas {
	c := &Canvas{Img: image.NewRGBA(image.Rect(0, 0, w, h)), W: w, H: h}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c.Img.SetRGBA(x, y, bg)
		}
	}
	return c
}

func (c *Canvas) SetPixel(x, y int, col color.RGBA) {
	if x >= 0 && x < c.W && y >= 0 && y < c.H {
		c.Img.SetRGBA(x, y, col)
	}
}

// DrawLine draws a Bresenham line.
func (c *Canvas) DrawLine(x0, y0, x1, y1 float64, col color.RGBA) {
	ix0, iy0 := int(math.Round(x0)), int(math.Round(y0))
	ix1, iy1 := int(math.Round(x1)), int(math.Round(y1))
	dx := int(math.Abs(float64(ix1 - ix0)))
	dy := -int(math.Abs(float64(iy1 - iy0)))
	sx, sy := -1, -1
	if ix0 < ix1 {
		sx = 1
	}
	if iy0 < iy1 {
		sy = 1
	}
	err := dx + dy
	for {
		c.SetPixel(ix0, iy0, col)
		if ix0 == ix1 && iy0 == iy1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			ix0 += sx
		}
		if e2 <= dx {
			err += dx
			iy0 += sy
		}
	}
}

// DrawCross draws a marker centered at (x, y).
func (c *Canvas) DrawCross(x, y float64, r int, col color.RGBA) {
	for i := -r; i <= r; i++ {
		c.SetPixel(int(math.Round(x))+i, int(math.Round(y)), col)
		c.SetPixel(int(math.Round(x)), int(math.Round(y))+i, col)
	}
}

// DrawEdge3D projects and draws a world-space segment, clipping against
// the near plane.
func (c *Canvas) DrawEdge3D(cam *Camera, a, b Vec3, col color.RGBA) {
	ax, ay, aok := cam.project(a, c.W, c.H)
	bx, by, bok := cam.project(b, c.W, c.H)
	switch {
	case aok && bok:
		c.DrawLine(ax, ay, bx, by, col)
	case aok || bok:
		// clip: move the behind-point to the near plane along the segment
		za := a.Sub(cam.Eye).Dot(cam.Target.Sub(cam.Eye).Normalized())
		zb := b.Sub(cam.Eye).Dot(cam.Target.Sub(cam.Eye).Normalized())
		if za == zb {
			return
		}
		const near = 1e-3
		t := (near - za) / (zb - za)
		mid := a.Add(b.Sub(a).Scale(t))
		mx, my, mok := cam.project(mid, c.W, c.H)
		if !mok {
			return
		}
		if aok {
			c.DrawLine(ax, ay, mx, my, col)
		} else {
			c.DrawLine(mx, my, bx, by, col)
		}
	}
}

// DrawBBox3D draws the 12 edges of a world-space bounding box.
func (c *Canvas) DrawBBox3D(cam *Camera, min, max Vec3, col color.RGBA) {
	corners := bboxCorners(min, max)
	for _, e := range bboxEdges {
		c.DrawEdge3D(cam, corners[e[0]], corners[e[1]], col)
	}
}

// DrawObject draws all edges of an object.
func (c *Canvas) DrawObject(cam *Camera, obj *Object, col color.RGBA) {
	for _, e := range obj.Edges {
		if e[0] < len(obj.Vertices) && e[1] < len(obj.Vertices) {
			c.DrawEdge3D(cam, obj.Vertices[e[0]], obj.Vertices[e[1]], col)
		}
	}
}

// DrawPoint3D projects a world point and draws a cross marker.
func (c *Canvas) DrawPoint3D(cam *Camera, p Vec3, r int, col color.RGBA) {
	if x, y, ok := cam.project(p, c.W, c.H); ok {
		c.DrawCross(x, y, r, col)
	}
}

// SavePNG writes the canvas to a PNG file.
func (c *Canvas) SavePNG(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, c.Img)
}
