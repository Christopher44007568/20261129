package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateAssets(t *testing.T) {
	dir := t.TempDir()
	results, err := generateAssets(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != len(renderTargets) {
		t.Fatalf("got %d results, want %d", len(results), len(renderTargets))
	}
	assertPNGSize(t, filepath.Join(dir, "source.png"), sceneWidth, sceneHeight)
	for _, result := range results {
		assertPNGSize(t, filepath.Join(dir, result.native), result.target.w, result.target.h)
		assertPNGSize(t, filepath.Join(dir, result.magnified),
			result.target.w*result.target.scale, result.target.h*result.target.scale)
	}
	assertPNGSize(t, filepath.Join(dir, "contact_sheet.png"), 2400, 624)
	index, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if len(index) < 2000 {
		t.Fatalf("gallery is unexpectedly small: %d bytes", len(index))
	}
}

func assertPNGSize(t *testing.T, path string, wantW, wantH int) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != wantW || img.Bounds().Dy() != wantH {
		t.Fatalf("%s = %dx%d, want %dx%d", path,
			img.Bounds().Dx(), img.Bounds().Dy(), wantW, wantH)
	}
}
