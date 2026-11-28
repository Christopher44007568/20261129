package render

import (
	"image/color"

	"vcolorcheck/internal/check"
	"vcolorcheck/internal/mesh"
)

// drawMarkers paints one filled square per anomaly vertex, choosing
// color by anomaly category. Markers are depth tested against the
// shaded mesh so back-facing vertices stay occluded.
func (r *renderer) drawMarkers(fb *Framebuffer, m *mesh.Mesh,
	rep *check.Report, normals [][3]float64) {

	const half = 4
	for idx := range m.Vertices {
		if !rep.IsTarget(idx) {
			continue
		}
		x, y, depth := r.cam.project(pos(m.Vertices[idx]))
		sx := int((x*0.5 + 0.5) * float64(r.w))
		sy := int((1 - (y*0.5 + 0.5)) * float64(r.h))
		marker := markerColor(rep, idx)
		for dy := -half; dy <= half; dy++ {
			for dx := -half; dx <= half; dx++ {
				px, py := sx+dx, sy+dy
				if px < 0 || py < 0 || px >= fb.w || py >= fb.h {
					continue
				}
				i := py*fb.w + px
				if depth >= fb.depth[i] {
					continue
				}
				fb.depth[i] = depth
				set := fb.img.Pix[i*4 : i*4+4 : i*4+4]
				set[0], set[1], set[2], set[3] = marker.R, marker.G, marker.B, 255
			}
		}
	}
}

func markerColor(rep *check.Report, idx int) color.NRGBA {
	issue := findIssue(rep, idx)
	set := 0
	if issue.Kinds&check.Range != 0 {
		set++
	}
	if issue.Kinds&check.Alpha != 0 {
		set++
	}
	if issue.Kinds&check.ColorSpace != 0 {
		set++
	}
	if set > 1 {
		return MarkerMulti
	}
	switch {
	case issue.Kinds&check.Range != 0:
		return MarkerRange
	case issue.Kinds&check.Alpha != 0:
		return MarkerAlpha
	default:
		return MarkerColorSpace
	}
}

// findIssue is a small linear lookup; reports typically hold far fewer
// issues than total vertices.
func findIssue(rep *check.Report, idx int) check.Issue {
	for _, is := range rep.Issues {
		if is.Vertex == idx {
			return is
		}
	}
	return check.Issue{Vertex: idx}
}

// drawLegend stamps the category color key onto the upper-left corner.
// Text labels are intentionally avoided so the renderer stays
// dependency-free; meanings are documented in the report and README.
func (r *renderer) drawLegend(fb *Framebuffer, rep *check.Report) {
	swatches := []color.NRGBA{MarkerRange, MarkerAlpha, MarkerColorSpace, MarkerMulti}
	const size, gap, pad = 18, 8, 12
	for i, c := range swatches {
		x0 := pad + i*(size+gap)
		y0 := pad
		fillRect(fb, x0, y0, size, size, c)
	}
}

func fillRect(fb *Framebuffer, x, y, w, h int, c color.NRGBA) {
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			px, py := x+dx, y+dy
			if px < 0 || py < 0 || px >= fb.w || py >= fb.h {
				continue
			}
			i := py*fb.w + px
			pix := fb.img.Pix[i*4 : i*4+4 : i*4+4]
			pix[0], pix[1], pix[2], pix[3] = c.R, c.G, c.B, 255
		}
	}
}
