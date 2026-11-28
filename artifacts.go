package impostor

import (
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"os"
	"path/filepath"
)

type Manifest struct {
	Width          int       `json:"width"`
	Height         int       `json:"height"`
	YawSamples     int       `json:"yawSamples"`
	PitchSamples   int       `json:"pitchSamples"`
	AtlasFrames    int       `json:"atlasFrames"`
	NormalBytes    int       `json:"normalBytesPerPixel"`
	TargetYaw      float64   `json:"targetYaw"`
	TargetPitch    float64   `json:"targetPitch"`
	Stats          DiffStats `json:"stats"`
	GeneratedFiles []string  `json:"generatedFiles"`
}

func GenerateArtifacts(d *Demo, outDir string) (Manifest, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return Manifest{}, err
	}
	const targetYaw, targetPitch = 34.0, 6.0
	result := d.Result(targetYaw, targetPitch)
	diffPanel := &ShadedImage{
		Width:    result.Diff.Bounds().Dx(),
		Height:   result.Diff.Bounds().Dy(),
		Pix:      result.Diff.Pix,
		Coverage: make([]float32, result.Diff.Bounds().Dx()*result.Diff.Bounds().Dy()),
	}
	comparison := ComposeHorizontal([]*ShadedImage{result.Near, result.Far, diffPanel}, 8)
	atlasSheet := BuildAngleSheet(d.Atlas, len(d.Atlas.Pitches)/2, 6, 240, 180, false)
	normalSheet := BuildAngleSheet(d.Atlas, len(d.Atlas.Pitches)/2, 6, 240, 180, true)

	files := []struct {
		name string
		save func(string) error
	}{
		{"near.png", func(p string) error { return SaveShadedPNG(p, result.Near) }},
		{"far.png", func(p string) error { return SaveShadedPNG(p, result.Far) }},
		{"diff.png", func(p string) error { return SavePNG(p, result.Diff) }},
		{"comparison.png", func(p string) error { return SavePNG(p, comparison) }},
		{"atlas.png", func(p string) error { return SavePNG(p, atlasSheet) }},
		{"normals.png", func(p string) error { return SavePNG(p, normalSheet) }},
	}
	manifest := Manifest{
		Width:        d.Width,
		Height:       d.Height,
		YawSamples:   len(d.Atlas.Yaws),
		PitchSamples: len(d.Atlas.Pitches),
		AtlasFrames:  len(d.Atlas.Frames),
		NormalBytes:  2,
		TargetYaw:    targetYaw,
		TargetPitch:  targetPitch,
		Stats:        result.Stats,
	}
	for _, f := range files {
		path := filepath.Join(outDir, f.name)
		if err := f.save(path); err != nil {
			return Manifest{}, err
		}
		manifest.GeneratedFiles = append(manifest.GeneratedFiles, f.name)
	}
	if err := buildTransitionGIF(d, filepath.Join(outDir, "view-switch.gif"), 34.0, 6.0); err != nil {
		return Manifest{}, err
	}
	manifest.GeneratedFiles = append(manifest.GeneratedFiles, "view-switch.gif")
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return Manifest{}, err
	}
	if err := os.WriteFile(filepath.Join(outDir, "manifest.json"), append(data, '\n'), 0o644); err != nil {
		return Manifest{}, err
	}
	return manifest, nil
}

func buildTransitionGIF(d *Demo, path string, targetYaw, pitch float64) error {
	const width, height, frames = 360, 270, 24
	bg := color.NRGBA{R: 8, G: 13, B: 18, A: 255}
	g := &gif.GIF{LoopCount: 0}
	yaw0 := targetYaw - 11.25
	yaw1 := targetYaw + 11.25
	for i := 0; i < frames; i++ {
		t := float64(i) / float64(frames-1)
		smoothT := t * t * (3 - 2*t)
		yaw := yaw0 + (yaw1-yaw0)*smoothT
		proxy := d.RenderAt(width, height, yaw, pitch)
		composite := CompositeOver(proxy, bg)
		paletted := image.NewPaletted(image.Rect(0, 0, width, height), gifPalette())
		draw.Draw(paletted, paletted.Bounds(), composite, image.Point{}, draw.Src)
		g.Image = append(g.Image, paletted)
		g.Delay = append(g.Delay, 7)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return gif.EncodeAll(f, g)
}

func gifPalette() color.Palette {
	p := color.Palette{
		color.RGBA{8, 13, 18, 255},
		color.RGBA{18, 27, 34, 255},
		color.RGBA{31, 45, 55, 255},
		color.RGBA{48, 66, 78, 255},
		color.RGBA{74, 95, 108, 255},
	}
	levels := []uint8{0, 51, 102, 153, 204, 255}
	for _, r := range levels {
		for _, g := range levels {
			for _, b := range levels {
				p = append(p, color.RGBA{r, g, b, 255})
			}
		}
	}
	for i := 0; i < 35; i++ {
		v := uint8(i * 255 / 34)
		p = append(p, color.RGBA{v, v, v, 255})
	}
	return p
}
