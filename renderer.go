package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

const (
	DefaultWidth  = 560
	DefaultHeight = 400
)

type RenderSpec struct {
	Shot   Shot
	Title  string
	Border color.RGBA
}

type Renderer struct {
	Width, Height int
	Supersample   int
}

func NewRenderer(width, height, supersample int) Renderer {
	return Renderer{Width: width, Height: height, Supersample: max(1, supersample)}
}

func deg(v float64) float64 {
	return v * math.Pi / 180
}

// ScreenAtFrame gives the screen a small, deterministic physical sway. The
// playback snapshot stores this value, so pausing freezes geometry as well as
// the video texture.
func ScreenAtFrame(frame int) Screen {
	t := float64(frame) * 0.11
	yaw := deg(8.0 + 1.7*math.Sin(t))
	pitch := deg(-3.0 + 1.0*math.Cos(t*0.83))
	roll := deg(-1.6 + 0.7*math.Sin(t*0.61))
	rot := rotationYXZ(yaw, pitch, roll)
	center := Vec3{
		X: 0.05 * math.Sin(t*0.72),
		Y: 0.035 * math.Cos(t*0.57),
		Z: 0,
	}
	return Screen{
		Center: center,
		Right:  apply3(rot, Vec3{X: 1}),
		Up:     apply3(rot, Vec3{Y: 1}),
		HalfW:  1.75,
		HalfH:  1.3125,
	}
}

func FrontCamera() Camera {
	return Camera{
		Eye:    Vec3{X: 0, Y: 0.10, Z: 5.65},
		Target: Vec3{X: 0, Y: 0, Z: 0},
		Up:     Vec3{X: 0, Y: 1, Z: 0},
		FOVY:   deg(42),
	}
}

func ObliqueCamera() Camera {
	return Camera{
		Eye:    Vec3{X: 3.55, Y: 1.35, Z: 4.05},
		Target: Vec3{X: -0.15, Y: -0.02, Z: 0},
		Up:     Vec3{X: 0, Y: 1, Z: 0},
		FOVY:   deg(42),
	}
}

func PauseCamera() Camera {
	return Camera{
		Eye:    Vec3{X: 0.52, Y: 0.34, Z: 5.55},
		Target: Vec3{X: 0, Y: 0, Z: 0},
		Up:     Vec3{X: 0, Y: 1, Z: 0},
		FOVY:   deg(42),
	}
}

func projectedCorners(shot Shot, projector Projector) ([4]Vec2, bool) {
	uv := [4]Vec2{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
	var q [4]Vec2
	for i, p := range uv {
		v := shot.Screen.Corner(p.X, p.Y)
		screen, _, ok := projector.Project(v)
		if !ok {
			return q, false
		}
		q[i] = screen
	}
	return q, true
}

func (r Renderer) Render(spec RenderSpec) *image.RGBA {
	ss := r.Supersample
	iw, ih := r.Width*ss, r.Height*ss
	c := NewCanvas(iw, ih)
	c.DrawBackdrop()
	c.DrawGrid(40*ss, color.RGBA{78, 96, 145, 42}, color.RGBA{88, 108, 160, 70})

	status := "PLAYING"
	if spec.Shot.Paused {
		status = "PAUSED"
	}
	header := fmt.Sprintf("%s   FRAME %02d   %s", spec.Title, spec.Shot.Frame, status)
	textScale := 2 * ss
	panelX, panelY := 9*ss, 11*ss
	panelW := textWidth(header, textScale) + 14*ss
	panelH := textHeight(textScale) + 7*ss
	c.FillRect(panelX, panelY, panelW, panelH, color.RGBA{1, 2, 5, 176})
	c.FillRect(panelX, panelY, 2*ss, panelH, color.RGBA{spec.Border.R, spec.Border.G, spec.Border.B, 225})
	c.DrawTextShadow(panelX+6*ss, panelY+4*ss, header, textScale, color.RGBA{239, 240, 226, 255})

	projector := NewProjector(spec.Shot.Camera, iw, ih)
	quad, ok := projectedCorners(spec.Shot, projector)
	if ok {
		r.drawScreen(c, spec.Shot, quad, spec.Border)
	}
	return c.Downsample(ss)
}

func (r Renderer) drawScreen(c *Canvas, shot Shot, quad [4]Vec2, border color.RGBA) {
	ss := r.Supersample
	shadow := [4]Vec2{}
	for i, p := range quad {
		shadow[i] = p.Add(Vec2{X: 9 * float64(ss), Y: 12 * float64(ss)})
	}
	c.FillConvexQuad(shadow, color.RGBA{0, 0, 0, 92})
	c.FillConvexQuad(quad, color.RGBA{2, 4, 8, 255})

	unit := [4]Vec2{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
	h, ok := Homography(unit, quad)
	if !ok {
		return
	}
	inv, ok := invert3(h)
	if !ok {
		return
	}

	frame := shot.Texture
	if frame == nil {
		return
	}
	x0, y0, x1, y1 := quadBounds(quad)
	x0, y0 = max(0, x0), max(0, y0)
	x1, y1 = min(c.W-1, x1), min(c.H-1, y1)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			p := Vec2{X: float64(x) + 0.5, Y: float64(y) + 0.5}
			if !pointInConvexQuad(quad, p) {
				continue
			}
			uv, valid := MapHomography(inv, p)
			if !valid || uv.X < 0 || uv.X > 1 || uv.Y < 0 || uv.Y > 1 {
				continue
			}
			c.Set(x, y, frame.Sample(uv.X, uv.Y))
		}
	}

	glow := border
	glow.A = 42
	c.StrokeQuad(quad, 18*float64(ss), glow)
	c.StrokeQuad(quad, 5*float64(ss), border)
	inner := color.RGBA{255, 255, 240, 34}
	c.StrokeQuad(quad, 7*float64(ss), inner)
}
