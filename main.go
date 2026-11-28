package main

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// GlobalExposure derives one exposure value from the whole panorama.
// It is computed exactly once and shared by every view, so rotating
// the camera can never change the brightness of the output.
func GlobalExposure(pano *HDRImage) float64 {
	var sum float64
	n := float64(pano.W * pano.H)
	for i := 0; i < len(pano.Pix); i += 3 {
		lum := 0.2126*pano.Pix[i] + 0.7152*pano.Pix[i+1] + 0.0722*pano.Pix[i+2]
		sum += math.Log(lum + 1e-4)
	}
	avgLog := sum / n
	return 0.18 / math.Exp(avgLog)
}

// ToneMap converts HDR to 8-bit sRGB using the fixed exposure:
// filmic-ish curve c' = 1 - exp(-c*exposure), then gamma 1/2.2.
func ToneMap(img *HDRImage, exposure float64) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, img.W, img.H))
	for i := 0; i < len(img.Pix); i += 3 {
		p := i / 3 * 4
		for c := 0; c < 3; c++ {
			v := 1 - math.Exp(-img.Pix[i+c]*exposure)
			v = math.Pow(clamp(v, 0, 1), 1/2.2)
			out.Pix[p+c] = uint8(v*255 + 0.5)
		}
		out.Pix[p+3] = 255
	}
	return out
}

func savePNG(path string, img *image.RGBA) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func main() {
	outDir := "out"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	pano := SynthPanorama(2048, 1024)
	exposure := GlobalExposure(pano)
	fmt.Printf("global exposure: %.4f\n", exposure)

	if err := savePNG(filepath.Join(outDir, "panorama.png"), ToneMap(pano, exposure)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	const deg = math.Pi / 180
	views := []struct {
		name  string
		pitch float64
	}{
		{"front", 0},
		{"up", 40 * deg},
		{"down", -40 * deg},
	}
	for _, vw := range views {
		cam := Camera{Yaw: 0, Pitch: vw.pitch, FovX: 90 * deg}
		view := cam.Render(pano, 1280, 960)
		path := filepath.Join(outDir, vw.name+".png")
		if err := savePNG(path, ToneMap(view, exposure)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", path)
	}
}
