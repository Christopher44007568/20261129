package colorspace

import (
	"math"
	"testing"
)

func TestParse(t *testing.T) {
	cases := map[string]Space{
		"sRGB":   SRGB,
		" srgb ": SRGB,
		"linear": Linear,
		"":       Unknown,
		"gamma9": Unknown,
	}
	for in, want := range cases {
		if got := Parse(in); got != want {
			t.Errorf("Parse(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestSRGBRoundTrip(t *testing.T) {
	for _, v := range []float64{0, 0.001, 0.04, 0.5, 0.9, 1} {
		back := EncodeFromLinear(DecodeToLinear(v, SRGB), SRGB)
		if math.Abs(back-v) > 1e-12 {
			t.Errorf("round trip %v -> %v", v, back)
		}
	}
}

func TestLinearIsIdentity(t *testing.T) {
	v := 0.37
	if got := DecodeToLinear(v, Linear); got != v {
		t.Errorf("linear decode changed value: %v", got)
	}
	if got := EncodeFromLinear(v, Linear); got != v {
		t.Errorf("linear encode changed value: %v", got)
	}
}

func TestUnknownAssumesSRGB(t *testing.T) {
	v := 0.5
	if got := DecodeToLinear(v, Unknown); got != DecodeToLinear(v, SRGB) {
		t.Errorf("unknown decode should match sRGB: %v", got)
	}
}

func TestDoubleEncodingLooksWashedOut(t *testing.T) {
	// Documenting the "raw preview" failure mode: treating encoded sRGB
	// as linear and re-encoding it must raise mid-tone values.
	raw := 0.5
	naive := EncodeFromLinear(raw, SRGB)
	correct := EncodeFromLinear(DecodeToLinear(raw, SRGB), SRGB)
	if !(naive > correct) {
		t.Fatalf("naive pipeline not brighter: naive=%v correct=%v", naive, correct)
	}
	if math.Abs(correct-raw) > 1e-12 {
		t.Fatalf("correct pipeline changed input: %v vs %v", correct, raw)
	}
}
