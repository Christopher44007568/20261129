package main

import (
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestOpticalProfiles(t *testing.T) {
	wantSizes := []int{16, 24, 48}
	wantStrokes := []int{1, 2, 3}
	if len(opticalProfiles) != len(wantSizes) {
		t.Fatalf("got %d profiles, want %d", len(opticalProfiles), len(wantSizes))
	}
	for i, prof := range opticalProfiles {
		if prof.Size != wantSizes[i] || prof.Stroke != wantStrokes[i] {
			t.Errorf("profile %d = %dpx/%dpx stroke, want %dpx/%dpx",
				i, prof.Size, prof.Stroke, wantSizes[i], wantStrokes[i])
		}
		wantOffset := 0.0
		if prof.Stroke%2 == 1 {
			wantOffset = 0.5
		}
		if prof.snapOffset() != wantOffset {
			t.Errorf("%dpx snap offset = %.1f, want %.1f", prof.Size, prof.snapOffset(), wantOffset)
		}
		if 96%prof.FocusCrop != 0 {
			t.Errorf("%dpx focus crop %d does not divide 96", prof.Size, prof.FocusCrop)
		}
	}
}

func TestEveryCoordinateLandsOnThePixelGrid(t *testing.T) {
	for _, prof := range opticalProfiles {
		offset := prof.snapOffset()
		for _, def := range iconSet {
			for _, shape := range def.Build(prof) {
				for _, path := range shape.paths {
					for _, cmd := range transformPath(path, prof.scale(), offset) {
						for _, pt := range cmd.p {
							assertGridValue(t, def.Name, prof.Size, pt.X, offset)
							assertGridValue(t, def.Name, prof.Size, pt.Y, offset)
						}
					}
				}
			}
		}
	}
}

func assertGridValue(t *testing.T, name string, size int, value, offset float64) {
	t.Helper()
	if math.Abs(value-(math.Round(value-offset)+offset)) > 1e-9 {
		t.Fatalf("%s at %dpx has off-grid coordinate %.4f (offset %.1f)", name, size, value, offset)
	}
}

func TestSmallIconsAreSimplifiedAndLargeIconsHaveAccents(t *testing.T) {
	small := profileFor(16)
	full := profileFor(48)
	grew := 0
	for _, def := range iconSet {
		smallShapes := def.Build(small)
		fullShapes := def.Build(full)
		if len(fullShapes) < len(smallShapes) {
			t.Errorf("%s: 48px has %d shapes, 16px has %d", def.Name, len(fullShapes), len(smallShapes))
		}
		if len(fullShapes) > len(smallShapes) {
			grew++
		}
		if !hasAccent(fullShapes) {
			t.Errorf("%s: 48px profile has no filled accent detail", def.Name)
		}
		for _, shape := range smallShapes {
			if shape.fill && shape.color == palette.Soft {
				t.Errorf("%s: soft large-only fill leaked into 16px profile", def.Name)
			}
		}
	}
	if grew < len(iconSet)-1 {
		t.Errorf("only %d icons add detail between 16px and 48px", grew)
	}
}

func hasAccent(shapes []iconShape) bool {
	for _, shape := range shapes {
		if shape.fill && shape.color == palette.Accent {
			return true
		}
	}
	return false
}

func TestFocusCropsContainInk(t *testing.T) {
	for _, prof := range opticalProfiles {
		for _, def := range iconSet {
			img := renderIcon(def, prof)
			crop := focusCrop(prof.Size, def.Focus, prof.FocusCrop)
			if crop.Empty() || !crop.In(img.Bounds()) {
				t.Fatalf("%s at %dpx has invalid focus crop %v", def.Name, prof.Size, crop)
			}
			if alphaPixels(img, crop) == 0 {
				t.Errorf("%s at %dpx has an empty focus crop %v", def.Name, prof.Size, crop)
			}
		}
	}
}

func alphaPixels(img *image.RGBA, rect image.Rectangle) int {
	count := 0
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			if img.Pix[img.PixOffset(x, y)+3] > 0 {
				count++
			}
		}
	}
	return count
}

func TestRenderOutputs(t *testing.T) {
	dir := t.TempDir()
	if err := renderOutputs(dir); err != nil {
		t.Fatalf("render outputs: %v", err)
	}
	for _, name := range []string{"optical-icons.png", "optical-zooms.png"} {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("open %s: %v", name, err)
		}
		cfg, err := png.DecodeConfig(f)
		f.Close()
		if err != nil {
			t.Fatalf("decode %s: %v", name, err)
		}
		if cfg.Width < 1200 || cfg.Height < 900 {
			t.Errorf("%s is %dx%d, expected a full contact sheet", name, cfg.Width, cfg.Height)
		}
	}
	files, err := filepath.Glob(filepath.Join(dir, "native-*", "*.png"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != len(iconSet)*len(opticalProfiles) {
		t.Errorf("got %d native PNGs, want %d", len(files), len(iconSet)*len(opticalProfiles))
	}
}
