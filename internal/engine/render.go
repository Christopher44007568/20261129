package engine

import (
	"image"
	"image/color"
	"image/png"
	"io"
)

var (
	outlineColor = color.RGBA{0x10, 0x14, 0x18, 0xFF}
	canvasColor  = color.RGBA{0xEE, 0xEE, 0xEE, 0xFF}
	recordGap    = color.RGBA{0x22, 0x22, 0x22, 0xFF}
)

// Renderer renders frames for one fixed scene.
type Renderer struct {
	scene Scene
	audit Audit
}

// NewRenderer binds a scene and its audit.
func NewRenderer(s Scene, a Audit) *Renderer { return &Renderer{scene: s, audit: a} }

// RenderCorrect paints every part with its authored material.
func (r *Renderer) RenderCorrect() *image.RGBA {
	return r.render(func(ri RecordInfo) color.RGBA {
		slot, ok := r.scene.slot(ri.ExpectSlot)
		if !ok {
			return canvasColor
		}
		return slot.Color
	})
}

// RenderBuggy paints every record with the slot the batch actually submitted.
func (r *Renderer) RenderBuggy() *image.RGBA {
	return r.render(func(ri RecordInfo) color.RGBA {
		slot, ok := r.scene.slot(ri.BoundSlot)
		if !ok {
			return canvasColor
		}
		return slot.Color
	})
}

func (r *Renderer) render(resolve func(RecordInfo) color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, r.scene.Width, r.scene.Height))
	fill(img, img.Bounds(), canvasColor)

	for _, info := range r.audit.Instances {
		for _, ri := range info.Records {
			rc := ri.Record.Region
			fill(img, image.Rect(rc.X0, rc.Y0, rc.X1, rc.Y1-1), resolve(ri))
			// divider between the two records of one part
			fill(img, image.Rect(rc.X0, rc.Y1-1, rc.X1, rc.Y1), recordGap)
			drawRect(img, rc, outlineColor)
		}
		rc := info.Instance.Records
		first := r.scene.Records[rc[0]].Region
		last := r.scene.Records[rc[len(rc)-1]].Region
		r.drawPartLabel(img, info, first.X0, first.Y0, last.Y1)
	}
	return img
}

func (r *Renderer) drawPartLabel(img *image.RGBA, info InstanceInfo, x0, y0, y1 int) {
	label := itoa(info.Instance.ID) + "/" + itoa(info.ExpectSlot)
	scale := 3
	w := textWidth(label, scale)
	tx := x0 + (partWidth-w)/2
	ty := y0 + (y1-y0)/2 - (7*scale)/2
	slot, _ := r.scene.slot(info.ExpectSlot)
	drawText(img, label, tx, ty, scale, textOn(slot.Color))
}

// textOn picks black or white so labels stay readable on any material.
func textOn(c color.RGBA) color.RGBA {
	lum := 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	if lum > 150 {
		return color.RGBA{0x10, 0x10, 0x10, 0xFF}
	}
	return color.RGBA{0xF5, 0xF5, 0xF5, 0xFF}
}

// WritePNG encodes an image.
func WritePNG(w io.Writer, img image.Image) error {
	return png.Encode(w, img)
}

func fill(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

func drawRect(img *image.RGBA, r Rect, c color.RGBA) {
	for x := r.X0; x < r.X1; x++ {
		img.SetRGBA(x, r.Y0, c)
		img.SetRGBA(x, r.Y1-1, c)
	}
	for y := r.Y0; y < r.Y1; y++ {
		img.SetRGBA(r.X0, y, c)
		img.SetRGBA(r.X1-1, y, c)
	}
}

func drawText(img *image.RGBA, text string, x, y, scale int, c color.RGBA) {
	cx := x
	for _, ch := range text {
		glyph, ok := font5x7[ch]
		if !ok {
			glyph = font5x7[' ']
		}
		for col := 0; col < 5; col++ {
			for row := 0; row < 7; row++ {
				if glyph[col]&(1<<row) == 0 {
					continue
				}
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						img.SetRGBA(cx+col*scale+dx, y+row*scale+dy, c)
					}
				}
			}
		}
		cx += 6 * scale
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
