package main

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func rgbaToRGB(c color.RGBA) RGB {
	return RGB{float64(c.R) / 255, float64(c.G) / 255, float64(c.B) / 255}
}

func renderSealedPair(az float64) (*image.RGBA, *image.RGBA) {
	terrain := NewTerrain()
	center := Vec3{X: 24, Z: -18}
	cam := Camera{
		Eye:    Vec3{center.X + 95*math.Cos(az), 60, center.Z + 95*math.Sin(az)},
		Target: Vec3{center.X, 4, center.Z},
		Up:     Vec3{0, 1, 0},
		Width:  500,
		Height: 500,
		FOVY:   1.0,
		Near:   1,
		Far:    400,
	}
	bare := BuildClipmap(terrain, center.X, center.Z, levelCount, baseSpacing, false)
	bare.ComputeNormals()
	sealed := BuildClipmap(terrain, center.X, center.Z, levelCount, baseSpacing, true)
	sealed.ComputeNormals()

	bg := RGB{0.3, 0.4, 0.6}
	fbB := NewFramebuffer(cam)
	fbB.SkyFill(bg, bg)
	fbB.DrawClipmap(bare)
	fbS := NewFramebuffer(cam)
	fbS.SkyFill(bg, bg)
	fbS.DrawClipmap(sealed)
	return fbB.Present(), fbS.Present()
}

func TestSealCoverage(t *testing.T) {
	for _, az := range []float64{0.3, 1.1, 2.0, 2.9} {
		bare, sealed := renderSealedPair(az)
		bg := RGB{0.3, 0.4, 0.6}
		sealedPixels := 0
		rect := bare.Bounds()
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				bgBare := nearColor(rgbaToRGB(bare.RGBAAt(x, y)), bg)
				bgSealed := nearColor(rgbaToRGB(sealed.RGBAAt(x, y)), bg)
				if bgBare && !bgSealed {
					sealedPixels++
				}
			}
		}
		t.Logf("az=%.1f T-crack background pixels sealed=%d", az, sealedPixels)
	}
}
