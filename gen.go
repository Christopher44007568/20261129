package main

import "math"

// genPanorama builds a procedural equirectangular panorama designed to
// expose seam and pole artifacts: strong gradients, a lat/lon grid,
// colored axis markers, and a bright sun spot.
func genPanorama(w, h int) *FImage {
	im := NewFImage(w, h)
	sunDir := Vec3{0.55, 0.45, -0.6}.Norm()
	axes := [numFaces]Vec3{
		{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1},
	}
	axisCol := [numFaces][3]float64{
		{1, 0.15, 0.15}, {0.1, 0.9, 0.9}, {1, 1, 1},
		{0.05, 0.05, 0.05}, {0.2, 0.9, 0.2}, {0.9, 0.2, 0.9},
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			u := (float64(x) + 0.5) / float64(w)
			v := (float64(y) + 0.5) / float64(h)
			d := equirectToDir(u, v)
			lat := math.Asin(clamp(d.Y, -1, 1))
			lon := math.Atan2(d.Z, d.X)

			// Sky / ground gradient.
			var r, g, b float64
			if d.Y >= 0 {
				t := d.Y
				r = 0.85 - 0.55*t
				g = 0.9 - 0.45*t
				b = 1.0 - 0.15*t
			} else {
				t := -d.Y
				r = 0.45 - 0.25*t
				g = 0.35 - 0.18*t
				b = 0.22 - 0.1*t
			}

			// Lat/lon grid every 15 degrees. Lines fade near the poles,
			// as well-authored panoramas do, so clamped pole sampling
			// stays clean instead of smearing converging lines.
			poleFade := clamp((85-math.Abs(lat*180/math.Pi))/5, 0, 1)
			if poleFade > 0 {
				grid := gridLine(lon, 15) * 0.6
				if lat < 88*math.Pi/180 && lat > -88*math.Pi/180 {
					grid = math.Max(grid, gridLine(lat, 15)*0.6)
				}
				grid *= poleFade
				r = r*(1-grid) + 0.95*grid
				g = g*(1-grid) + 0.95*grid
				b = b*(1-grid) + 0.95*grid
				// Highlight equator (red) and prime meridian (green).
				if math.Abs(lat) < 0.4*math.Pi/180 {
					r, g, b = 0.95, 0.1, 0.1
				}
				if math.Abs(lon) < 0.4*math.Pi/180 {
					r, g, b = 0.1, 0.85, 0.2
				}
			}

			// Colored markers on the six axis directions.
			for f := 0; f < numFaces; f++ {
				ang := math.Acos(clamp(d.Dot(axes[f]), -1, 1))
				if ang < 3.5*math.Pi/180 {
					c := axisCol[f]
					r, g, b = c[0], c[1], c[2]
				}
			}

			// Bright sun with soft halo (HDR-ish, values > 1).
			sunAng := math.Acos(clamp(d.Dot(sunDir), -1, 1))
			sun := math.Exp(-sunAng * sunAng / 0.002)
			halo := 0.25 * math.Exp(-sunAng*sunAng/0.05)
			r += 1.6*sun + halo
			g += 1.4*sun + halo*0.9
			b += 1.0*sun + halo*0.6

			im.Set(x, y, r, g, b)
		}
	}
	return im
}

// gridLine returns 1 near multiples of stepDeg, 0 elsewhere.
func gridLine(angleRad, stepDeg float64) float64 {
	step := stepDeg * math.Pi / 180
	width := 0.35 * math.Pi / 180
	m := math.Mod(angleRad+step/2, step) - step/2
	if math.Abs(m) < width {
		return 1
	}
	return 0
}
