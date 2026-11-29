package main

type Pixel struct {
	Hit     bool
	Point   Vec3
	Normal  Vec3
	Tangent Vec3
	ViewN   Vec3
	Depth   float64
	Tone    float64
	Obj     int
	Face    int
	Mat     Material
}

type Framebuffer struct {
	W, H int
	Pix  []Pixel
	RGB  []byte // flat-shaded base color, 3 bytes per pixel
}

func newFramebuffer(w, h int) *Framebuffer {
	return &Framebuffer{
		W:   w,
		H:   h,
		Pix: make([]Pixel, w*h),
		RGB: make([]byte, w*h*3),
	}
}

func (f *Framebuffer) idx(x, y int) int { return y*f.W + x }

// renderGBuffer traces one ray per pixel and stores surface attributes plus
// a Lambertian tone. Edges are recoverable later from Obj/Face/Mat changes.
func renderGBuffer(fb *Framebuffer, cam Camera, sc *Scene) {
	aspect := float64(fb.W) / float64(fb.H)
	for y := 0; y < fb.H; y++ {
		for x := 0; x < fb.W; x++ {
			ndcX := (2*(float64(x)+0.5)/float64(fb.W) - 1) * aspect
			ndcY := 1 - 2*(float64(y)+0.5)/float64(fb.H)
			ray := cam.RayFor(ndcX, ndcY)
			i := fb.idx(x, y)
			hit, ok := trace(ray, sc.Prims)
			if !ok {
				fb.RGB[i*3+0] = skyR
				fb.RGB[i*3+1] = skyG
				fb.RGB[i*3+2] = skyB
				continue
			}
			viewN := hit.Normal.Sub(ray.Dir.Scale(hit.Normal.Dot(ray.Dir)))
			if viewN.Len2() < 1e-10 {
				viewN = cam.Up
			}
			viewN = viewN.Normalize()
			diff := clampf(hit.Normal.Dot(sc.Light), 0, 1)
			tone := clampf(0.32+0.68*diff, 0, 1)
			fb.Pix[i] = Pixel{
				Hit:     true,
				Point:   hit.Point,
				Normal:  hit.Normal,
				Tangent: hit.Tangent,
				ViewN:   viewN,
				Depth:   hit.T,
				Tone:    tone,
				Obj:     hit.ObjID,
				Face:    hit.FaceID,
				Mat:     hit.Mat,
			}
			base := materialBase(hit.Mat)
			shade := 0.55 + 0.45*tone
			fb.RGB[i*3+0] = clampByte(float64(base[0]) * shade)
			fb.RGB[i*3+1] = clampByte(float64(base[1]) * shade)
			fb.RGB[i*3+2] = clampByte(float64(base[2]) * shade)
		}
	}
}

func clampByte(v float64) byte {
	if v < 0 {
		v = 0
	}
	if v > 255 {
		v = 255
	}
	return byte(v + 0.5)
}
