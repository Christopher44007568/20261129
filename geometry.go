package main

import (
	"image/color"
	"math"
)

const designSize = 24.0

type point struct {
	X float64
	Y float64
}

type cmdKind uint8

const (
	cmdMove cmdKind = iota
	cmdLine
	cmdQuad
	cmdCubic
	cmdClose
)

type pathCmd struct {
	kind cmdKind
	p    [3]point
}

type iconPath []pathCmd

type polyline struct {
	points []point
	closed bool
}

type iconShape struct {
	paths  []iconPath
	fill   bool
	stroke bool
	color  color.RGBA
}

func p(x, y float64) point {
	return point{X: x, Y: y}
}

func moveTo(x, y float64) pathCmd {
	return pathCmd{kind: cmdMove, p: [3]point{p(x, y)}}
}

func lineTo(x, y float64) pathCmd {
	return pathCmd{kind: cmdLine, p: [3]point{p(x, y)}}
}

func quadTo(cx, cy, x, y float64) pathCmd {
	return pathCmd{kind: cmdQuad, p: [3]point{p(cx, cy), p(x, y)}}
}

func cubicTo(c1x, c1y, c2x, c2y, x, y float64) pathCmd {
	return pathCmd{kind: cmdCubic, p: [3]point{p(c1x, c1y), p(c2x, c2y), p(x, y)}}
}

func closePath() pathCmd {
	return pathCmd{kind: cmdClose}
}

func linePath(x1, y1, x2, y2 float64) iconPath {
	return iconPath{moveTo(x1, y1), lineTo(x2, y2)}
}

func polyPath(closed bool, pts ...point) iconPath {
	if len(pts) == 0 {
		return nil
	}
	out := make(iconPath, 0, len(pts)+1)
	out = append(out, moveTo(pts[0].X, pts[0].Y))
	for _, pt := range pts[1:] {
		out = append(out, lineTo(pt.X, pt.Y))
	}
	if closed {
		out = append(out, closePath())
	}
	return out
}

func circlePath(cx, cy, radius float64) iconPath {
	const k = 0.5522847498307936
	r := radius * k
	return iconPath{
		moveTo(cx+radius, cy),
		cubicTo(cx+radius, cy+r, cx+r, cy+radius, cx, cy+radius),
		cubicTo(cx-r, cy+radius, cx-radius, cy+r, cx-radius, cy),
		cubicTo(cx-radius, cy-r, cx-r, cy-radius, cx, cy-radius),
		cubicTo(cx+r, cy-radius, cx+radius, cy-r, cx+radius, cy),
		closePath(),
	}
}

func roundedRectPath(x0, y0, x1, y1, radius float64) iconPath {
	const k = 0.5522847498307936
	r := math.Min(radius, math.Min(x1-x0, y1-y0)/2)
	kr := r * k
	return iconPath{
		moveTo(x0+r, y0),
		lineTo(x1-r, y0),
		cubicTo(x1-r+kr, y0, x1, y0+r-kr, x1, y0+r),
		lineTo(x1, y1-r),
		cubicTo(x1, y1-r+kr, x1-r+kr, y1, x1-r, y1),
		lineTo(x0+r, y1),
		cubicTo(x0+r-kr, y1, x0, y1-r+kr, x0, y1-r),
		lineTo(x0, y0+r),
		cubicTo(x0, y0+r-kr, x0+r-kr, y0, x0+r, y0),
		closePath(),
	}
}

func quantize(v, offset float64) float64 {
	if offset == 0 {
		return math.Round(v)
	}
	return math.Round(v-offset) + offset
}

func transformPath(src iconPath, scale, snapOffset float64) iconPath {
	out := make(iconPath, len(src))
	for i, c := range src {
		out[i].kind = c.kind
		for j := range c.p {
			out[i].p[j] = point{
				X: quantize(c.p[j].X*scale, snapOffset),
				Y: quantize(c.p[j].Y*scale, snapOffset),
			}
		}
	}
	return out
}

func flattenPath(path iconPath) []polyline {
	var lines []polyline
	var current []point
	var cursor point

	finish := func(closed bool) {
		if len(current) >= 2 {
			lines = append(lines, polyline{points: current, closed: closed})
		}
		current = nil
	}

	for _, c := range path {
		switch c.kind {
		case cmdMove:
			finish(false)
			cursor = c.p[0]
			current = []point{cursor}
		case cmdLine:
			if len(current) == 0 {
				current = []point{cursor}
			}
			cursor = c.p[0]
			current = append(current, cursor)
		case cmdQuad:
			if len(current) == 0 {
				current = []point{cursor}
			}
			for i := 1; i <= 10; i++ {
				t := float64(i) / 10
				mt := 1 - t
				x := mt*mt*cursor.X + 2*mt*t*c.p[0].X + t*t*c.p[1].X
				y := mt*mt*cursor.Y + 2*mt*t*c.p[0].Y + t*t*c.p[1].Y
				current = append(current, point{X: x, Y: y})
			}
			cursor = c.p[1]
		case cmdCubic:
			if len(current) == 0 {
				current = []point{cursor}
			}
			start := cursor
			for i := 1; i <= 14; i++ {
				t := float64(i) / 14
				mt := 1 - t
				x := mt*mt*mt*start.X + 3*mt*mt*t*c.p[0].X + 3*mt*t*t*c.p[1].X + t*t*t*c.p[2].X
				y := mt*mt*mt*start.Y + 3*mt*mt*t*c.p[0].Y + 3*mt*t*t*c.p[1].Y + t*t*t*c.p[2].Y
				current = append(current, point{X: x, Y: y})
			}
			cursor = c.p[2]
		case cmdClose:
			if len(current) > 1 {
				finish(true)
			}
			cursor = point{}
		}
	}
	finish(false)
	return lines
}
