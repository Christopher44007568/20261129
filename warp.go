package main

import (
	"image"
	"image/color"
	"math"
)

// Camera describes a small viewpoint change relative to the source panorama.
// Yaw is positive to the right; Position is in metres.
type Camera struct {
	Yaw      float64
	Position Vec3
}

type WarpResult struct {
	W, H     int
	HFOV     float64
	HorizonY float64
	Pixels   []RGB
	Depth    []float64
	Valid    []bool
}

func WarpPanorama(src *RGBD, cam Camera) *WarpResult {
	wr := &WarpResult{
		W:        src.W,
		H:        src.H,
		HFOV:     src.HFOV,
		HorizonY: src.HorizonY,
		Pixels:   make([]RGB, src.W*src.H),
		Depth:    make([]float64, src.W*src.H),
		Valid:    make([]bool, src.W*src.H),
	}

	for y := 0; y < src.H; y++ {
		for x := 0; x < src.W; x++ {
			lon, lat := src.LonLatAt(x, y)
			depth := src.DepthAt(x, y)
			if depth <= 0 {
				depth = skyDepth
			}
			point := direction(lon, lat)
			point = Vec3{
				X: point.X * depth,
				Y: point.Y * depth,
				Z: point.Z * depth,
			}
			relative := point.Sub(cam.Position)
			radial := relative.Length()
			if radial < 1e-9 || relative.Z <= 0 {
				continue
			}
			targetLon := math.Atan2(relative.X, relative.Z) - cam.Yaw
			targetLat := math.Asin(clamp(relative.Y/radial, -1, 1))
			u, v := targetPixel(src, targetLon, targetLat)

			// A 2x2 footprint only seals sub-pixel cracks. It is deliberately
			// too small to bridge real disocclusions or the new right margin.
			x0, y0 := int(math.Floor(u)), int(math.Floor(v))
			for oy := 0; oy <= 1; oy++ {
				for ox := 0; ox <= 1; ox++ {
					tx, ty := x0+ox, y0+oy
					if tx < 0 || tx >= wr.W || ty < 0 || ty >= wr.H {
						continue
					}
					i := ty*wr.W + tx
					if !wr.Valid[i] || radial < wr.Depth[i] {
						wr.Valid[i] = true
						wr.Depth[i] = radial
						wr.Pixels[i] = src.Pixels[src.index(x, y)]
					}
				}
			}
		}
	}
	return wr
}

func targetPixel(src *RGBD, lon, lat float64) (u, v float64) {
	ppr := float64(src.W) / src.HFOV
	u = (lon/src.HFOV+0.5)*float64(src.W) - 0.5
	v = src.HorizonY - lat*ppr - 0.5
	return u, v
}

func projectPoint(point Vec3, cam Camera, w int, hfov, horizonY float64) (u, v, radial float64, ok bool) {
	relative := point.Sub(cam.Position)
	radial = relative.Length()
	if radial < 1e-9 || relative.Z <= 0 {
		return 0, 0, 0, false
	}
	lon := math.Atan2(relative.X, relative.Z) - cam.Yaw
	lat := math.Asin(clamp(relative.Y/radial, -1, 1))
	ppr := float64(w) / hfov
	u = (lon/hfov+0.5)*float64(w) - 0.5
	v = horizonY - lat*ppr - 0.5
	return u, v, radial, true
}

func (wr *WarpResult) Image() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, wr.W, wr.H))
	for y := 0; y < wr.H; y++ {
		for x := 0; x < wr.W; x++ {
			i := y*wr.W + x
			if !wr.Valid[i] {
				img.SetRGBA(x, y, color.RGBA{A: 0xff})
				continue
			}
			c := wr.Pixels[i]
			img.SetRGBA(x, y, color.RGBA{R: c.R, G: c.G, B: c.B, A: 0xff})
		}
	}
	return img
}

func (wr *WarpResult) HoleMaskImage() *image.Gray {
	img := image.NewGray(image.Rect(0, 0, wr.W, wr.H))
	for i, valid := range wr.Valid {
		x, y := i%wr.W, i/wr.W
		if valid {
			img.SetGray(x, y, color.Gray{Y: 0})
		} else {
			img.SetGray(x, y, color.Gray{Y: 255})
		}
	}
	return img
}

type HoleStats struct {
	TotalPixels int     `json:"total_pixels"`
	Fraction    float64 `json:"fraction"`
	Components  int     `json:"components"`
	Largest     int     `json:"largest_component_pixels"`
	MaxRowRun   int     `json:"max_horizontal_run"`
}

func AnalyzeHoles(valid []bool, w, h int) HoleStats {
	stats := HoleStats{}
	seen := make([]bool, len(valid))
	queue := make([]int, 0, len(valid))
	for start, ok := range valid {
		if ok || seen[start] {
			continue
		}
		stats.Components++
		seen[start] = true
		queue = queue[:0]
		queue = append(queue, start)
		area := 0
		for len(queue) > 0 {
			i := queue[len(queue)-1]
			queue = queue[:len(queue)-1]
			area++
			x, y := i%w, i/w
			if x > 0 {
				n := i - 1
				if !valid[n] && !seen[n] {
					seen[n] = true
					queue = append(queue, n)
				}
			}
			if x+1 < w {
				n := i + 1
				if !valid[n] && !seen[n] {
					seen[n] = true
					queue = append(queue, n)
				}
			}
			if y > 0 {
				n := i - w
				if !valid[n] && !seen[n] {
					seen[n] = true
					queue = append(queue, n)
				}
			}
			if y+1 < h {
				n := i + w
				if !valid[n] && !seen[n] {
					seen[n] = true
					queue = append(queue, n)
				}
			}
		}
		stats.TotalPixels += area
		if area > stats.Largest {
			stats.Largest = area
		}
	}
	stats.Fraction = float64(stats.TotalPixels) / float64(w*h)
	for y := 0; y < h; y++ {
		run := 0
		for x := 0; x < w; x++ {
			if valid[y*w+x] {
				run = 0
			} else {
				run++
				if run > stats.MaxRowRun {
					stats.MaxRowRun = run
				}
			}
		}
	}
	return stats
}
