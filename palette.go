package main

import "image/color"

type Palette struct {
	PaperTop    color.RGBA
	PaperBottom color.RGBA
	Ink         color.RGBA
	InkSoft     color.RGBA
	InkWash     color.RGBA
	Skin        color.RGBA
	SkinShade   color.RGBA
	Red         color.RGBA
	RedDark     color.RGBA
	Gold        color.RGBA
	Paper       color.RGBA
}

var mangaPalette = Palette{
	PaperTop:    color.RGBA{247, 242, 225, 255},
	PaperBottom: color.RGBA{225, 216, 195, 255},
	Ink:         color.RGBA{23, 23, 29, 255},
	InkSoft:     color.RGBA{49, 50, 60, 255},
	InkWash:     color.RGBA{100, 99, 105, 255},
	Skin:        color.RGBA{235, 190, 149, 255},
	SkinShade:   color.RGBA{189, 129, 103, 255},
	Red:         color.RGBA{194, 55, 48, 255},
	RedDark:     color.RGBA{108, 34, 37, 255},
	Gold:        color.RGBA{218, 167, 65, 255},
	Paper:       color.RGBA{250, 246, 232, 255},
}
