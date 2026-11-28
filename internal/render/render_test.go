package render

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"occlusionaudit/internal/occlusion"
)

func TestWriteArtifacts(t *testing.T) {
	run := occlusion.Simulate(occlusion.DefaultConfig())
	dir := t.TempDir()
	if err := WriteArtifacts(dir, run); err != nil {
		t.Fatalf("WriteArtifacts: %v", err)
	}

	want := map[string][2]int{
		"candidates.png":          {1200, 720},
		"passed.png":              {1200, 720},
		"naive_empty_box.png":     {1200, 720},
		"false_culled.png":        {1200, 720},
		"new_object_frame.png":    {1200, 720},
		"final.png":               {1200, 720},
		"occlusion_dashboard.png": {1680, 1080},
	}
	for name, size := range want {
		file, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("open %s: %v", name, err)
		}
		img, err := png.Decode(file)
		file.Close()
		if err != nil {
			t.Fatalf("decode %s: %v", name, err)
		}
		if img.Bounds().Dx() != size[0] || img.Bounds().Dy() != size[1] {
			t.Fatalf("%s size = %v, want %v", name, img.Bounds().Size(), size)
		}
	}
}
