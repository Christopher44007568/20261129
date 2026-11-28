package main

import (
	"fmt"
	"image/png"
	"math"
	"os"
)

func savePNG(path string, c *Canvas) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, c.img)
}

// RenderSeam builds the first/last-frame collage (首尾拼图): the pose at
// Start next to the pose at End, with the measured seam delta and a
// pass/fail banner.
func RenderSeam(a *Anim, rep *Report) *Canvas {
	const fw, fh = 200, 220
	first := renderFrame(poseAt(a.Samples, a.Start), fw, fh)
	last := renderFrame(poseAt(a.Samples, a.End), fw, fh)

	w := fw*2 + 90
	h := fh + 90
	c := newCanvas(w, h, colBg)
	drawText(c, 12, 10, 2, "LOOP SEAM CHECK", colText)

	c.blit(first, 12, 40)
	c.blit(last, 12+fw+66, 40)
	drawText(c, 12, 40+fh+8, 2, fmt.Sprintf("FIRST T=%.2f", a.Start), colDim)
	drawText(c, 12+fw+66, 40+fh+8, 2, fmt.Sprintf("LAST T=%.2f", a.End), colDim)

	// gutter with wrap arrow
	gx := 12 + fw + 8
	gy := 40 + fh/2
	c.thickLine(gx, gy, gx+50, gy, 1, colDim)
	c.thickLine(gx+50, gy, gx+42, gy-6, 1, colDim)
	c.thickLine(gx+50, gy, gx+42, gy+6, 1, colDim)
	drawText(c, gx+4, gy-24, 1, "WRAP", colDim)

	status, col := "SEAM OK", colOK
	if !rep.SeamOK {
		status, col = "SEAM FAIL", colBad
	}
	banner := fmt.Sprintf("%s D=%.2f TOL=%.2f", status, rep.SeamD, a.SeamTolerance)
	bw := textWidth(banner, 2) + 16
	c.fillRect(12, h-30, bw, 22, col)
	drawText(c, 20, h-26, 2, banner, colBg)
	return c
}

// RenderTimeline draws the time axis (时间轴图): expected frame grid,
// actual samples, missing frames and events over the declared range.
func RenderTimeline(a *Anim, rep *Report) *Canvas {
	const (
		w      = 960
		h      = 190
		margin = 40
		axisY  = 110
	)
	c := newCanvas(w, h, colBg)
	drawText(c, 12, 10, 2, fmt.Sprintf("TIMELINE %s FPS=%.0f RANGE=%.2f-%.2f", a.Name, a.FPS, a.Start, a.End), colText)

	span := a.End - a.Start
	toX := func(t float64) int {
		return margin + int(math.Round((t-a.Start)/span*float64(w-2*margin)))
	}

	// axis with end ticks
	c.thickLine(margin, axisY, w-margin, axisY, 1, colGrid)
	for _, t := range []float64{a.Start, a.End} {
		x := toX(t)
		c.thickLine(x, axisY-6, x, axisY+6, 1, colText)
	}
	drawText(c, margin-8, axisY+14, 1, fmt.Sprintf("%.2f", a.Start), colDim)
	endLbl := fmt.Sprintf("%.2f", a.End)
	drawText(c, w-margin-textWidth(endLbl, 1)-4, axisY+14, 1, endLbl, colDim)

	// expected grid
	for _, t := range a.FrameTimes() {
		x := toX(t)
		c.line(x, axisY-3, x, axisY+3, colGrid)
	}
	// missing frames in red below the axis
	for _, t := range rep.Missing {
		x := toX(t)
		c.thickLine(x, axisY+10, x, axisY+22, 1, colBad)
	}
	// samples above the axis; events get a label
	for _, s := range a.Samples {
		if s.T < a.Start-timeEpsilon || s.T > a.End+timeEpsilon {
			continue // out-of-range samples are rejected, not drawn on the axis
		}
		x := toX(s.T)
		c.thickLine(x, axisY-14, x, axisY-2, 1, colOK)
		c.fillCircle(x, axisY-16, 2, colOK)
		if s.Event != "" {
			drawText(c, x-6, axisY-34, 1, s.Event, colWarn)
			c.line(x, axisY-26, x, axisY-18, colWarn)
		}
	}
	// legend
	lx := margin
	ly := h - 28
	c.fillRect(lx, ly, 10, 10, colOK)
	drawText(c, lx+16, ly+1, 1, "SAMPLE", colDim)
	c.fillRect(lx+90, ly, 10, 10, colBad)
	drawText(c, lx+106, ly+1, 1, "MISSING", colDim)
	c.fillRect(lx+190, ly, 10, 10, colWarn)
	drawText(c, lx+206, ly+1, 1, "EVENT", colDim)
	return c
}

// RenderLoopStrip lays out playback thumbnails in order (循环播放缩略帧),
// repeating the first two frames after the last one so the wrap-around
// junction is visible. Filled (interpolated) frames get a yellow border,
// original samples a green one; a broken seam is flagged in red.
func RenderLoopStrip(a *Anim, rep *Report, frames []Sample) *Canvas {
	const (
		tw, th = 96, 108
		pad    = 8
		perRow = 8
	)
	// playback order: all frames, then the first two again to show the wrap
	play := make([]Sample, len(frames))
	copy(play, frames)
	if len(frames) >= 2 {
		play = append(play, frames[0], frames[1])
	}
	orig := make(map[int64]bool, len(a.Samples))
	for _, s := range a.Samples {
		orig[int64(math.Round(s.T*a.FPS))] = true
	}

	rows := (len(play) + perRow - 1) / perRow
	w := perRow*(tw+pad) + pad
	h := rows*(th+pad+14) + pad + 34
	c := newCanvas(w, h, colBg)
	drawText(c, 12, 10, 2, "LOOP PLAYBACK STRIP", colText)

	for i, s := range play {
		row, col := i/perRow, i%perRow
		x := pad + col*(tw+pad)
		y := 34 + pad + row*(th+pad+14)
		thumb := scaleCanvas(renderFrame(s, 160, 180), tw, th)
		c.blit(thumb, x, y)

		border := colOK
		if !orig[int64(math.Round(s.T*a.FPS))] {
			border = colWarn // interpolated fill frame
		}
		// red junction where playback wraps from the last frame to the first
		if i == len(frames)-1 && !rep.SeamOK {
			border = colSeamMark
		}
		for b := 0; b < 2; b++ {
			c.line(x, y+b, x+tw-1, y+b, border)
			c.line(x, y+th-1-b, x+tw-1, y+th-1-b, border)
			c.line(x+b, y, x+b, y+th-1, border)
			c.line(x+tw-1-b, y, x+tw-1-b, y+th-1, border)
		}
		lbl := fmt.Sprintf("T=%.2f", s.T)
		if i >= len(frames) {
			lbl = ">" + lbl // wrap-around repeat
		}
		drawText(c, x, y+th+4, 1, lbl, colDim)
	}
	return c
}
