package impostor

import (
	"fmt"
	"image"
	"math"
	"sync"
)

type RenderResult struct {
	Yaw, Pitch float64
	Near       *ShadedImage
	Far        *ShadedImage
	Diff       *image.NRGBA
	Stats      DiffStats
}

type Demo struct {
	Mesh     *Mesh
	Atlas    *Atlas
	Light    Lighting
	Width    int
	Height   int
	Distance float64

	mu    sync.Mutex
	cache map[string]*RenderResult
	order []string
}

func NewDemo(mesh *Mesh, atlas *Atlas, width, height int, distance float64) *Demo {
	return &Demo{
		Mesh:     mesh,
		Atlas:    atlas,
		Light:    DefaultLighting(),
		Width:    width,
		Height:   height,
		Distance: distance,
		cache:    make(map[string]*RenderResult),
	}
}

func normalizeView(yaw, pitch float64) (float64, float64) {
	yaw = math.Mod(yaw+180, 360)
	if yaw < 0 {
		yaw += 360
	}
	return yaw - 180, clamp(pitch, -18, 18)
}

func (d *Demo) Result(yaw, pitch float64) *RenderResult {
	yaw, pitch = normalizeView(yaw, pitch)
	key := fmt.Sprintf("%.2f/%.2f", yaw, pitch)
	d.mu.Lock()
	defer d.mu.Unlock()
	if r := d.cache[key]; r != nil {
		return r
	}
	if len(d.order) >= 16 {
		delete(d.cache, d.order[0])
		d.order = d.order[1:]
	}
	cam := OrbitCamera(yaw, pitch, d.Distance, d.Width, d.Height)
	near := ShadeGBuffer(RenderGBuffer(d.Mesh, cam, 2), cam, d.Light)
	far := d.Atlas.RenderProxy(cam, yaw, pitch, d.Light)
	diff, stats := DiffImages(near, far)
	r := &RenderResult{Yaw: yaw, Pitch: pitch, Near: near, Far: far, Diff: diff, Stats: stats}
	d.cache[key] = r
	d.order = append(d.order, key)
	return r
}

func (d *Demo) RenderAt(width, height int, yaw, pitch float64) *ShadedImage {
	yaw, pitch = normalizeView(yaw, pitch)
	cam := OrbitCamera(yaw, pitch, d.Distance, width, height)
	return d.Atlas.RenderProxy(cam, yaw, pitch, d.Light)
}
