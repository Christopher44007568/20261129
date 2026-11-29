package engine

import (
	"image"
	"image/color"
)

// HeatStats accumulates per-instance color distance while a heatmap is built.
type HeatStats struct {
	sum     []float64
	samples []int
	changed []int
}

// NewHeatStats creates stats sized for instanceCount parts.
func NewHeatStats(instanceCount int) HeatStats {
	return HeatStats{
		sum:     make([]float64, instanceCount),
		samples: make([]int, instanceCount),
		changed: make([]int, instanceCount),
	}
}

// changeThreshold is the normalized distance above which a pixel counts as
// changed. It keeps divider lines and rounding noise out of the count.
const changeThreshold = 0.01

// Add records one pixel distance for an instance.
func (h *HeatStats) Add(instanceID int, distance float64) {
	if instanceID < 0 || instanceID >= len(h.samples) {
		return
	}
	h.sum[instanceID] += distance
	h.samples[instanceID]++
	if distance > changeThreshold {
		h.changed[instanceID]++
	}
}

// Mean returns the mean normalized distance of an instance, 0..1.
func (h HeatStats) Mean(instanceID int) float64 {
	if instanceID < 0 || instanceID >= len(h.samples) || h.samples[instanceID] == 0 {
		return 0
	}
	return h.sum[instanceID] / float64(h.samples[instanceID])
}

// ChangedFraction returns the share of an instance's pixels that differ.
func (h HeatStats) ChangedFraction(instanceID int) float64 {
	if instanceID < 0 || instanceID >= len(h.samples) || h.samples[instanceID] == 0 {
		return 0
	}
	return float64(h.changed[instanceID]) / float64(h.samples[instanceID])
}

// Heatmap compares a rendered frame against the correct frame and writes a
// green/amber/red heatmap of per-pixel color distance plus a gradient legend.
func (r *Renderer) Heatmap(correct, actual *image.RGBA) (*image.RGBA, HeatStats) {
	heat := image.NewRGBA(correct.Bounds())
	stats := NewHeatStats(len(r.audit.Instances))
	fill(heat, heat.Bounds(), canvasColor)

	b := correct.Bounds()
	for y := b.Min.Y; y < b.Max.Y-legendHeight; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			d := colorDistance(correct.RGBAAt(x, y), actual.RGBAAt(x, y))
			heat.SetRGBA(x, y, heatLUT(d))
			if insID, ok := r.scene.InstanceAt(x, y); ok {
				stats.Add(insID, d)
			}
		}
	}
	r.drawLegend(heat)
	return heat, stats
}

func (r *Renderer) drawLegend(img *image.RGBA) {
	y0 := r.scene.Height - legendHeight
	fill(img, image.Rect(0, y0, r.scene.Width, r.scene.Height),
		color.RGBA{0xFA, 0xFA, 0xFA, 0xFF})
	barX0, barX1 := 10, r.scene.Width-10
	barY0, barY1 := y0+6, y0+18
	for x := barX0; x < barX1; x++ {
		d := float64(x-barX0) / float64(barX1-barX0)
		fill(img, image.Rect(x, barY0, x+1, barY1), heatLUT(d))
	}
	drawText(img, "0", barX0, barY1+2, 2, outlineColor)
	end := "100%"
	drawText(img, end, barX1-textWidth(end, 2), barY1+2, 2, outlineColor)
}

// heatLUT maps a normalized 0..1 distance onto green -> amber -> red.
func heatLUT(d float64) color.RGBA {
	if d < 0 {
		d = 0
	}
	if d > 1 {
		d = 1
	}
	if d < 0.5 {
		t := d / 0.5
		return color.RGBA{
			R: uint8(60 + t*195),
			G: uint8(190 - t*60),
			B: 60,
			A: 255,
		}
	}
	t := (d - 0.5) / 0.5
	return color.RGBA{
		R: 255,
		G: uint8(130 * (1 - t)),
		B: uint8(60 * (1 - t)),
		A: 255,
	}
}

func colorDistance(a, b color.RGBA) float64 {
	dr := float64(a.R) - float64(b.R)
	dg := float64(a.G) - float64(b.G)
	db := float64(a.B) - float64(b.B)
	max := float64(255) * 1.7320508075688772 // sqrt(3)
	return (dr*dr + dg*dg + db*db) / (max * max)
}
