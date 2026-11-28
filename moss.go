package main

import "image"

// paintMoss decides growth from physical plausibility rather than a flat
// green overlay. Steep faces shed water and need higher humidity; flat
// water-collecting faces colonize more easily. An overhanging vertical
// face supports moss only in a narrow edge band and never in its open
// center, where moisture cannot linger.
func paintMoss(img *image.RGBA, s *Surface, nz *valueNoise, wet []float64, sc *Scene) {
	for y := 0; y < sc.H; y++ {
		for x := 0; x < sc.W; x++ {
			i := s.idx(x, y)
			fid := s.face[i]
			if fid == 0 {
				continue
			}
			face := s.faces[fid]
			w := wet[i]

			slope := s.slope[i]
			humidityGate := 0.42 + (slope/90.0)*0.28
			flatFactor := 1 - slope/120.0

			fx, fy := float64(x), float64(y)
			colony := nz.fbm(fx*0.045, fy*0.045, 4)
			patch := nz.fbm(fx*0.16+90, fy*0.16-30, 2)
			density := (colony-0.5)*1.35 + (patch-0.5)*0.55 +
				(w-humidityGate)*2.1 + flatFactor*0.22
			density = clamp01(density * 1.45)

			if face.Hanging {
				edge := s.edge[i]
				band := clamp01(1 - edge/24)
				density *= band
				if edge > 24 {
					density = 0
				}
				if w < 0.15 {
					density = 0
				}
			}
			if density <= 0.02 {
				continue
			}

			dryMoss := rgb{0.34 + (patch-0.5)*0.12, 0.39, 0.16}
			wetMoss := rgb{0.07, 0.2, 0.08}
			moss := blend(dryMoss, wetMoss, w)
			moss = moss.scaled(1 - w*0.15)

			cur := getRGB(img, x, y)
			setRGB(img, x, y, blend(cur, moss, density*0.92))
		}
	}
}
