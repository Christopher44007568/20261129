package main

type FillResult struct {
	W, H   int
	Pixels []RGB
	Depth  []float64
	Source []uint8 // 0 original, 1 horizontal, 2 vertical, 3 fallback
	Stats  FillStats
}

type FillStats struct {
	FilledPixels        int `json:"filled_pixels"`
	HorizontalPixels    int `json:"horizontal_extension_pixels"`
	VerticalPixels      int `json:"vertical_extension_pixels"`
	FallbackPixels      int `json:"fallback_pixels"`
	BackgroundPreferred int `json:"far_depth_preferred_pixels"`
	RemainingPixels     int `json:"remaining_pixels"`
}

const (
	fillOriginal   = 0
	fillHorizontal = 1
	fillVertical   = 2
	fillFallback   = 3
)

func EdgeExtend(wr *WarpResult) *FillResult {
	n := wr.W * wr.H
	out := &FillResult{
		W:      wr.W,
		H:      wr.H,
		Pixels: append([]RGB(nil), wr.Pixels...),
		Depth:  append([]float64(nil), wr.Depth...),
		Source: make([]uint8, n),
	}
	left := nearestDistance(wr.Valid, wr.W, wr.H, -1, 0)
	right := nearestDistance(wr.Valid, wr.W, wr.H, 1, 0)
	up := nearestDistance(wr.Valid, wr.W, wr.H, 0, -1)
	down := nearestDistance(wr.Valid, wr.W, wr.H, 0, 1)

	for y := 0; y < wr.H; y++ {
		for x := 0; x < wr.W; x++ {
			i := y*wr.W + x
			if wr.Valid[i] {
				continue
			}
			ld, rd := left[i], right[i]
			if ld > 0 || rd > 0 {
				c, d, preferFar := horizontalFill(wr, x, y, ld, rd)
				out.Pixels[i], out.Depth[i] = c, d
				out.Source[i] = fillHorizontal
				out.Stats.HorizontalPixels++
				if preferFar {
					out.Stats.BackgroundPreferred++
				}
				continue
			}
			ud, dd := up[i], down[i]
			if ud > 0 || dd > 0 {
				c, d := verticalFill(wr, x, y, ud, dd)
				out.Pixels[i], out.Depth[i] = c, d
				out.Source[i] = fillVertical
				out.Stats.VerticalPixels++
				continue
			}
		}
	}

	// Defensive fallback for pathological fully empty rows/columns. Normal
	// renders never reach this because the right margin has a valid left edge.
	for {
		changed := false
		for y := 0; y < wr.H; y++ {
			for x := 0; x < wr.W; x++ {
				i := y*wr.W + x
				if wr.Valid[i] || out.Depth[i] > 0 {
					continue
				}
				c, d, ok := neighborAverage(out, x, y)
				if ok {
					out.Pixels[i], out.Depth[i] = c, d
					out.Source[i] = fillFallback
					out.Stats.FallbackPixels++
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}
	out.Stats.FilledPixels = out.Stats.HorizontalPixels + out.Stats.VerticalPixels + out.Stats.FallbackPixels
	for i, valid := range wr.Valid {
		if !valid && out.Depth[i] <= 0 {
			out.Stats.RemainingPixels++
		}
	}
	return out
}

// nearestDistance returns the distance to the closest valid pixel in a
// direction. Distances are strict: a valid current pixel has distance 0, and
// holes get values starting at 1.
func nearestDistance(valid []bool, w, h, dx, dy int) []int {
	dist := make([]int, len(valid))
	for i := range dist {
		dist[i] = -1
	}
	if dx != 0 {
		for y := 0; y < h; y++ {
			last := -1
			if dx > 0 {
				for x := w - 1; x >= 0; x-- {
					if valid[y*w+x] {
						last = x
					} else if last >= 0 {
						dist[y*w+x] = last - x
					}
				}
			} else {
				for x := 0; x < w; x++ {
					if valid[y*w+x] {
						last = x
					} else if last >= 0 {
						dist[y*w+x] = x - last
					}
				}
			}
		}
		return dist
	}
	if dy > 0 {
		for x := 0; x < w; x++ {
			last := -1
			for y := h - 1; y >= 0; y-- {
				if valid[y*w+x] {
					last = y
				} else if last >= 0 {
					dist[y*w+x] = last - y
				}
			}
		}
	} else {
		for x := 0; x < w; x++ {
			last := -1
			for y := 0; y < h; y++ {
				if valid[y*w+x] {
					last = y
				} else if last >= 0 {
					dist[y*w+x] = y - last
				}
			}
		}
	}
	return dist
}

func horizontalFill(wr *WarpResult, x, y, ld, rd int) (RGB, float64, bool) {
	var lc, rc RGB
	var lz, rz float64
	if ld > 0 {
		lc, lz = extendedSample(wr, x, y, -1, 0, ld)
	}
	if rd > 0 {
		rc, rz = extendedSample(wr, x, y, 1, 0, rd)
	}
	if ld > 0 && rd > 0 {
		far, near := mathMax(lz, rz), mathMin(lz, rz)
		if near > 0 && far/near > 1.35 {
			if lz > rz {
				return lc, lz, true
			}
			return rc, rz, true
		}
		wRight := float64(ld) / float64(ld+rd)
		return mixColor(lc, rc, wRight), mathMax(lz, rz), false
	}
	if ld > 0 {
		return lc, lz, false
	}
	return rc, rz, false
}

func verticalFill(wr *WarpResult, x, y, ud, dd int) (RGB, float64) {
	var uc, dc RGB
	var uz, dz float64
	if ud > 0 {
		uc, uz = extendedSample(wr, x, y, 0, -1, ud)
	}
	if dd > 0 {
		dc, dz = extendedSample(wr, x, y, 0, 1, dd)
	}
	if ud > 0 && dd > 0 {
		wDown := float64(ud) / float64(ud+dd)
		return mixColor(uc, dc, wDown), mathMax(uz, dz)
	}
	if ud > 0 {
		return uc, uz
	}
	return dc, dz
}

// extendedSample continues a boundary strip into a hole. It walks into the
// valid side and mirrors after a short period, which prevents a one-pixel
// edge from being smeared across a wide newly exposed margin.
func extendedSample(wr *WarpResult, x, y, dx, dy, dist int) (RGB, float64) {
	const period = 30
	offset := bounceOffset(dist-1, period)
	maxOffset := offset + 8
	for extra := 0; extra <= maxOffset; extra++ {
		step := dist + offset + extra
		sx, sy := x+dx*step, y+dy*step
		if sx >= 0 && sx < wr.W && sy >= 0 && sy < wr.H {
			i := sy*wr.W + sx
			if wr.Valid[i] {
				return wr.Pixels[i], wr.Depth[i]
			}
		}
	}
	// Always fall back to the nearest valid boundary.
	sx, sy := x+dx*dist, y+dy*dist
	if sx >= 0 && sx < wr.W && sy >= 0 && sy < wr.H {
		i := sy*wr.W + sx
		return wr.Pixels[i], wr.Depth[i]
	}
	return RGB{}, skyDepth
}

func bounceOffset(d, period int) int {
	if period <= 0 || d <= 0 {
		return maxInt(0, d)
	}
	m := d % (2 * period)
	if m <= period {
		return m
	}
	return 2*period - m
}

func neighborAverage(out *FillResult, x, y int) (RGB, float64, bool) {
	var colors []RGB
	var depths []float64
	for _, p := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		nx, ny := x+p[0], y+p[1]
		if nx < 0 || nx >= out.W || ny < 0 || ny >= out.H {
			continue
		}
		i := ny*out.W + nx
		if out.Depth[i] > 0 {
			colors = append(colors, out.Pixels[i])
			depths = append(depths, out.Depth[i])
		}
	}
	if len(colors) == 0 {
		return RGB{}, 0, false
	}
	c := colors[0]
	d := depths[0]
	for i := 1; i < len(colors); i++ {
		c = mixColor(c, colors[i], 1/float64(i+1))
		d = mathMax(d, depths[i])
	}
	return c, d, true
}

func mathMax(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func mathMin(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
