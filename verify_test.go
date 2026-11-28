package main

import (
	"image"
	"math/rand"
	"testing"
)

// TestGeometricInvariants renders every scene and asserts the two hard
// requirements: no effect paints background pixels, and an overhanging
// vertical face keeps a moss-free open center.
func TestGeometricInvariants(t *testing.T) {
	for _, build := range []func() *Scene{dryCornerScene, wetBaseScene, roofScene} {
		sc := build()
		s := NewSurface(sc.W, sc.H)
		for _, f := range sc.Faces {
			s.Add(f)
		}
		nz := newValueNoise(sc.Seed)
		wet := make([]float64, sc.W*sc.H)
		for y := 0; y < sc.H; y++ {
			for x := 0; x < sc.W; x++ {
				if s.FaceAt(x, y) > 0 {
					wet[s.idx(x, y)] = sc.Wet(s, x, y, nz)
				}
			}
		}

		// Background must remain exactly the sky color: every overlay
		// clips to a face id.
		img := image.NewRGBA(image.Rect(0, 0, sc.W, sc.H))
		paintSky(img, sc)
		paintConcrete(img, s, nz, sc)
		paintAggregates(img, s, rand.New(rand.NewSource(sc.Seed+1)), sc)
		applyWetness(img, s, wet, sc)
		paintCracks(img, s, nz, rand.New(rand.NewSource(sc.Seed+2)), wet, sc)
		paintMoss(img, s, nz, wet, sc)
		paintRain(img, s, rand.New(rand.NewSource(sc.Seed+3)), wet, sc)
		paintPuddles(img, s, nz, wet, sc)

		for y := 0; y < sc.H; y++ {
			for x := 0; x < sc.W; x++ {
				if s.FaceAt(x, y) != 0 {
					continue
				}
				got := getRGB(img, x, y)
				tt := float64(y) / float64(sc.H-1)
				want := rgb{
					r: lerp(sc.SkyTop[0], sc.SkyBottom[0], tt),
					g: lerp(sc.SkyTop[1], sc.SkyBottom[1], tt),
					b: lerp(sc.SkyTop[2], sc.SkyBottom[2], tt),
				}
				if colorDist(got, want) > 0.012 {
					t.Fatalf("%s: background pixel (%d,%d) painted %v want %v",
						sc.Name, x, y, got, want)
				}
			}
		}

		// Hanging face centers must never show green moss.
		for y := 0; y < sc.H; y++ {
			for x := 0; x < sc.W; x++ {
				i := s.idx(x, y)
				fid := s.face[i]
				if fid == 0 {
					continue
				}
				face := s.faces[fid]
				if !face.Hanging || s.edge[i] <= 24 {
					continue
				}
				c := getRGB(img, x, y)
				if c.g > c.r*1.12 && c.g > c.b*1.15 {
					t.Fatalf("%s: moss in hanging face center at (%d,%d) = %v",
						sc.Name, x, y, c)
				}
			}
		}
	}
}

func colorDist(a, b rgb) float64 {
	dr, dg, db := a.r-b.r, a.g-b.g, a.b-b.b
	return dr*dr + dg*dg + db*db
}
