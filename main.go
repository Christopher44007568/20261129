package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

const (
	imgW = 400
	imgH = 300
)

func main() {
	outDir := "artifacts"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatal(err)
	}

	scene := BuildDemo()
	batcher := BatchAll(scene)

	ref := RenderPerObject(scene, imgW, imgH)
	batched := RenderBatched(batcher, imgW, imgH)

	if err := writePNG(filepath.Join(outDir, "per_object.png"), ref.Image()); err != nil {
		fatal(err)
	}
	if err := writePNG(filepath.Join(outDir, "batched.png"), batched.Image()); err != nil {
		fatal(err)
	}

	diffImg, mismatches := DiffImage(ref, batched)
	if err := writePNG(filepath.Join(outDir, "diff.png"), diffImg); err != nil {
		fatal(err)
	}

	fmt.Printf("objects=%d materialBatches=%d diffPixels=%d equal=%v\n",
		len(scene.Objects()), batcher.BatchCount(), mismatches, Equal(ref, batched))

	if err := runMigration(scene, outDir); err != nil {
		fatal(err)
	}

	failed := runStressChecks()
	fmt.Printf("randomized scenes checked: failed=%d\n", failed)
	if failed > 0 {
		os.Exit(1)
	}
}

// runMigration edits one instance's material in place, migrates only that
// instance between buckets, and re-renders both paths to prove equivalence.
func runMigration(scene *Scene, outDir string) error {
	target := scene.Find(3) // near opaque blue rectangle in the demo
	before := target.Material
	batcher := BatchAll(scene)

	oldBucket := append([]uint64(nil), batcher.IDsFor(before)...)
	batcher.SetMaterial(target, matGlassA)

	ref := RenderPerObject(scene, imgW, imgH)
	batched := RenderBatched(batcher, imgW, imgH)
	diffImg, mismatches := DiffImage(ref, batched)

	if err := writePNG(filepath.Join(outDir, "migrated_per_object.png"), ref.Image()); err != nil {
		return err
	}
	if err := writePNG(filepath.Join(outDir, "migrated_batched.png"), batched.Image()); err != nil {
		return err
	}
	if err := writePNG(filepath.Join(outDir, "migrated_diff.png"), diffImg); err != nil {
		return err
	}

	// The migrated instance keeps its stable ID and leaves the old bucket.
	if got := batcher.IDsFor(before); containsID(got, target.ID) {
		return fmt.Errorf("object %d still present in old bucket", target.ID)
	}
	if !containsID(batcher.IDsFor(matGlassA), target.ID) {
		return fmt.Errorf("object %d missing from new bucket", target.ID)
	}
	fmt.Printf("migration id=%d oldBucketBefore=%v diffPixels=%d equal=%v\n",
		target.ID, oldBucket, mismatches, Equal(ref, batched))
	return nil
}

func containsID(ids []uint64, id uint64) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
