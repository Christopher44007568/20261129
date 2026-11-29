// Package render draws trail frames onto an in-memory RGBA image and encodes
// them as PNG using only the Go standard library.
package render

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"

	"trailchart/internal/trail"
)

// RGBA is a straight-alpha 8-bit color.
type RGBA struct {
	R, G, B, A uint8
}

// Style groups the visual parameters of a rendered frame.
type Style struct {
	Background RGBA
	Grid       RGBA
	Trail      RGBA
	Outline    RGBA
	Subject    RGBA

	// SubjectRadius is the core radius in pixels.
	SubjectRadius float64
	// OutlineWidth is added around the subject so it stays readable on trails.
	OutlineWidth float64
	// TrailWidth is the thickness of the newest, strongest tail segment.
	TrailWidth float64
}

// DefaultStyle returns a dark chart theme with a cyan subject and amber tail.
func DefaultStyle() Style {
	return Style{
		Background:    RGBA{13, 17, 23, 255},
		Grid:          RGBA{33, 41, 52, 255},
		Trail:         RGBA{255, 176, 64, 255},
		Outline:       RGBA{8, 10, 14, 255},
		Subject:       RGBA{94, 220, 255, 255},
		SubjectRadius: 7,
		OutlineWidth:  2.5,
		TrailWidth:    6,
	}
}

// Canvas is a mutable RGBA frame.
type Canvas struct {
	img *image.RGBA
}

// NewCanvas creates a width*height frame filled with the background color.
func NewCanvas(width, height int, bg RGBA) *Canvas {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i] = bg.R
		img.Pix[i+1] = bg.G
		img.Pix[i+2] = bg.B
		img.Pix[i+3] = bg.A
	}
	return &Canvas{img: img}
}

// Image exposes the underlying image.
func (c *Canvas) Image() *image.RGBA { return c.img }

// blend composites one straight-alpha pixel over the frame (source-over).
func (c *Canvas) blend(x, y int, src RGBA) {
	if !(image.Point{X: x, Y: y}.In(c.img.Rect)) {
		return
	}
	i := c.img.PixOffset(x, y)
	dst := c.img.Pix
	sa := float64(src.A) / 255
	da := float64(dst[i+3]) / 255
	outA := sa + da*(1-sa)
	if outA <= 0 {
		return
	}
	mix := func(s, d uint8) uint8 {
		v := (float64(s)*sa + float64(d)*da*(1-sa)) / outA
		return uint8(math.Round(math.Min(255, math.Max(0, v))))
	}
	dst[i] = mix(src.R, dst[i])
	dst[i+1] = mix(src.G, dst[i+1])
	dst[i+2] = mix(src.B, dst[i+2])
	dst[i+3] = uint8(math.Round(outA * 255))
}

// disk paints a filled circle with a uniform color.
func (c *Canvas) disk(cx, cy, radius float64, col RGBA) {
	if radius <= 0 {
		return
	}
	r2 := radius * radius
	x0 := int(math.Floor(cx - radius))
	x1 := int(math.Ceil(cx + radius))
	y0 := int(math.Floor(cy - radius))
	y1 := int(math.Ceil(cy + radius))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			if dx*dx+dy*dy <= r2 {
				c.blend(x, y, col)
			}
		}
	}
}

// DrawGrid paints faint vertical and horizontal guide lines.
func (c *Canvas) DrawGrid(step int, col RGBA) {
	if step <= 0 {
		return
	}
	b := c.img.Bounds()
	for x := b.Min.X; x < b.Max.X; x++ {
		if (x-b.Min.X)%step == 0 {
			for y := b.Min.Y; y < b.Max.Y; y++ {
				c.blend(x, y, col)
			}
		}
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		if (y-b.Min.Y)%step == 0 {
			for x := b.Min.X; x < b.Max.X; x++ {
				c.blend(x, y, col)
			}
		}
	}
}

// DrawTrail renders samples oldest-first. Alpha tracks each sample's strength
// and the stroke tapers toward the oldest sample, so motion reads as a fading
// comet tail. The newest sample is never drawn on top of the subject because
// DrawSubject is called afterwards.
func (c *Canvas) DrawTrail(samples []trail.Sample, style Style) {
	n := len(samples)
	if n == 0 {
		return
	}
	for i, s := range samples {
		// Relative age in [0,1]: 0 is oldest, 1 is newest.
		age := 1.0
		if n > 1 {
			age = float64(i) / float64(n-1)
		}
		alpha := math.Min(1, math.Max(0, s.Strength)) * float64(style.Trail.A) / 255
		col := style.Trail
		col.A = uint8(math.Round(alpha * 255))
		radius := (0.35 + 0.65*age) * style.TrailWidth / 2
		if i == 0 {
			c.disk(s.Pos.X, s.Pos.Y, radius, col)
			continue
		}
		// Interpolate disks between successive samples so long steps stay
		// connected regardless of per-frame movement distance.
		prev := samples[i-1].Pos
		dist := math.Hypot(s.Pos.X-prev.X, s.Pos.Y-prev.Y)
		steps := int(math.Ceil(dist / math.Max(1, radius*0.8)))
		for k := 1; k <= steps; k++ {
			t := float64(k) / float64(steps)
			c.disk(
				prev.X+(s.Pos.X-prev.X)*t,
				prev.Y+(s.Pos.Y-prev.Y)*t,
				radius,
				col,
			)
		}
	}
}

// DrawSubject paints a dark outline ring behind a bright core. Drawing it last
// guarantees the moving point is never occluded by its own trail.
func (c *Canvas) DrawSubject(p trail.Point, style Style) {
	c.disk(p.X, p.Y, style.SubjectRadius+style.OutlineWidth, style.Outline)
	c.disk(p.X, p.Y, style.SubjectRadius, style.Subject)
}

// SavePNG encodes the frame to path.
func SavePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

var _ color.Color = RGBA{}

// RGBA implements color.Color.
func (c RGBA) RGBA() (uint32, uint32, uint32, uint32) {
	r := uint32(c.R)
	g := uint32(c.G)
	b := uint32(c.B)
	a := uint32(c.A)
	return r * 0x101, g * 0x101, b * 0x101, a * 0x101
}
