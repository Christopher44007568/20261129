package main

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
)

func main() {
	outDir := filepath.Join("artifacts")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}

	source := buildEnvironment(512, 256)
	chain := buildMipChain(source, 10, 512)

	must(writePNG(filepath.Join(outDir, "environment.png"), imageToRGBA(source, source.W, source.H, 0.82)))
	must(writePNG(filepath.Join(outDir, "mip_chain.png"), renderMipSheet(chain)))

	mirror := renderSphere(chain, SphereStyle{
		Size:               800,
		Roughness:          0.0,
		F0:                 V3(0.94, 0.96, 0.99),
		Exposure:           1.02,
		BackgroundExposure: 0.22,
		Vignette:           0.62,
	})
	annotateSphere(mirror, "SPECULAR SPHERE / ROUGHNESS 0.000",
		"REFERENCE MIP 0 / SHARP DIRECTIONAL PEAK", color.RGBA{R: 88, G: 210, B: 245, A: 255})
	must(writePNG(filepath.Join(outDir, "specular_sphere.png"), mirror))

	rough := renderSphere(chain, SphereStyle{
		Size:               800,
		Roughness:          0.38,
		F0:                 V3(0.91, 0.54, 0.29),
		Exposure:           1.05,
		BackgroundExposure: 0.20,
		Vignette:           0.66,
	})
	annotateSphere(rough, "ROUGH METAL / ROUGHNESS 0.380",
		"COPPER F0 / GGX PREFILTERED ENVIRONMENT IBL", color.RGBA{R: 255, G: 155, B: 72, A: 255})
	must(writePNG(filepath.Join(outDir, "rough_metal.png"), rough))

	errorMip := chain.Levels[2]
	errData := computeQuadratureError(source, errorMip.Image, errorMip.Level, errorMip.Roughness, errorMip.Alpha)
	must(writePNG(filepath.Join(outDir, "error_map.png"), renderErrorMap(errData)))

	validation := buildValidation(chain, errData)
	must(writeValidationJSON(filepath.Join(outDir, "validation.json"), validation))
	must(writeValidationText(filepath.Join(outDir, "validation.txt"), validation))

	fmt.Printf("source size: %dx%d, %.3f average luminance\n", source.W, source.H, chain.SourceLm)
	for _, m := range chain.Levels {
		fmt.Printf("mip %d: %dx%d r=%.3f alpha=%.5f avg=%.6f peak/mean=%.2f energy_err=%.3g gain=%.4f\n",
			m.Level, m.W, m.H, m.Roughness, m.Alpha, m.MeanLum, m.PeakLum/m.MeanLum, m.EnergyErr, m.EnergyGain)
	}
	fmt.Printf("reference relative L2: %.6f, mean rel: %.4f%%, max rel: %.4f%%\n",
		errData.RelativeL2, 100*errData.MeanRelative, 100*errData.MaxRelative)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
