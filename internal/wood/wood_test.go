package wood

import (
	"image"
	"math"
	"testing"
)

func TestPrimaryRaysReachDistinctFaces(t *testing.T) {
	cases := []struct {
		name string
		spec *Specimen
		face Face
		from Vec3
		to   Vec3
	}{
		{"transverse", NewBoxSpecimen(), FaceTransverse, V(0, 0, 1.4), V(0, 0, 0.24)},
		{"tangential", NewBoxSpecimen(), FaceRight, V(1.4, -0.2, 0), V(0.52, -0.2, 0)},
	}
	oblique := NewObliqueSpecimen()
	cases = append(cases, struct {
		name string
		spec *Specimen
		face Face
		from Vec3
		to   Vec3
	}{"oblique", oblique, FaceOblique, V(0.23, 0.02, -0.03).Add(oblique.ObliqueN.Mul(1.4)), V(0.23, 0.02, -0.03)})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := tc.to.Sub(tc.from).Normalize()
			hit, ok := tc.spec.Intersect(tc.from, dir)
			if !ok {
				t.Fatalf("ray missed specimen")
			}
			if hit.Face != tc.face {
				t.Fatalf("hit face %s, want %s", hit.Face, tc.face)
			}
		})
	}
}

func TestSharedSectionEdgesRetainSameField(t *testing.T) {
	field := NewField(20261129)
	box := NewBoxSpecimen()
	obliqueSpec := NewObliqueSpecimen()
	oblique := obliqueSpec.PlaneFor(FaceOblique)

	boxSeams := []struct {
		name string
		a, b Face
		p    Vec3
	}{
		{"end-side", FaceTransverse, FaceRight, V(0.52, 0, 0.24)},
		{"end-top", FaceTransverse, FaceTop, V(0, 0.38, 0.24)},
		{"side-top", FaceRight, FaceTop, V(0.52, 0.38, 0)},
	}
	for _, seam := range boxSeams {
		assertSeam(t, box, field, seam.name, seam.a, seam.b, seam.p)
	}

	obliqueSeams := []struct {
		name string
		a    Face
		p    Vec3
	}{
		{"end-oblique", FaceTransverse, seamPoint(obliqueSpec.PlaneFor(FaceTransverse), oblique, 0)},
		{"side-oblique", FaceRight, seamPoint(obliqueSpec.PlaneFor(FaceRight), oblique, 0)},
		{"top-oblique", FaceTop, seamPoint(obliqueSpec.PlaneFor(FaceTop), oblique, 0)},
	}
	for _, seam := range obliqueSeams {
		assertSeam(t, obliqueSpec, field, seam.name, seam.a, FaceOblique, seam.p)
	}
}

func assertSeam(t *testing.T, spec *Specimen, field *Field, name string, a, b Face, p Vec3) {
	t.Helper()
	pa, pb := spec.PlaneFor(a), spec.PlaneFor(b)
	if math.Abs(pa.Signed(p)) > 1e-9 || math.Abs(pb.Signed(p)) > 1e-9 {
		t.Fatalf("%s: seam point %v is not on both faces", name, p)
	}
	for _, plane := range spec.Planes {
		if plane.Signed(p) > 1e-9 {
			t.Fatalf("%s: seam point is outside %s support", name, plane.Face)
		}
	}
	// Arrive at the same edge from two different exposed faces. Both rays must
	// recover the identical world point and field sample.
	var got []Sample
	for _, normal := range []Vec3{pa.Normal, pb.Normal} {
		origin := p.Add(normal.Mul(1.1))
		hit, ok := spec.Intersect(origin, normal.Mul(-1))
		if !ok {
			t.Fatalf("%s: seam ray missed", name)
		}
		if hit.Point.Sub(p).Len() > 1e-8 {
			t.Fatalf("%s: ray landed at %v, want %v", name, hit.Point, p)
		}
		got = append(got, field.SampleAt(hit.Point))
	}
	if math.Abs(got[0].Density-got[1].Density) > 1e-10 ||
		math.Abs(got[0].Phase-got[1].Phase) > 1e-10 ||
		math.Abs(got[0].Radial-got[1].Radial) > 1e-10 {
		t.Fatalf("%s: field changed at shared edge: %+v / %+v", name, got[0], got[1])
	}
}

