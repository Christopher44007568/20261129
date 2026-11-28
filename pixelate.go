package main

import (
	"image"
	"image/color"
	"math"
)

type pixelFrame struct {
	w, h  int
	index []uint8
	cover []float32
}

type cellStats struct {
	color    RGB
	avg      [maskCount]float64
	max      [maskCount]float64
	variance float64
}

func pixelate(src *surface, targetW, targetH int) *pixelFrame {
	levels := buildMipChain(src)
	fineLevel := levelNearWidth(levels, targetW*4)
	coarseLevel := levelNearWidth(levels, targetW)
	frame := &pixelFrame{
		w:     targetW,
		h:     targetH,
		index: make([]uint8, targetW*targetH),
		cover: make([]float32, targetW*targetH),
	}

	for ty := 0; ty < targetH; ty++ {
		for tx := 0; tx < targetW; tx++ {
			stats := sampleCell(src, tx, ty, targetW, targetH)

			u := (float64(tx) + 0.5) * float64(fineLevel.w) / float64(targetW)
			v := (float64(ty) + 0.5) * float64(fineLevel.h) / float64(targetH)
			fine := sampleMip(fineLevel, u, v)

			u = (float64(tx) + 0.5) * float64(coarseLevel.w) / float64(targetW)
			v = (float64(ty) + 0.5) * float64(coarseLevel.h) / float64(targetH)
			coarse := sampleMip(coarseLevel, u, v)

			contrast := clamp(math.Sqrt(stats.variance)*14, 0, 1)
			fineWeight := 0.10 + 0.15*contrast
			coarseWeight := 0.24 - 0.11*contrast
			baseWeight := 1 - fineWeight - coarseWeight
			blended := RGB{
				R: stats.color.R*baseWeight + fine.R*fineWeight + coarse.R*coarseWeight,
				G: stats.color.G*baseWeight + fine.G*fineWeight + coarse.G*coarseWeight,
				B: stats.color.B*baseWeight + fine.B*fineWeight + coarse.B*coarseWeight,
			}

			index, protection := choosePalette(blended, stats)
			pos := ty*targetW + tx
			frame.index[pos] = uint8(index)
			frame.cover[pos] = protection
		}
	}

	removeIsolatedNoise(frame)
	return frame
}

func sampleCell(src *surface, tx, ty, targetW, targetH int) cellStats {
	x0 := float64(tx) * float64(src.w) / float64(targetW)
	x1 := float64(tx+1) * float64(src.w) / float64(targetW)
	y0 := float64(ty) * float64(src.h) / float64(targetH)
	y1 := float64(ty+1) * float64(src.h) / float64(targetH)
	startX := maxInt(0, int(math.Floor(x0)))
	endX := minInt(src.w-1, int(math.Ceil(x1))-1)
	startY := maxInt(0, int(math.Floor(y0)))
	endY := minInt(src.h-1, int(math.Ceil(y1))-1)

	var stats cellStats
	var sumLum, sumLumSq, totalWeight float64
	maxCoverage := [maskCount]float64{}
	for sy := startY; sy <= endY; sy++ {
		overlapY := math.Min(y1, float64(sy+1)) - math.Max(y0, float64(sy))
		if overlapY <= 0 {
			continue
		}
		for sx := startX; sx <= endX; sx++ {
			overlapX := math.Min(x1, float64(sx+1)) - math.Max(x0, float64(sx))
			if overlapX <= 0 {
				continue
			}
			weight := overlapX * overlapY
			i := (sy*src.w + sx) * 3
			r := src.pix[i]
			g := src.pix[i+1]
			b := src.pix[i+2]
			stats.color.R += r * weight
			stats.color.G += g * weight
			stats.color.B += b * weight
			lum := 0.299*r + 0.587*g + 0.114*b
			sumLum += lum * weight
			sumLumSq += lum * lum * weight
			totalWeight += weight

			mi := sy*src.w + sx
			for kind := maskKind(0); kind < maskCount; kind++ {
				cov := float64(src.masks[kind][mi])
				stats.avg[kind] += cov * weight
				if cov > maxCoverage[kind] {
					maxCoverage[kind] = cov
				}
			}
		}
	}
	if totalWeight > 0 {
		stats.color.R /= totalWeight
		stats.color.G /= totalWeight
		stats.color.B /= totalWeight
		for kind := maskKind(0); kind < maskCount; kind++ {
			stats.avg[kind] /= totalWeight
			stats.max[kind] = maxCoverage[kind]
		}
		mean := sumLum / totalWeight
		stats.variance = math.Max(0, sumLumSq/totalWeight-mean*mean)
	}
	return stats
}

