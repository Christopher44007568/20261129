package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"time"
)

type renderJob struct {
	name    string
	yaw     float64
	backlit bool
}

func main() {
	outDir := flag.String("out", "artifacts", "directory for rendered PNG files")
	width := flag.Int("width", 840, "output width in pixels")
	height := flag.Int("height", 1024, "output height in pixels")
	samples := flag.Int("samples", 2, "supersampling factor per axis")
	noRim := flag.Bool("no-rim", false, "disable rim lighting for comparison")
	flag.Parse()

	jobs := []renderJob{
		{name: "still", yaw: 0, backlit: false},
		{name: "slow_turn", yaw: 28 * math.Pi / 180, backlit: false},
		{name: "backlit", yaw: -12 * math.Pi / 180, backlit: true},
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "create output directory:", err)
		os.Exit(1)
	}

	for _, job := range jobs {
		started := time.Now()
		opts := defaultRenderOptions()
		opts.Width = *width
		opts.Height = *height
		opts.Samples = *samples
		opts.CameraYaw = job.yaw
		opts.Rim = !*noRim

		scene := buildCharacterScene(job.backlit)
		img := renderScene(scene, opts)
		name := job.name
		if *noRim {
			name += "_no_rim"
		}
		path := filepath.Join(*outDir, name+".png")
		if err := writePNG(path, img); err != nil {
			fmt.Fprintln(os.Stderr, "write", path, ":", err)
			os.Exit(1)
		}
		fmt.Printf("%s  %dx%d  %.2fs\n", path, *width, *height, time.Since(started).Seconds())
	}
}

func writePNG(path string, img image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		return err
	}
	return file.Sync()
}
