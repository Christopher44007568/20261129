package main

import (
	"fmt"
	"image/color"
	"math"
)

func renderSyntheticFrame(w, h, index, fps int) *Frame {
	f := newFrame(w, h)
	t := float64(index)
	baseHue := 0.28 + (t-4)*0.055
	band1 := 0.08 + math.Mod(t*0.071, 0.84)
	band2 := 1 - math.Mod(t*0.043+0.19, 0.88)
	ballX := 0.5 + 0.33*math.Sin(t*0.41)
	ballY := 0.52 + 0.20*math.Sin(t*0.67+1.1)
	ballR := 0.083 * float64(h)
	scanY := math.Mod(t*0.037+0.21, 1)

	for y := 0; y < h; y++ {
		ny := float64(y) / float64(h-1)
		for x := 0; x < w; x++ {
			nx := float64(x) / float64(w-1)
			hue := baseHue + 0.17*nx + 0.025*math.Sin(ny*4.5+t*0.17)
			sat := 0.60 + 0.24*nx
			val := (0.36 + 0.54*(0.3+0.7*nx)) * (0.86 + 0.14*(1-ny))
			c := hsv(hue, sat, val)

			// Two bands move independently with the frame index. They make
			// temporal discontinuities obvious without any temporal blending.
			p1 := 1 - smoothstep(0.025, 0.075, math.Abs(nx-band1))
			p2 := 1 - smoothstep(0.018, 0.066, math.Abs(nx-band2))
			c = mixColor(c, hsv(baseHue+0.49, 0.88, 0.68), p1*0.74)
			c = mixColor(c, hsv(baseHue+0.31, 0.78, 0.60), p2*0.58)

			if math.Abs(ny-scanY) < 0.004 {
				c = mixColor(c, color.RGBA{230, 255, 225, 255}, 0.16)
			}

			dx := (nx - (ballX + 0.012)) * float64(w)
			dy := (ny - (ballY + 0.020)) * float64(h)
			if (dx*dx)/(ballR*ballR*1.3)+(dy*dy)/(ballR*ballR*0.30) < 1 {
				c = mixColor(c, color.RGBA{2, 4, 8, 255}, 0.24)
			}

			dx = (nx - ballX) * float64(w)
			dy = (ny - ballY) * float64(h)
			d := math.Hypot(dx, dy)
			if d < ballR+1.5 {
				coverage := 1 - smoothstep(ballR-1.2, ballR+1.2, d)
				shade := 0.78 + 0.22*(1-math.Min(1, d/ballR))
				orb := color.RGBA{
					R: uint8(255 * shade),
					G: uint8(232 * shade),
					B: uint8(125 * shade),
					A: 255,
				}
				c = mixColor(c, orb, coverage)
				hiX := ballX*float64(w) - 0.24*ballR
				hiY := ballY*float64(h) - 0.24*ballR
				hd := math.Hypot(float64(x)-hiX, float64(y)-hiY)
				if hd < 0.28*ballR {
					c = mixColor(c, color.RGBA{255, 250, 205, 255}, 0.45)
				}
			}

			edge := math.Max(smoothstep(0.032, 0.0, nx), smoothstep(0.968, 1.0, nx))
			c = mixColor(c, hsv(baseHue+0.5, 0.82, 0.58), edge*0.48)
			f.Set(x, y, c)
		}
	}

	label := fmt.Sprintf("F%03d", index)
	timecode := fmt.Sprintf("%02d:%02d", index/fps, index%fps)
	f.DrawTextShadow(18, 16, label, 4, color.RGBA{244, 245, 229, 255})
	f.DrawTextShadow(18, h-44, timecode, 3, color.RGBA{232, 240, 225, 255})
	fpsText := fmt.Sprintf("%d FPS", fps)
	f.DrawText(w-textWidth(fpsText, 2)-15, 18, fpsText, 2, color.RGBA{235, 240, 225, 150})

	// Eight low-profile bars encode the frame index. They are part of the
	// source signal, not an animation overlay, so a pause freezes them too.
	x0 := w - 18 - 8*12
	for bit := 0; bit < 8; bit++ {
		on := index&(1<<(7-bit)) != 0
		col := color.RGBA{225, 235, 215, 55}
		if on {
			col.A = 155
		}
		for y := h - 27; y < h-19; y++ {
			for x := x0 + bit*12; x < x0+bit*12+7; x++ {
				f.Blend(x, y, col)
			}
		}
	}
	return f
}

type Shot struct {
	Frame   int
	Texture *Frame
	Camera  Camera
	Screen  Screen
	Paused  bool
}

type Playback struct {
	clip      *Clip
	now       float64
	paused    bool
	hasFrozen bool
	frozen    Shot
}

func NewPlayback(clip *Clip) *Playback {
	return &Playback{clip: clip}
}

func (p *Playback) Advance(seconds float64) {
	if seconds <= 0 {
		return
	}
	p.now += seconds
}

func (p *Playback) SeekFrame(index int) {
	index = p.clip.clampFrame(index)
	p.now = (float64(index) + 0.5) / float64(p.clip.FPS)
}

func (p *Playback) CurrentFrame() int {
	return p.clip.FrameAt(p.now)
}

// Resolve captures the frame, camera and screen for a render. Once paused,
// the whole shot is immutable: playback ticks and camera cuts cannot change
// either the sampled frame or the projected geometry.
func (p *Playback) Resolve(camera Camera, screen Screen) Shot {
	if p.paused && p.hasFrozen {
		return p.frozen
	}
	index := p.CurrentFrame()
	return Shot{
		Frame:   index,
		Texture: p.clip.Frame(index),
		Camera:  camera,
		Screen:  screen,
		Paused:  p.paused,
	}
}

func (p *Playback) Pause(camera Camera, screen Screen) Shot {
	if !p.paused || !p.hasFrozen {
		index := p.CurrentFrame()
		p.frozen = Shot{
			Frame:   index,
			Texture: p.clip.Frame(index),
			Camera:  camera,
			Screen:  screen,
			Paused:  true,
		}
		p.paused = true
		p.hasFrozen = true
	}
	return p.frozen
}

func (p *Playback) Resume() {
	p.paused = false
	p.hasFrozen = false
}