func choosePalette(c RGB, stats cellStats) (int, float32) {
	// Semantic structure outranks colour similarity. These rules turn
	// sub-pixel coverage into one intentional contour pixel instead of a
	// washed-out blend that would vanish against the sky.
	if stats.max[maskOutline] > 0.16 && stats.avg[maskOutline] > 0.025 {
		return paletteInk, 1
	}
	if stats.max[maskEdge] > 0.14 && stats.avg[maskEdge] > 0.018 {
		return paletteBone, 1
	}
	if stats.max[maskHighlight] > 0.10 && stats.avg[maskHighlight] > 0.012 {
		return paletteCream, 0.8
	}
	if stats.max[maskFine] > 0.42 && stats.avg[maskFine] > 0.055 {
		return paletteInk, 0.7
	}
	if stats.max[maskCharacter] > 0.58 && stats.avg[maskCharacter] > 0.16 {
		return nearestIn(c, characterPalette), 0.55
	}
	if stats.avg[maskPlatform] > 0.48 {
		return nearestIn(c, platformPalette), 0
	}
	return nearestColor(c), 0
}

func removeIsolatedNoise(frame *pixelFrame) {
	original := append([]uint8(nil), frame.index...)
	for y := 1; y < frame.h-1; y++ {
		for x := 1; x < frame.w-1; x++ {
			pos := y*frame.w + x
			if frame.cover[pos] > 0.12 {
				continue
			}
			same := 0
			counts := [len(palette)]int{}
			for oy := -1; oy <= 1; oy++ {
				for ox := -1; ox <= 1; ox++ {
					if ox == 0 && oy == 0 {
						continue
					}
					v := original[(y+oy)*frame.w+x+ox]
					counts[v]++
					if v == original[pos] {
						same++
					}
				}
			}
			if same > 0 {
				continue
			}
			best, bestCount := original[pos], 0
			for i, n := range counts {
				if n > bestCount {
					best = uint8(i)
					bestCount = n
				}
			}
			if bestCount >= 4 {
				frame.index[pos] = best
			}
		}
	}
}

func (f *pixelFrame) colorAt(x, y int) RGB {
	return palette[f.index[y*f.w+x]]
}

func (f *pixelFrame) image() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, f.w, f.h))
	for y := 0; y < f.h; y++ {
		for x := 0; x < f.w; x++ {
			c := f.colorAt(x, y)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(c.R*255 + 0.5),
				G: uint8(c.G*255 + 0.5),
				B: uint8(c.B*255 + 0.5),
				A: 255,
			})
		}
	}
	return img
}

func magnify(frame *pixelFrame, scale int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, frame.w*scale, frame.h*scale))
	for y := 0; y < img.Rect.Dy(); y++ {
		srcY := y / scale
		for x := 0; x < img.Rect.Dx(); x++ {
			c := frame.colorAt(x/scale, srcY)
			i := img.PixOffset(x, y)
			img.Pix[i+0] = uint8(c.R*255 + 0.5)
			img.Pix[i+1] = uint8(c.G*255 + 0.5)
			img.Pix[i+2] = uint8(c.B*255 + 0.5)
			img.Pix[i+3] = 255
		}
	}
	return img
}
