package main

import "testing"

// TestStrokesStayInsideSilhouette renders a small frame and asserts that no
// background pixel is ever darkened by the stroke pass, i.e. marks cannot
// cross an object outline.
func TestStrokesStayInsideSilhouette(t *testing.T) {
	sc := buildScene()
	cam := buildCameras()[0].Camera
	w, h := 120, 80
	fb := newFramebuffer(w, h)
	renderGBuffer(fb, cam, sc)

	before := make([]byte, len(fb.RGB))
	copy(before, fb.RGB)

	fld := buildField(fb, cam)
	scale := pixelWorldScale(cam, w, h)
	renderStrokes(fb, fld, cam, 1, scale)

	for i := 0; i < w*h; i++ {
		if fb.Pix[i].Hit {
			continue
		}
		for c := 0; c < 3; c++ {
			if fb.RGB[i*3+c] != before[i*3+c] {
				t.Fatalf("background pixel %d channel %d changed by strokes (%d->%d)",
					i, c, before[i*3+c], fb.RGB[i*3+c])
			}
		}
	}
}

// TestFieldDirectionDefined guarantees every visible non-edge pixel gets a
// unit-length stroke direction.
func TestFieldDirectionDefined(t *testing.T) {
	sc := buildScene()
	cam := buildCameras()[0].Camera
	fb := newFramebuffer(120, 80)
	renderGBuffer(fb, cam, sc)
	fld := buildField(fb, cam)
	for i, p := range fb.Pix {
		if !p.Hit || fld.Edge[i] {
			continue
		}
		d := fld.Dir[i]
		if d.Len2() < 0.99 {
			t.Fatalf("pixel %d has undefined stroke direction %v", i, d)
		}
	}
}
