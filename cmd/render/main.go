package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

const (
	glyphScale = 5
	lineGap    = 8
)

type reportEntry struct {
	Scenario           string  `json:"scenario"`
	TextColor          string  `json:"textColor"`
	Threshold          float64 `json:"threshold"`
	PlateAlpha         float64 `json:"plateAlpha"`
	PlateCoverage      float64 `json:"plateCoverage"`
	PlateRect          [4]int  `json:"plateRect"`
	FillWorstContrast  float64 `json:"fillWorstContrast"`
	FillMedianContrast float64 `json:"fillMedianContrast"`
	EdgeWorstContrast  float64 `json:"edgeWorstContrast"`
	EdgeMedianContrast float64 `json:"edgeMedianContrast"`
	RawWorstContrast   float64 `json:"rawWorstContrast"`
	RawMedianContrast  float64 `json:"rawMedianContrast"`
	FillPass           bool    `json:"fillPass"`
	EdgePass           bool    `json:"edgePass"`
	TextPixels         int     `json:"textPixels"`
	EdgePixels         int     `json:"edgePixels"`
}

func main() {
	outDir := "artifacts"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatal(err)
	}

	background := GenerateBackground()
	if err := writePNG(filepath.Join(outDir, "background.png"), background); err != nil {
		fatal(err)
	}

	scenarios := []Scenario{
		{
			Name:      "white-text",
			TextColor: colorInkWhite,
			Lines:     []string{"WHITE TEXT", "STAYS CRISP", "SCENE 01"},
			Origin:    image.Pt(68, 68),
		},
		{
			Name:      "black-text",
			TextColor: colorInkBlack,
			Lines:     []string{"BLACK TEXT", "STAYS CRISP", "SCENE 02"},
			Origin:    image.Pt(428, 248),
		},
		{
			Name:      "color-text",
			TextColor: colorInkYellow,
			Lines:     []string{"COLOR TEXT", "ADAPTIVE INK", "SCENE 03"},
			Origin:    image.Pt(98, 308),
		},
	}

	report := make([]reportEntry, 0, len(scenarios))
	for _, sc := range scenarios {
		result := RenderScenario(background, sc, glyphScale, lineGap)
		path := filepath.Join(outDir, sc.Name+".png")
		if err := writePNG(path, result.Image); err != nil {
			fatal(err)
		}
		entry := reportEntry{
			Scenario:           sc.Name,
			TextColor:          hexColor(sc.TextColor),
			Threshold:          ContrastThreshold,
			PlateAlpha:         round2(result.PlateAlpha),
			PlateCoverage:      round4(result.PlateCoverage),
			PlateRect:          [4]int{result.PlateRect.Min.X, result.PlateRect.Min.Y, result.PlateRect.Max.X, result.PlateRect.Max.Y},
			FillWorstContrast:  round2(worstContrast(result.FillRatios)),
			FillMedianContrast: round2(medianContrast(result.FillRatios)),
			EdgeWorstContrast:  round2(worstContrast(result.EdgeRatios)),
			EdgeMedianContrast: round2(medianContrast(result.EdgeRatios)),
			RawWorstContrast:   round2(worstContrast(result.RawRatios)),
			RawMedianContrast:  round2(medianContrast(result.RawRatios)),
			FillPass:           worstContrast(result.FillRatios) >= ContrastThreshold,
			EdgePass:           worstContrast(result.EdgeRatios) >= ContrastThreshold,
			TextPixels:         result.TextPixels,
			EdgePixels:         result.EdgePixels,
		}
		report = append(report, entry)
		fmt.Printf("%s: plateAlpha=%.2f fillWorst=%.2f edgeWorst=%.2f fillPass=%v edgePass=%v\n",
			sc.Name, entry.PlateAlpha, entry.FillWorstContrast, entry.EdgeWorstContrast, entry.FillPass, entry.EdgePass)
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "contrast-report.json"), data, 0o644); err != nil {
		fatal(err)
	}
}

func writePNG(path string, img *image.RGBA) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func hexColor(c rgb) string {
	return fmt.Sprintf("#%02X%02X%02X", c.r, c.g, c.b)
}

func round2(v float64) float64 { return float64(int(v*100+0.5)) / 100 }
func round4(v float64) float64 { return float64(int(v*1e4+0.5)) / 1e4 }

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "render:", err)
	os.Exit(1)
}
