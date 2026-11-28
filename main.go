// 山体地层剖面渲染：岩层厚度、断层偏移、侵蚀切面。
// 纯 Go 标准库（image/png），不依赖任何图形 SDK。
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// Layer 岩层定义，索引 0 为最老（最底部）层。
type Layer struct {
	Name  string
	Thick float64 // 厚度，米
	Col   color.RGBA
}

// 地层柱：自老到新 L1..L9。L9 最年轻，在抬升盘被侵蚀殆尽，
// 仅在下降盘保留，用于体现断层两侧层序对应关系。
var layers = []Layer{
	{"L1", 60, color.RGBA{0x8d, 0x6e, 0x63, 0xff}},
	{"L2", 45, color.RGBA{0xbc, 0xaa, 0x8f, 0xff}},
	{"L3", 70, color.RGBA{0x7e, 0x9c, 0x6a, 0xff}},
	{"L4", 40, color.RGBA{0xd9, 0xc8, 0x7a, 0xff}},
	{"L5", 55, color.RGBA{0x6f, 0x9e, 0xb8, 0xff}},
	{"L6", 50, color.RGBA{0xc4, 0x8a, 0x5a, 0xff}},
	{"L7", 45, color.RGBA{0x9a, 0x7f, 0xb5, 0xff}},
	{"L8", 60, color.RGBA{0x5f, 0x8f, 0x8a, 0xff}},
	{"L9", 55, color.RGBA{0xb5, 0x6a, 0x6a, 0xff}},
}

const (
	imgW, imgH = 1120, 680
	secX0      = 40
	secX1      = 850
	secBot     = 620
	pixPerM    = 1.05
	faultXTop  = 430.0
	faultDip   = 75.0 * math.Pi / 180
	faultThrow = 65.0
)

var (
	skyCol      = color.RGBA{0xea, 0xf2, 0xf8, 0xff}
	basementCol = color.RGBA{0x4a, 0x4a, 0x4a, 0xff}
	faultCol    = color.RGBA{0x20, 0x20, 0x20, 0xff}
	surfaceCol  = color.RGBA{0x5a, 0x3d, 0x2b, 0xff}
	textCol     = color.RGBA{0x1a, 0x1a, 0x1a, 0xff}
)

var tops []float64
var totalThick float64
var yDatum float64

func init() {
	for _, l := range layers {
		totalThick += l.Thick
	}
	tops = make([]float64, len(layers))
	acc := totalThick
	for i, l := range layers {
		acc -= l.Thick
		tops[i] = acc
	}
	yDatum = secBot - totalThick*pixPerM
}

// layerAt 按地层深度 d（米，相对 L9 顶面）查层号。
func layerAt(d float64) int {
	if d < 0 {
		return len(layers) - 1
	}
	if d >= totalThick {
		return -1
	}
	for i := 0; i < len(layers); i++ {
		if d >= tops[i] {
			return i
		}
	}
	return 0
}

// surfaceY 侵蚀后的山体地表（屏幕 y，越小越高）。
func surfaceY(x float64, reliefScale float64) float64 {
	relief := 110*math.Exp(-math.Pow((x-300)/190, 2)) +
		55*math.Exp(-math.Pow((x-660)/130, 2)) +
		9*math.Sin(x/57.0)
	return (yDatum + 60*pixPerM) - relief*reliefScale*pixPerM
}

// faultX 断层面在屏幕深度 y 处的 x 位置（向右倾的平面）。
func faultX(y float64) float64 {
	return faultXTop + (y-surfaceY(faultXTop, 1.0))/math.Tan(faultDip)
}

// stratDepthAt 屏幕点 (x,y) 对应的地层深度：右盘整体下落 faultThrow。
func stratDepthAt(x, y float64) float64 {
	d := (y - yDatum) / pixPerM
	if x > faultX(y) {
		d -= faultThrow
	}
	return d
}

