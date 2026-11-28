package render

import (
	"image"
	"image/color"
	"math"

	"vcolorcheck/internal/check"
	"vcolorcheck/internal/colorspace"
	"vcolorcheck/internal/mesh"
)

// Mode selects one of the three required previews.
type Mode int

const (
	// Raw reproduces the material preview before fixing: it trusts the
	// header blindly (treating any declaration as usable) and runs the
	// naive pipeline that washes out / brightens mislabeled sRGB data.
	Raw Mode = iota
	// Corrected applies report fixes only at flagged target vertices and
	// renders with a correct linear-light pipeline.
	Corrected
	// Highlight draws a neutral shaded mesh and marks every anomaly vertex.
	Highlight
)

// Highlight marker colors (sRGB), shared by legend and markers.
var (
	MarkerRange      = color.NRGBA{R: 255, G: 64, B: 64, A: 255} // red
	MarkerAlpha      = color.NRGBA{R: 0, G: 160, B: 255, A: 255} // blue
	MarkerColorSpace = color.NRGBA{R: 255, G: 190, B: 0, A: 255} // amber
	MarkerMulti      = color.NRGBA{R: 200, G: 0, B: 220, A: 255} // magenta
	MarkerOK         = color.NRGBA{R: 235, G: 235, B: 235, A: 255}
)

// Render draws the requested preview at w x h.
func Render(m *mesh.Mesh, rep *check.Report, mode Mode, w, h int) *image.NRGBA {
	r := &renderer{w: w, h: h, cam: NewCamera(m), mode: mode}
	normals := VertexNormals(m)
	fb := NewFramebuffer(w, h)

	for _, face := range m.Faces {
		var verts [3]screenVert
		for j, idx := range face {
			verts[j] = r.buildVertex(m, rep, normals, idx)
		}
		fb.RasterizeTriangle(verts[0], verts[1], verts[2])
	}

	if mode == Highlight {
		r.drawMarkers(fb, m, rep, normals)
	}
	r.drawLegend(fb, rep)
	return fb.Image()
}

type renderer struct {
	w, h int
	cam  Camera
	mode Mode
}

func (r *renderer) buildVertex(m *mesh.Mesh, rep *check.Report,
	normals [][3]float64, idx int) screenVert {

	src := m.Vertices[idx]
	switch r.mode {
	case Corrected:
		// Only flagged vertices changed; CorrectedVertex is identity
		// for healthy vertices.
		src = rep.CorrectedVertex(idx)
	case Highlight:
		src.R, src.G, src.B = 0.8, 0.8, 0.8
		src.A = 1
	}

	space := r.effectiveSpace(m, rep)
	lin := [3]float64{
		colorspace.DecodeToLinear(src.R, space),
		colorspace.DecodeToLinear(src.G, space),
		colorspace.DecodeToLinear(src.B, space),
	}

	col := litVertex(lin, normals[idx])
	col.A = src.A

	if r.mode == Raw {
		col = naiveShade(src, normals[idx])
	}

	x, y, depth := r.cam.project(pos(m.Vertices[idx]))
	return screenVert{
		sx:    (x*0.5 + 0.5) * float64(r.w),
		sy:    (1 - (y*0.5 + 0.5)) * float64(r.h),
		depth: depth,
		col:   col,
	}
}

// effectiveSpace resolves which encoding a vertex's raw channels use.
func (r *renderer) effectiveSpace(m *mesh.Mesh, rep *check.Report) colorspace.Space {
	if r.mode == Raw {
		if m.ColorSpace == colorspace.Unknown {
			return colorspace.SRGB
		}
		return m.ColorSpace
	}
	return rep.Assumed
}

// naiveShade reproduces the original preview bug: raw encoded channels
// are treated as if they were already linear (no transfer-function
// decode), shaded directly and then sRGB-encoded on output. For real
// sRGB source data this double-encodes and the result looks washed out.
func naiveShade(src mesh.Vertex, normal [3]float64) LinearRGBA {
	// The original preview still has to least framebuffer-level
	// clipping: non-finite values cannot reach the 8-bit target, so
	// they resolve to 0 while finite over-range values stay intact
	// until output encoding.
	lin := [3]float64{rawClip(src.R), rawClip(src.G), rawClip(src.B)}
	col := litVertex(lin, normal)
	col.A = rawClip(src.A)
	return col
}

func rawClip(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return v
}