func seamPoint(a, b Plane, fixed float64) Vec3 {
	// a is an axis-aligned box support. Fix its coordinate, then solve the
	// oblique plane with the other two coordinates at the origin.
	switch {
	case math.Abs(a.Normal.Z) > 0.5:
		z := a.Offset
		return V((b.Offset-b.Normal.Z*z)/b.Normal.X, fixed, z)
	case math.Abs(a.Normal.X) > 0.5:
		px := a.Offset
		return V(px, fixed, (b.Offset-b.Normal.X*px)/b.Normal.Z)
	default:
		py := a.Offset
		return V(fixed, py, (b.Offset-b.Normal.Y*py)/b.Normal.Z)
	}
}

func TestDensityContainsEarlyAndLateWood(t *testing.T) {
	field := NewField(20261129)
	cx, cy := field.PithCenter(0.08)
	minDensity, maxDensity := 1.0, 0.0
	lastRing := -1
	rings := 0
	for i := 0; i <= 240; i++ {
		x := cx + field.RadiusX*0.48*float64(i)/240
		s := field.SampleAt(V(x, cy, 0.08))
		minDensity = math.Min(minDensity, s.Density)
		maxDensity = math.Max(maxDensity, s.Density)
		if s.Ring != lastRing {
			rings++
			lastRing = s.Ring
		}
	}
	if minDensity > 0.28 || maxDensity < 0.58 {
		t.Fatalf("density contrast too small: %.3f .. %.3f", minDensity, maxDensity)
	}
	if rings < 12 {
		t.Fatalf("only %d annual rings across radius", rings)
	}
}

func TestEveryViewRendersGeometry(t *testing.T) {
	field := NewField(20261129)
	for _, view := range DefaultViews() {
		spec := SpecimenForView(view.Name)
		img := RenderSpecimen(field, spec, view, RenderOptions{
			Width: 72, Height: 54, Supersample: 1,
		})
		if img.Bounds() != image.Rect(0, 0, 72, 54) {
			t.Fatalf("%s: unexpected bounds %v", view.Name, img.Bounds())
		}
		nonBackground := 0
		for y := 0; y < 54; y++ {
			for x := 0; x < 72; x++ {
				i := y*img.Stride + x*4
				if img.Pix[i] < 200 || img.Pix[i+1] < 180 {
					nonBackground++
				}
			}
		}
		if nonBackground < 100 {
			t.Fatalf("%s: almost no wood pixels (%d)", view.Name, nonBackground)
		}
	}
}

func TestEachViewIsDominatedByItsTargetFace(t *testing.T) {
	for _, view := range DefaultViews() {
		spec := SpecimenForView(view.Name)
		target := faceForView(view.Name)
		cam := NewCamera(view, 1.3333)
		total, targetPixels := 0, 0
		for y := 0; y < 60; y++ {
			for x := 0; x < 80; x++ {
				o, d := cam.Ray((float64(x)+0.5)/80, (float64(y)+0.5)/60)
				hit, ok := spec.Intersect(o, d)
				if !ok {
					continue
				}
				total++
				if hit.Face == target {
					targetPixels++
				}
			}
		}
		if total == 0 || targetPixels*3 < total*2 {
			t.Fatalf("%s: target face %s covers only %d/%d pixels",
				view.Name, target, targetPixels, total)
		}
	}
}

func faceForView(name string) Face {
	switch name {
	case "transverse":
		return FaceTransverse
	case "tangential":
		return FaceRight
	default:
		return FaceOblique
	}
}
