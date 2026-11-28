package main

// Mask is a full-resolution coverage buffer plus its placement rectangle.
type Mask struct {
	Alpha []uint8
	W, H  int
}

// RenderTextMask rasterizes the lines as a blocky bitmap and returns its mask.
func RenderTextMask(lines []string, scale, lineGap int) *Mask {
	width, height := textSize(lines, scale, lineGap)
	mask := &Mask{Alpha: make([]uint8, width*height), W: width, H: height}

	cursorY := 0
	for _, line := range lines {
		cursorX := 0
		for _, r := range line {
			glyph, ok := glyph5x7[r]
			if !ok {
				cursorX += glyphAdvance * scale
				continue
			}
			for row := 0; row < glyphRows; row++ {
				bits := glyph[row]
				for col := 0; col < glyphCols; col++ {
					if bits&(1<<uint(glyphCols-1-col)) == 0 {
						continue
					}
					fillBlock(mask, cursorX+col*scale, cursorY+row*scale, scale, scale)
				}
			}
			cursorX += glyphAdvance * scale
		}
		cursorY += glyphRows*scale + lineGap
	}
	return mask
}

func fillBlock(m *Mask, x, y, w, h int) {
	for dy := 0; dy < h; dy++ {
		row := y + dy
		if row < 0 || row >= m.H {
			continue
		}
		for dx := 0; dx < w; dx++ {
			col := x + dx
			if col < 0 || col >= m.W {
				continue
			}
			m.Alpha[row*m.W+col] = 255
		}
	}
}

// Dilate returns a new mask expanded in every direction by radius pixels.
// The returned mask has the same size; pixels pushed outside are clipped.
func Dilate(m *Mask, radius int) *Mask {
	if radius <= 0 {
		out := &Mask{Alpha: append([]uint8(nil), m.Alpha...), W: m.W, H: m.H}
		return out
	}
	out := &Mask{Alpha: make([]uint8, m.W*m.H), W: m.W, H: m.H}
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			if m.Alpha[y*m.W+x] == 0 {
				continue
			}
			for dy := -radius; dy <= radius; dy++ {
				ny := y + dy
				if ny < 0 || ny >= m.H {
					continue
				}
				for dx := -radius; dx <= radius; dx++ {
					// Circular footprint keeps the stroke weight even at corners.
					if dx*dx+dy*dy > radius*radius+radius {
						continue
					}
					nx := x + dx
					if nx < 0 || nx >= m.W {
						continue
					}
					out.Alpha[ny*m.W+nx] = 255
				}
			}
		}
	}
	return out
}

// SubtractMask marks every coverage pixel present in inner as transparent.
func SubtractMask(outer, inner *Mask) *Mask {
	out := &Mask{Alpha: append([]uint8(nil), outer.Alpha...), W: outer.W, H: outer.H}
	for i, v := range inner.Alpha {
		if v != 0 {
			out.Alpha[i] = 0
		}
	}
	return out
}

// CountCoverage returns the number of fully covered pixels.
func CountCoverage(m *Mask) int {
	count := 0
	for _, v := range m.Alpha {
		if v != 0 {
			count++
		}
	}
	return count
}
