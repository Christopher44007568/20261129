package colorfx

import (
	"math"
	"testing"
)

func approxEq(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v (tol %v)", name, got, want, tol)
	}
}

func TestSRGBTransferRoundTrip(t *testing.T) {
	for _, c := range []float64{0, 0.03, 0.18, 0.5, 0.9, 1} {
		back := SRGBToLinear(LinearToSRGB(c))
		approxEq(t, "sRGB roundtrip", back, c, 1e-9)
	}
	if got := LinearToSRGB(SRGBToLinear(0.5)); math.Abs(got-0.5) > 1e-9 {
		t.Fatalf("mid-gray roundtrip failed: %v", got)
	}
}

func TestPrimariesRoundTrip(t *testing.T) {
	// Any in-gamut Rec.2020 color must survive Rec.2020 -> XYZ -> Rec.2020.
	original := Vec3{X: 0.35, Y: 0.6, Z: 0.2}
	xyz := Rec2020ToXYZ.Mul(original)
	back := XYZToRec2020.Mul(xyz)
	approxEq(t, "R", back.X, original.X, 2e-4)
	approxEq(t, "G", back.Y, original.Y, 2e-4)
	approxEq(t, "B", back.Z, original.Z, 2e-4)
}

func TestOKLabRoundTrip(t *testing.T) {
	for _, g := range []Gamut{Rec2020Gamut, SRGBGamut} {
		rgb := Vec3{X: 0.42, Y: 0.55, Z: 0.31}
		lab := g.toLab(rgb)
		back := g.fromLab(lab)
		approxEq(t, "lab R", back.X, rgb.X, 2e-4)
		approxEq(t, "lab G", back.Y, rgb.Y, 2e-4)
		approxEq(t, "lab B", back.Z, rgb.Z, 2e-4)
	}
}

func TestToneCurveStaysInRange(t *testing.T) {
	for _, d := range []Display{WideGamut(), SRGB()} {
		curve := NewToneCurve(d)
		for _, nits := range []float64{0, 50, 100, 200, 400, 800, 10000} {
			got := curve.Apply(nits / SDRWhiteNits)
			if got < 0 || got > 1.0 {
				t.Errorf("%s: Apply(%v nits)=%v outside display range", d.Name, nits, got)
			}
		}
	}
}

func TestToneCurveMonotonic(t *testing.T) {
	for _, d := range []Display{WideGamut(), SRGB()} {
		curve := NewToneCurve(d)
		prev := 0.0
		for x := 0.0; x <= 12.0; x += 0.05 {
			got := curve.Apply(x)
			if got < prev-1e-12 {
				t.Errorf("%s: curve not monotonic at %v (%v < %v)", d.Name, x, got, prev)
			}
			prev = got
		}
	}
}

func TestToneCurveWideKeepsMoreHighlightDetail(t *testing.T) {
	wide := NewToneCurve(WideGamut())
	std := NewToneCurve(SRGB())
	// At 300 nits the ordinary panel is already at its peak, whereas the HDR
	// panel keeps headroom, so its encoded value stays below the SDR value.
	if wide.Apply(3) >= std.Apply(3) {
		t.Fatalf("expected HDR panel to retain headroom: wide=%v sdr=%v",
			wide.Apply(3), std.Apply(3))
	}
	// Both must still order highlights above SDR white.
	if wide.Apply(3) <= wide.Apply(1) {
		t.Fatal("HDR highlight must be brighter than its SDR white")
	}
}

func TestCompressToGamutHuePreserved(t *testing.T) {
	// A saturated Rec.2020 teal is outside the sRGB gamut (negative / >1
	// components after conversion).
	teal := Vec3{X: 0.05, Y: 0.95, Z: 0.78}
	inSRGB := SRGBLinearFromRec2020(teal)
	if InDisplayGamut(inSRGB) {
		t.Fatal("test fixture should be out of sRGB gamut")
	}

	before := OKLabToLCh(SRGBToOKLab(inSRGB))
	out := CompressToGamut(inSRGB, SRGBGamut)
	if !InDisplayGamut(out) {
		t.Fatalf("compressed color still out of gamut: %v", out)
	}
	after := OKLabToLCh(SRGBToOKLab(out))

	// Hue must be stable; lightness is held; only chroma may shrink.
	dh := math.Abs(angleDiff(before.H, after.H))
	if dh > 0.02 {
		t.Errorf("hue shifted by %v rad during compression", dh)
	}
	approxEq(t, "lightness", after.L, before.L, 1e-3)
	if after.C > before.C+1e-9 {
		t.Errorf("chroma increased during compression: %v > %v", after.C, before.C)
	}
}

func TestCompressInGamutUnchanged(t *testing.T) {
	c := Vec3{X: 0.2, Y: 0.4, Z: 0.3}
	out := CompressToGamut(c, SRGBGamut)
	approxEq(t, "R", out.X, c.X, 1e-12)
	approxEq(t, "G", out.Y, c.Y, 1e-12)
	approxEq(t, "B", out.Z, c.Z, 1e-12)
}

func TestDesaturateReducesChroma(t *testing.T) {
	rgb := Vec3{X: 0.8, Y: 0.2, Z: 0.3}
	full := OKLabToLCh(SRGBToOKLab(rgb))
	desat := OKLabToLCh(SRGBToOKLab(Desaturate(rgb, SRGBGamut, 0.5)))
	if desat.C >= full.C {
		t.Fatalf("desaturation did not reduce chroma: %v >= %v", desat.C, full.C)
	}
	if math.Abs(desat.L-full.L) > 2e-4 {
		t.Error("desaturation changed lightness")
	}
}

func angleDiff(a, b float64) float64 {
	d := a - b
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	for d < -math.Pi {
		d += 2 * math.Pi
	}
	return d
}
