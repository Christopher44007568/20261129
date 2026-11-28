package main

import "math"

const (
	HUDWidth      = 960
	HUDHeight     = 600
	FrameCount    = 8
	CrosshairX    = 480.0
	CrosshairY    = 300.0
	KeepoutRadius = 68.0
)

type Mode int

const (
	ModeColor Mode = iota
	ModeGrayscale
	ModeReduced
)

func (m Mode) String() string {
	switch m {
	case ModeGrayscale:
		return "grayscale"
	case ModeReduced:
		return "reduced"
	default:
		return "color"
	}
}

type LayerID int

const (
	LayerWarning LayerID = iota
	LayerObjective
	LayerAuxiliary
	LayerCrosshair
)

func (l LayerID) String() string {
	switch l {
	case LayerWarning:
		return "warning"
	case LayerObjective:
		return "objective"
	case LayerAuxiliary:
		return "auxiliary"
	default:
		return "crosshair"
	}
}

// LayerSpec is the hierarchy contract used by the renderer and by tests.
// Importance is never expressed by hue alone: size, opacity, outline and
// motion all reinforce the same order.
type LayerSpec struct {
	ID              LayerID
	Priority        int
	TypeScale       int
	Opacity         float64
	Outline         int
	MotionPriority  int
	MotionAmplitude float64
	Critical        bool
}

var layerSpecs = []LayerSpec{
	{
		ID: LayerWarning, Priority: 40, TypeScale: 3, Opacity: 1,
		Outline: 2, MotionPriority: 4, MotionAmplitude: 2.5, Critical: true,
	},
	{
		ID: LayerObjective, Priority: 30, TypeScale: 2, Opacity: 0.94,
		Outline: 1, MotionPriority: 3, MotionAmplitude: 4.0, Critical: true,
	},
	{
		ID: LayerAuxiliary, Priority: 10, TypeScale: 1, Opacity: 0.64,
		Outline: 0, MotionPriority: 1, MotionAmplitude: 1.0, Critical: false,
	},
	{
		ID: LayerCrosshair, Priority: 50, TypeScale: 2, Opacity: 1,
		Outline: 1, MotionPriority: 0, MotionAmplitude: 0.0, Critical: true,
	},
}

func specFor(id LayerID) LayerSpec {
	for _, s := range layerSpecs {
		if s.ID == id {
			return s
		}
	}
	return LayerSpec{}
}

var (
	colBackground = RGB(0x0d1118)
	colGrid       = RGB(0x18202b)
	colGridLine   = RGB(0x222c39)
	colPanel      = RGB(0x080c12)
	colPanelSoft  = RGB(0x0b1018)
	colWhite      = RGB(0xf3f6f9)
	colWarning    = RGB(0xff8e84)
	colWarningHot = RGB(0xffc0b9)
	colWarningDim = RGB(0x7d3433)
	colObjective  = RGB(0xffb341)
	colObjectHi   = RGB(0xffd27c)
	colAux        = RGB(0x9db0c1)
	colAuxDim     = RGB(0x687d90)
	colInk        = RGB(0x05080c)
)

func luma(c HUDColor) float64 {
	return 0.2126*c.R + 0.7152*c.G + 0.0722*c.B
}

func transformMode(c *Canvas, mode Mode) *Canvas {
	if mode == ModeColor {
		return c
	}
	out := NewCanvas(c.W, c.H)
	for i, p := range c.Pix {
		y := luma(p)
		if mode == ModeGrayscale {
			p.R, p.G, p.B = y, y, y
		} else {
			const saturation = 0.16
			p.R = y + (p.R-y)*saturation
			p.G = y + (p.G-y)*saturation
			p.B = y + (p.B-y)*saturation
		}
		out.Pix[i] = p
	}
	return out
}

func relativeContrast(a, b float64) float64 {
	hi, lo := math.Max(a, b), math.Min(a, b)
	return (hi + 0.05) / (lo + 0.05)
}

func inKeepout(x, y, margin float64) bool {
	return math.Hypot(x-CrosshairX, y-CrosshairY) < KeepoutRadius+margin
}
