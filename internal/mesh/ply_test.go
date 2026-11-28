package mesh

import (
	"math"
	"strings"
	"testing"

	"vcolorcheck/internal/colorspace"
)

const plyWithBadValues = `ply
format ascii 1.0
comment colorspace sRGB
element vertex 3
property float x
property float y
property float z
property float red
property float green
property float blue
property float alpha
element face 1
property list uchar int vertex_indices
end_header
0 0 0 1.6 -0.2 nan 0.5
1 0 0 0.4 0.5 inf -0.1
1 1 0 0.1 0.2 0.3 1
3 0 1 2
`

func TestParsePLYPreservesInvalidValues(t *testing.T) {
	m, err := ParsePLY(strings.NewReader(plyWithBadValues), "bad.ply")
	if err != nil {
		t.Fatal(err)
	}
	if m.ColorSpace != colorspace.SRGB {
		t.Errorf("color space = %v", m.ColorSpace)
	}
	if !m.HasAlpha || len(m.Vertices) != 3 || len(m.Faces) != 1 {
		t.Fatalf("structure wrong: %+v", m)
	}
	if m.Vertices[0].R != 1.6 || m.Vertices[0].G != -0.2 {
		t.Errorf("out-of-range values not preserved: %+v", m.Vertices[0])
	}
	if !math.IsNaN(m.Vertices[0].B) || !math.IsInf(m.Vertices[1].B, 1) {
		t.Errorf("non-finite values not preserved: %+v", m.Vertices)
	}
	if m.Faces[0] != [3]int{0, 1, 2} {
		t.Errorf("face indices = %v", m.Faces[0])
	}
}

func TestParsePLYUcharNormalized(t *testing.T) {
	src := `ply
format ascii 1.0
element vertex 1
property float x
property uchar red
property uchar green
property uchar blue
end_header
0 255 128 0
`
	m, err := ParsePLY(strings.NewReader(src), "u8.ply")
	if err != nil {
		t.Fatal(err)
	}
	v := m.Vertices[0]
	if v.R != 1 || math.Abs(v.G-128.0/255.0) > 1e-9 || v.B != 0 {
		t.Errorf("uchar normalization wrong: %+v", v)
	}
}

func TestParsePLYRejectsBinary(t *testing.T) {
	src := "ply\nformat binary_little_endian 1.0\n"
	if _, err := ParsePLY(strings.NewReader(src), "bin.ply"); err == nil {
		t.Fatal("binary PLY must be rejected")
	}
}

func TestParsePLYMissingColorSpace(t *testing.T) {
	src := strings.Replace(plyWithBadValues, "comment colorspace sRGB\n", "", 1)
	m, err := ParsePLY(strings.NewReader(src), "nospace.ply")
	if err != nil {
		t.Fatal(err)
	}
	if m.ColorSpace != colorspace.Unknown || m.Declared != "" {
		t.Errorf("expected unknown space, got %v token %q", m.ColorSpace, m.Declared)
	}
}
