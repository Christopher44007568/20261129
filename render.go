package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// savePNG writes a float image as 8-bit PNG with clamping and a simple
// gamma 2.2 encode for display.
func savePNG(im *FImage, path string) error {
	out := image.NewRGBA(image.Rect(0, 0, im.W, im.H))
	for y := 0; y < im.H; y++ {
		for x := 0; x < im.W; x++ {
			r, g, b := im.At(x, y)
			enc := func(v float64) uint8 {
				v = math.Pow(clamp(v, 0, 1), 1/2.2)
				return uint8(v*255 + 0.5)
			}
			out.SetRGBA(x, y, color.RGBA{enc(r), enc(g), enc(b), 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, out)
}

// RenderCross lays the six faces out as a 4x3 horizontal cross:
//
//	        +Y
//	-X      +Z      +X      -Z
//	        -Y
func RenderCross(c *Cubemap) *FImage {
	n := c.N
	im := NewFImage(4*n, 3*n)
	// Dark background for empty cells.
	for i := range im.Pix {
		im.Pix[i] = 0.08
	}
	place := func(face, cx, cy int) {
		for j := 0; j < n; j++ {
			for i := 0; i < n; i++ {
				r, g, b := c.Faces[face].At(i, j)
				im.Set(cx*n+i, cy*n+j, r, g, b)
			}
		}
	}
	place(PosY, 1, 0)
	place(NegX, 0, 1)
	place(PosZ, 1, 1)
	place(PosX, 2, 1)
	place(NegZ, 3, 1)
	place(NegY, 1, 2)
	return im
}

// RenderStrip lays all six faces in a single row, each framed with a
// border in its axis-marker color: +X -X +Y -Y +Z -Z.
func RenderStrip(c *Cubemap) *FImage {
	n := c.N
	im := NewFImage(6*n, n)
	borderCol := [numFaces][3]float64{
		{1, 0.15, 0.15}, {0.1, 0.9, 0.9}, {1, 1, 1},
		{0.4, 0.4, 0.4}, {0.2, 0.9, 0.2}, {0.9, 0.2, 0.9},
	}
	for f := 0; f < numFaces; f++ {
		for j := 0; j < n; j++ {
			for i := 0; i < n; i++ {
				r, g, b := c.Faces[f].At(i, j)
				if i < 2 || i >= n-2 || j < 2 || j >= n-2 {
					bc := borderCol[f]
					r, g, b = bc[0], bc[1], bc[2]
				}
				im.Set(f*n+i, j, r, g, b)
			}
		}
	}
	return im
}

// RenderView re-renders an equirectangular view from the cubemap with
// the camera rotated by (yaw, pitch, roll) in degrees. Because sampling
// is direction-based and continuous across faces, rotating the camera
// does not introduce seam flicker.
func RenderView(c *Cubemap, w, h int, yaw, pitch, roll float64) *FImage {
	im := NewFImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			u := (float64(x) + 0.5) / float64(w)
			v := (float64(y) + 0.5) / float64(h)
			d := rotate(equirectToDir(u, v), yaw, pitch, roll)
			r, g, b := c.Sample(d)
			im.Set(x, y, r, g, b)
		}
	}
	return im
}
