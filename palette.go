package main

import "image/color"

type paletteSet struct {
	Paper   color.RGBA
	Panel   color.RGBA
	Ink     color.RGBA
	Muted   color.RGBA
	Rule    color.RGBA
	Accent  color.RGBA
	Soft    color.RGBA
	Accent2 color.RGBA
	White   color.RGBA
}

var palette = paletteSet{
	Paper:   color.RGBA{R: 242, G: 240, B: 232, A: 255},
	Panel:   color.RGBA{R: 253, G: 252, B: 247, A: 255},
	Ink:     color.RGBA{R: 24, G: 31, B: 27, A: 255},
	Muted:   color.RGBA{R: 111, G: 117, B: 108, A: 255},
	Rule:    color.RGBA{R: 213, G: 211, B: 201, A: 255},
	Accent:  color.RGBA{R: 225, G: 77, B: 43, A: 255},
	Soft:    color.RGBA{R: 246, G: 211, B: 198, A: 255},
	Accent2: color.RGBA{R: 25, G: 92, B: 79, A: 255},
	White:   color.RGBA{R: 255, G: 255, B: 255, A: 255},
}

func strokeShape(paths ...iconPath) iconShape {
	return iconShape{paths: paths, stroke: true, color: palette.Ink}
}

func fillShape(c color.RGBA, paths ...iconPath) iconShape {
	return iconShape{paths: paths, fill: true, color: c}
}
