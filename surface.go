package main

import (
	"image"
	"image/color"
	"math"
)

type maskKind int

const (
	maskCharacter maskKind = iota
	maskOutline
	maskPlatform
	maskEdge
	maskFine
	maskHighlight
	maskCharacterFill
	maskCount
)

type point struct {
	x float64
	y float64
}

type surface struct {
	w, h  int
	pix   []float64
	masks [maskCount][]float32
}

func newSurface(w, h int) *surface {
	s := &surface{w: w, h: h, pix: make([]float64, w*h*3)}
	for i := range s.masks {
		s.masks[i] = make([]float32, w*h)
	}
	return s
}

func (s *surface) at(x, y int) RGB {
	i := (y*s.w + x) * 3
	return RGB{s.pix[i], s.pix[i+1], s.pix[i+2]}
}

func (s *surface) blend(x, y int, c RGB, alpha float64) {
	if x < 0 || y < 0 || x >= s.w || y >= s.h || alpha <= 0 {
		return
	}
	alpha = clamp(alpha, 0, 1)
	i := (y*s.w + x) * 3
	s.pix[i] = c.R*alpha + s.pix[i]*(1-alpha)
	s.pix[i+1] = c.G*alpha + s.pix[i+1]*(1-alpha)
	s.pix[i+2] = c.B*alpha + s.pix[i+2]*(1-alpha)
}

func (s *surface) touchMask(k maskKind, x, y int, coverage float64) {
	if x < 0 || y < 0 || x >= s.w || y >= s.h {
		return
	}
	coverage = clamp(coverage, 0, 1)
	i := y*s.w + x
	if float32(coverage) > s.masks[k][i] {
		s.masks[k][i] = float32(coverage)
	}
}

func (s *surface) fillBackground(top, bottom RGB) {
	for y := 0; y < s.h; y++ {
		t := float64(y) / float64(s.h-1)
		row := top.mix(bottom, t)
		for x := 0; x < s.w; x++ {
			i := (y*s.w + x) * 3
			s.pix[i] = row.R
			s.pix[i+1] = row.G
			s.pix[i+2] = row.B
		}
	}
}

func (s *surface) fillRect(x0, y0, x1, y1 float64, c RGB, alpha float64, mask maskKind) {
	minX := maxInt(0, int(math.Floor(x0))-1)
	maxX := minInt(s.w-1, int(math.Ceil(x1))+1)
	minY := maxInt(0, int(math.Floor(y0))-1)
	maxY := minInt(s.h-1, int(math.Ceil(y1))+1)
	for y := minY; y <= maxY; y++ {
		py := float64(y) + 0.5
		for x := minX; x <= maxX; x++ {
			px := float64(x) + 0.5
			d := math.Max(math.Max(x0-px, px-x1), math.Max(y0-py, py-y1))
			cov := clamp(0.5-d, 0, 1)
			if cov <= 0 {
				continue
			}
			s.blend(x, y, c, cov*alpha)
			if mask >= 0 {
				s.touchMask(mask, x, y, cov)
			}
		}
	}
}

func (s *surface) fillCircle(cx, cy, radius float64, c RGB, alpha float64, mask maskKind) {
	minX := maxInt(0, int(math.Floor(cx-radius))-1)
	maxX := minInt(s.w-1, int(math.Ceil(cx+radius))+1)
	minY := maxInt(0, int(math.Floor(cy-radius))-1)
	maxY := minInt(s.h-1, int(math.Ceil(cy+radius))+1)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			d := math.Hypot(dx, dy) - radius
			cov := clamp(0.5-d, 0, 1)
			if cov <= 0 {
				continue
			}
			s.blend(x, y, c, cov*alpha)
			if mask >= 0 {
				s.touchMask(mask, x, y, cov)
			}
		}
	}
}

func (s *surface) fillEllipse(cx, cy, rx, ry float64, c RGB, alpha float64, mask maskKind) {
	minX := maxInt(0, int(math.Floor(cx-rx))-1)
	maxX := minInt(s.w-1, int(math.Ceil(cx+rx))+1)
	minY := maxInt(0, int(math.Floor(cy-ry))-1)
	maxY := minInt(s.h-1, int(math.Ceil(cy+ry))+1)
	invR := 1 / math.Max(rx, 0.001)
	invRy := 1 / math.Max(ry, 0.001)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			dx := (float64(x) + 0.5 - cx) * invR
			dy := (float64(y) + 0.5 - cy) * invRy
			d := (math.Hypot(dx, dy) - 1) * math.Min(rx, ry)
			cov := clamp(0.5-d, 0, 1)
			if cov <= 0 {
				continue
			}
			s.blend(x, y, c, cov*alpha)
			if mask >= 0 {
				s.touchMask(mask, x, y, cov)
			}
		}
	}
}

