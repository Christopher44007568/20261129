package main

import (
	"image"
	"image/color"
	"math"
)

const sampleRows = 6

type segment struct {
	a point
	b point
}

type shapeGeometry struct {
	lines    []polyline
	segments []segment
	minX     float64
	minY     float64
	maxX     float64
	maxY     float64
}

func renderIcon(def iconDef, prof opticalProfile) *image.RGBA {
	src := def.Build(prof)
	shapes := make([]iconShape, len(src))
	for i, s := range src {
		shapes[i] = iconShape{
			fill:   s.fill,
			stroke: s.stroke,
			color:  s.color,
			paths:  make([]iconPath, len(s.paths)),
		}
		for j, path := range s.paths {
			shapes[i].paths[j] = transformPath(path, prof.scale(), prof.snapOffset())
		}
	}

	img := image.NewRGBA(image.Rect(0, 0, prof.Size, prof.Size))
	for _, shape := range shapes {
		rasterShape(img, shape, float64(prof.Stroke)/2)
	}
	return img
}

func rasterShape(img *image.RGBA, shape iconShape, halfStroke float64) {
	var all []polyline
	geom := shapeGeometry{minX: math.Inf(1), minY: math.Inf(1)}
	for _, path := range shape.paths {
		lines := flattenPath(path)
		for _, line := range lines {
			all = append(all, line)
			for i, pt := range line.points {
				if pt.X < geom.minX {
					geom.minX = pt.X
				}
				if pt.Y < geom.minY {
					geom.minY = pt.Y
				}
				if pt.X > geom.maxX {
					geom.maxX = pt.X
				}
				if pt.Y > geom.maxY {
					geom.maxY = pt.Y
				}
				if i > 0 {
					geom.segments = append(geom.segments, segment{a: line.points[i-1], b: pt})
				}
			}
			if line.closed && len(line.points) > 2 {
				geom.segments = append(geom.segments, segment{a: line.points[len(line.points)-1], b: line.points[0]})
			}
		}
	}
	geom.lines = all
	if math.IsInf(geom.minX, 1) {
		return
	}

	pad := 1.0
	if shape.stroke {
		pad = halfStroke + 1
	}
	x0 := maxInt(0, int(math.Floor(geom.minX-pad)))
	y0 := maxInt(0, int(math.Floor(geom.minY-pad)))
	x1 := minInt(img.Bounds().Dx(), int(math.Ceil(geom.maxX+pad)))
	y1 := minInt(img.Bounds().Dy(), int(math.Ceil(geom.maxY+pad)))

	const samples = sampleRows * sampleRows
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			inside := 0
			for sy := 0; sy < sampleRows; sy++ {
				for sx := 0; sx < sampleRows; sx++ {
					pt := point{
						X: float64(x) + (float64(sx)+0.5)/sampleRows,
						Y: float64(y) + (float64(sy)+0.5)/sampleRows,
					}
					if shape.stroke {
						if pointNearStroke(pt, geom.segments, halfStroke) {
							inside++
						}
					} else if shape.fill && pointInEvenOdd(pt, geom.lines) {
						inside++
					}
				}
			}
			if inside > 0 {
				blendPixel(img, x, y, shape.color, float64(inside)/samples)
			}
		}
	}
}

func pointNearStroke(pt point, segments []segment, halfWidth float64) bool {
	limit := halfWidth * halfWidth
	for _, seg := range segments {
		if distanceToSegmentSquared(pt, seg.a, seg.b) <= limit {
			return true
		}
	}
	return false
}

func distanceToSegmentSquared(pt, a, b point) float64 {
	dx := b.X - a.X
	dy := b.Y - a.Y
	if dx == 0 && dy == 0 {
		x := pt.X - a.X
		y := pt.Y - a.Y
		return x*x + y*y
	}
	t := ((pt.X-a.X)*dx + (pt.Y-a.Y)*dy) / (dx*dx + dy*dy)
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	x := pt.X - (a.X + t*dx)
	y := pt.Y - (a.Y + t*dy)
	return x*x + y*y
}

func pointInEvenOdd(pt point, lines []polyline) bool {
	inside := false
	for _, line := range lines {
		if len(line.points) < 3 {
			continue
		}
		if pointInPolygon(pt, line.points) {
			inside = !inside
		}
	}
	return inside
}

func pointInPolygon(pt point, poly []point) bool {
	inside := false
	j := len(poly) - 1
	for i := 0; i < len(poly); i++ {
		yi := poly[i].Y
		yj := poly[j].Y
		if (yi > pt.Y) != (yj > pt.Y) {
			x := (poly[j].X-poly[i].X)*(pt.Y-yi)/(yj-yi) + poly[i].X
			if pt.X < x {
				inside = !inside
			}
		}
		j = i
	}
	return inside
}

func blendPixel(img *image.RGBA, x, y int, src color.RGBA, alpha float64) {
	if alpha <= 0 {
		return
	}
	if alpha > 1 {
		alpha = 1
	}
	i := img.PixOffset(x, y)
	dstA := float64(img.Pix[i+3]) / 255
	outA := alpha + dstA*(1-alpha)
	if outA <= 0 {
		return
	}
	img.Pix[i+0] = uint8((float64(src.R)*alpha + float64(img.Pix[i+0])*dstA*(1-alpha)) / outA)
	img.Pix[i+1] = uint8((float64(src.G)*alpha + float64(img.Pix[i+1])*dstA*(1-alpha)) / outA)
	img.Pix[i+2] = uint8((float64(src.B)*alpha + float64(img.Pix[i+2])*dstA*(1-alpha)) / outA)
	img.Pix[i+3] = uint8(outA * 255)
}

func minInt(a, b int) int {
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
