package main

import (
	"image"
	"testing"
)

func TestValidateHealthyAsset(t *testing.T) {
	a := Asset{ID: "ok", Name: "OK", MaxDimMeters: 1.0,
		Mesh: sphereMesh(0.5, 16, 12, mat("m", 0.5, 0.5, 0.5))}
	if issues := Validate(a); len(issues) != 0 {
		t.Fatalf("expected no issues, got %v", issues)
	}
}

func TestValidateMissingMaterial(t *testing.T) {
	a := Asset{ID: "x", MaxDimMeters: 1.0,
		Mesh: sphereMesh(0.5, 8, 6, Material{Present: false})}
	if statusOf(Validate(a)) != StatusError {
		t.Fatal("missing material must be an error")
	}
}

func TestValidateFlippedNormals(t *testing.T) {
	m := cubeMesh(1, mat("m", 0.5, 0.5, 0.5))
	for i := range m.Normals {
		m.Normals[i] = m.Normals[i].Mul(-1)
	}
	a := Asset{ID: "x", MaxDimMeters: 1.0, Mesh: m}
	if statusOf(Validate(a)) != StatusError {
		t.Fatal("flipped normals must be an error")
	}
}

func TestValidateDegenerateUV(t *testing.T) {
	m := cubeMesh(1, mat("m", 0.5, 0.5, 0.5))
	for i := range m.UVs {
		m.UVs[i] = Vec2{}
	}
	a := Asset{ID: "x", MaxDimMeters: 1.0, Mesh: m}
	if statusOf(Validate(a)) != StatusError {
		t.Fatal("degenerate UVs must be an error")
	}
}

func TestRenderUniformFrameAndNoBlackPlaceholder(t *testing.T) {
	missing := Asset{ID: "g", MaxDimMeters: 1.0,
		Mesh: sphereMesh(0.5, 16, 12, Material{Present: false})}
	img := RenderThumbnail(missing, 128)
	c := img.RGBAAt(64, 64)
	if c.R < 40 && c.G < 40 && c.B < 40 {
		t.Fatalf("missing-material placeholder is near black: %v", c)
	}

	// same camera/background: corner pixels identical across assets
	a := RenderThumbnail(Asset{ID: "a", MaxDimMeters: 1,
		Mesh: cubeMesh(1, mat("m", 0.5, 0.5, 0.5))}, 128)
	b := RenderThumbnail(Asset{ID: "b", MaxDimMeters: 5,
		Mesh: sphereMesh(2.5, 12, 8, mat("m", 0.5, 0.5, 0.5))}, 128)
	if a.RGBAAt(2, 2) != b.RGBAAt(2, 2) {
		t.Fatal("background differs between thumbnails")
	}
	if !image.Pt(0, 0).In(a.Bounds()) {
		t.Fatal("bad bounds")
	}
}