func main() {
	img := image.NewRGBA(image.Rect(0, 0, imgW, imgH))

	relief := 1.0
	var counts []int
	for attempt := 0; attempt < 6; attempt++ {
		counts = rasterizeSection(img, relief)
		missing := false
		for i, c := range counts {
			if c == 0 {
				fmt.Printf("层 %s 被侵蚀殆尽，降低起伏重绘 (relief=%.2f)\n", layers[i].Name, relief)
				missing = true
			}
		}
		if !missing {
			break
		}
		relief *= 0.8
	}

	drawFaultLine(img)
	drawSurfaceLine(img, relief)
	drawLabels(img, relief)
	drawLegend(img)

	f, err := os.Create("artifacts/mountain_section.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
	fmt.Println("已输出 artifacts/mountain_section.png")
	for i, c := range counts {
		fmt.Printf("  %s: %d px\n", layers[i].Name, c)
	}
}

// drawLabels 在每个层的连续出露带内标注层号。
func drawLabels(img *image.RGBA, relief float64) {
	for idx, l := range layers {
		// 每盘最多标注一次，体现断层两侧层序对应。
		for _, side := range [2]int{0, 1} {
			placed := false
			for x := secX0 + 50; x < secX1-60 && !placed; x += 30 {
				fx := faultX(float64(yDatum)) - 30
				if side == 0 && float64(x) > fx {
					break
				}
				if side == 1 && float64(x) < faultX(secBot)+40 {
					continue
				}
				y0, y1 := layerRunAt(img, idx, x, relief)
				if y1-y0 < 26 {
					continue
				}
				col := textCol
				lum := 0.299*float64(l.Col.R) + 0.587*float64(l.Col.G) + 0.114*float64(l.Col.B)
				if lum < 110 {
					col = color.RGBA{0xf5, 0xf5, 0xf5, 0xff}
				}
				w := textWidth(l.Name, 2)
				drawText(img, x-w/2, (y0+y1)/2-7, 2, l.Name, col)
				placed = true
			}
		}
	}
	// 断层符号
	fy := int(surfaceY(faultXTop, relief)) + 26
	drawText(img, int(faultX(float64(fy)))+10, fy, 2, "F", faultCol)
}

// layerRunAt 返回列 x 上第 idx 层的连续出露段 [y0,y1)。
func layerRunAt(img *image.RGBA, idx, x int, relief float64) (int, int) {
	y0, y1 := -1, -1
	for y := int(surfaceY(float64(x), relief)); y < secBot; y++ {
		if layerAt(stratDepthAt(float64(x), float64(y))) == idx {
			if y0 < 0 {
				y0 = y
			}
			y1 = y + 1
		} else if y0 >= 0 {
			break
		}
	}
	return y0, y1
}

// drawLegend 右侧图例：层号色块 + 厚度，按地层新老顺序（新在上）。
func drawLegend(img *image.RGBA) {
	const boxW, boxH, rowH = 46, 32, 48
	x0 := 880
	y0 := 110
	for row := range layers {
		i := len(layers) - 1 - row // 新 -> 老
		lay := layers[i]
		y := y0 + row*rowH
		for dy := 0; dy < boxH; dy++ {
			for dx := 0; dx < boxW; dx++ {
				img.SetRGBA(x0+dx, y+dy, lay.Col)
			}
		}
		for dx := 0; dx < boxW; dx++ {
			img.SetRGBA(x0+dx, y, textCol)
			img.SetRGBA(x0+dx, y+boxH-1, textCol)
		}
		for dy := 0; dy < boxH; dy++ {
			img.SetRGBA(x0, y+dy, textCol)
			img.SetRGBA(x0+boxW-1, y+dy, textCol)
		}
		drawText(img, x0+boxW+12, y+1, 2, lay.Name, textCol)
		drawText(img, x0+boxW+12, y+17, 2, fmt.Sprintf("%dm", int(lay.Thick)), textCol)
	}
}

// rasterizeSection 逐像素填充山体剖面，返回各层像素计数。
func rasterizeSection(img *image.RGBA, relief float64) []int {
	counts := make([]int, len(layers))
	for y := 0; y < imgH; y++ {
		for x := 0; x < imgW; x++ {
			img.SetRGBA(x, y, skyCol)
		}
	}
	for x := secX0; x < secX1; x++ {
		yTop := surfaceY(float64(x), relief)
		for y := int(yTop); y < secBot; y++ {
			if y < 0 {
				continue
			}
			idx := layerAt(stratDepthAt(float64(x), float64(y)))
			if idx < 0 {
				img.SetRGBA(x, y, basementCol)
				continue
			}
			img.SetRGBA(x, y, layers[idx].Col)
			counts[idx]++
		}
	}
	return counts
}

// drawFaultLine 画出断层面迹线。
func drawFaultLine(img *image.RGBA) {
	yTop := surfaceY(faultXTop, 1.0)
	for y := int(yTop); y < secBot; y++ {
		fx := int(faultX(float64(y)))
		for dx := -1; dx <= 1; dx++ {
			if fx+dx >= secX0 && fx+dx < secX1 {
				img.SetRGBA(fx+dx, y, faultCol)
			}
		}
	}
}

// drawSurfaceLine 加深侵蚀地表轮廓线。
func drawSurfaceLine(img *image.RGBA, relief float64) {
	for x := secX0; x < secX1; x++ {
		y := int(surfaceY(float64(x), relief))
		for dy := 0; dy < 2; dy++ {
			if y+dy < imgH {
				img.SetRGBA(x, y+dy, surfaceCol)
			}
		}
	}
}