func (s *surface) strokeSegment(x0, y0, x1, y1, width float64, c RGB, alpha float64, mask maskKind) {
	half := width * 0.5
	minX := maxInt(0, int(math.Floor(math.Min(x0, x1)-half))-1)
	maxX := minInt(s.w-1, int(math.Ceil(math.Max(x0, x1)+half))+1)
	minY := maxInt(0, int(math.Floor(math.Min(y0, y1)-half))-1)
	maxY := minInt(s.h-1, int(math.Ceil(math.Max(y0, y1)+half))+1)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			d := segmentDistance(float64(x)+0.5, float64(y)+0.5, x0, y0, x1, y1) - half
			cov := clamp(0.5-d, 0, 1)
			if cov <= 0 {
				continue
			}
			s.blend(x, y, c, cov*alpha)
			if mask >= 0 {
				s.touchMask(mask, x, y, cov)
			}
		}
	}
}

func (s *surface) strokePolyline(points []point, width float64, c RGB, alpha float64, mask maskKind) {
	for i := 0; i+1 < len(points); i++ {
		s.strokeSegment(points[i].x, points[i].y, points[i+1].x, points[i+1].y, width, c, alpha, mask)
	}
	for _, p := range points {
		s.fillCircle(p.x, p.y, width*0.5, c, alpha, mask)
	}
}

func (s *surface) strokePolygon(points []point, width float64, c RGB, alpha float64, mask maskKind) {
	if len(points) < 2 {
		return
	}
	for i := range points {
		a := points[i]
		b := points[(i+1)%len(points)]
		s.strokeSegment(a.x, a.y, b.x, b.y, width, c, alpha, mask)
	}
}

func (s *surface) fillPolygon(points []point, c RGB, alpha float64, mask maskKind) {
	if len(points) < 3 {
		return
	}
	minX, maxX := points[0].x, points[0].x
	minY, maxY := points[0].y, points[0].y
	for _, p := range points[1:] {
		minX = math.Min(minX, p.x)
		maxX = math.Max(maxX, p.x)
		minY = math.Min(minY, p.y)
		maxY = math.Max(maxY, p.y)
	}
	startX := maxInt(0, int(math.Floor(minX))-1)
	endX := minInt(s.w-1, int(math.Ceil(maxX))+1)
	startY := maxInt(0, int(math.Floor(minY))-1)
	endY := minInt(s.h-1, int(math.Ceil(maxY))+1)
	const sub = 4
	const samples = sub * sub
	for y := startY; y <= endY; y++ {
		for x := startX; x <= endX; x++ {
			hits := 0
			for sy := 0; sy < sub; sy++ {
				for sx := 0; sx < sub; sx++ {
					px := float64(x) + (float64(sx)+0.5)/sub
					py := float64(y) + (float64(sy)+0.5)/sub
					if pointInPolygon(px, py, points) {
						hits++
					}
				}
			}
			if hits == 0 {
				continue
			}
			cov := float64(hits) / samples
			s.blend(x, y, c, cov*alpha)
			if mask >= 0 {
				s.touchMask(mask, x, y, cov)
			}
		}
	}
}

func (s *surface) image() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, s.w, s.h))
	for y := 0; y < s.h; y++ {
		for x := 0; x < s.w; x++ {
			c := s.at(x, y)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(clamp(c.R, 0, 1)*255 + 0.5),
				G: uint8(clamp(c.G, 0, 1)*255 + 0.5),
				B: uint8(clamp(c.B, 0, 1)*255 + 0.5),
				A: 255,
			})
		}
	}
	return img
}

func pointInPolygon(x, y float64, points []point) bool {
	inside := false
	j := len(points) - 1
	for i := 0; i < len(points); i++ {
		yi, yj := points[i].y, points[j].y
		if (yi > y) != (yj > y) &&
			x < (points[j].x-points[i].x)*(y-yi)/(yj-yi)+points[i].x {
			inside = !inside
		}
		j = i
	}
	return inside
}

func segmentDistance(px, py, x0, y0, x1, y1 float64) float64 {
	dx, dy := x1-x0, y1-y0
	lengthSq := dx*dx + dy*dy
	if lengthSq == 0 {
		return math.Hypot(px-x0, py-y0)
	}
	t := ((px-x0)*dx + (py-y0)*dy) / lengthSq
	t = clamp(t, 0, 1)
	return math.Hypot(px-(x0+t*dx), py-(y0+t*dy))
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

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
