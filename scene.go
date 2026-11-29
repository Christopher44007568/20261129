package main

import "math"

const (
	ImgW = 960
	ImgH = 640
)

// Pad extends every source view horizontally so that warped samples from
// off-frame content remain available (no border clamping artifacts).
// Must exceed max(|t|)*maxParallax*ImgW = 0.132*960 ~= 127 px.
const Pad = 144
const ExtW = ImgW + 2*Pad

// Layer is one depth plane of the light-field scene. Content is defined in
// world coordinates (camera t=0); at camera t it shifts by t*Parallax*ImgW.
type Layer struct {
	Name      string
	Parallax  float64
	DepthBase float64
	DepthTilt float64 // depth varies linearly across world X
}

var layers = []Layer{
	{Name: "BACK WALL", Parallax: 0.018, DepthBase: 0.96, DepthTilt: 0},
	{Name: "GLASS A", Parallax: 0.072, DepthBase: 0.50, DepthTilt: 0.34},
	{Name: "GLASS B", Parallax: 0.096, DepthBase: 0.50, DepthTilt: -0.34},
	{Name: "GLOSSY NEAR", Parallax: 0.132, DepthBase: 0.055, DepthTilt: 0},
}

// DepthAt returns the layer depth at a screen pixel for a given camera.
// Because tilt is defined in world space, the screen-space depth order of
// crossing layers depends on the camera position and must be rebuilt per
// camera and per pixel.
func (l *Layer) DepthAt(screenX, camT float64) float64 {
	worldX := screenX - camT*l.Parallax*ImgW
	return l.DepthBase + l.DepthTilt*(worldX/ImgW-0.5)
}

func (l *Layer) DepthMinMax() (float64, float64) {
	a := l.DepthBase - math.Abs(l.DepthTilt)/2
	b := l.DepthBase + math.Abs(l.DepthTilt)/2
	return a, b
}

// hash01 is a deterministic pseudo-random in [0,1).
func hash01(i int, salt float64) float64 {
	v := math.Sin(float64(i)*12.9898+salt*78.233) * 43758.5453
	return v - math.Floor(v)
}

// RenderLayer draws one layer (premultiplied RGBA) as seen from camera t.
// The image is Pad pixels wider on both sides; screen column x maps to
// extended column x+Pad.
func RenderLayer(li int, t float64) *FImage {
	im := NewFImage(ExtW, ImgH)
	shift := t*layers[li].Parallax*ImgW + Pad
	switch li {
	case 0:
		renderBackWall(im, shift)
	case 1:
		renderGlassA(im, shift)
	case 2:
		renderGlassB(im, shift)
	case 3:
		renderGlossyNear(im, shift)
	}
	return im
}

func renderBackWall(im *FImage, s float64) {
	for y := 0; y < im.H; y++ {
		fy := float64(y) / float64(im.H-1)
		r := 0.045 + 0.035*(1-fy)
		g := 0.105 + 0.055*(1-fy)
		b := 0.125 + 0.065*(1-fy)
		for x := 0; x < im.W; x++ {
			sx := float64(x) - Pad
			// subtle vignette
			dx := (sx/ImgW - 0.5) * 2
			dy := (float64(y)/ImgH - 0.5) * 2
			vig := 1 - 0.25*(dx*dx+dy*dy)*0.5
			im.Over(x, y, r*vig, g*vig, b*vig, 1)
		}
	}
	// grid lines (world anchored, shift with layer)
	for gx := math.Mod(s, 80); gx < ExtW; gx += 80 {
		x := int(math.Round(gx))
		for y := 0; y < im.H; y++ {
			im.BlendStraight(x, y, 0.45, 0.72, 0.78, 0.10)
		}
	}
	for gy := 0.0; gy < ImgH; gy += 80 {
		y := int(math.Round(gy))
		for x := 0; x < im.W; x++ {
			im.BlendStraight(x, y, 0.45, 0.72, 0.78, 0.08)
		}
	}
	// accent horizontal line
	for x := 0; x < im.W; x++ {
		im.BlendStraight(x, 420, 0.5, 0.8, 0.85, 0.16)
	}
	// scattered dots
	for i := 0; i < 130; i++ {
		dx := hash01(i, 1.7)*ImgW*1.6 + s
		dx = math.Mod(dx, ExtW+40) - 20
		dy := hash01(i, 9.2) * ImgH
		sz := 1.5 + 2.5*hash01(i, 4.4)
		a := 0.15 + 0.25*hash01(i, 7.7)
		cov := circleCov(0, 0, sz)
		_ = cov
		for oy := -3; oy <= 3; oy++ {
			for ox := -3; ox <= 3; ox++ {
				c := circleCov(float64(ox)-math.Mod(dx, 1), float64(oy)-math.Mod(dy, 1), sz)
				if c > 0 {
					im.BlendStraight(int(dx)+ox, int(dy)+oy, 0.7, 0.88, 0.92, a*c)
				}
			}
		}
	}
}

func renderGlassA(im *FImage, s float64) {
	// large translucent rounded panel
	x0, y0, x1, y1 := 60+s, 70.0, 900+s, 590.0
	rad := 48.0
	for y := int(y0) - 4; y <= int(y1)+4; y++ {
		for x := int(x0) - 4; x <= int(x1)+4; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			cov := roundedRectCov(px, py, x0, y0, x1, y1, rad)
			if cov <= 0 {
				continue
			}
			// faint vertical stripes inside the glass
			stripe := 0.5 + 0.5*math.Sin((px-s)*math.Pi/12)
			fill := 0.085 + 0.045*stripe
			im.BlendStraight(x, y, 0.55, 0.85, 0.88, fill*cov)
			// border
			inner := roundedRectCov(px, py, x0+3, y0+3, x1-3, y1-3, rad-3)
			bord := clamp01(cov - inner)
			if bord > 0 {
				im.BlendStraight(x, y, 0.62, 0.95, 0.96, 0.5*bord)
			}
		}
	}
	// translucent circle behind the sphere
	cx, cy, r := 480+s, 330.0, 165.0
	for y := int(cy - r - 4); y <= int(cy+r+4); y++ {
		for x := int(cx - r - 4); x <= int(cx+r+4); x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			cov := circleCov(px-cx, py-cy, r)
			if cov <= 0 {
				continue
			}
			im.BlendStraight(x, y, 0.75, 0.86, 0.9, 0.07*cov)
			bord := clamp01(cov - circleCov(px-cx, py-cy, r-3))
			if bord > 0 {
				im.BlendStraight(x, y, 0.82, 0.92, 0.97, 0.45*bord)
			}
		}
	}
}

func renderGlassB(im *FImage, s float64) {
	cx, cy, r := 700+s, 200.0, 150.0
	// warm glow around the disc
	for y := int(cy - r - 60); y <= int(cy+r+60); y++ {
		for x := int(cx - r - 60); x <= int(cx+r+60); x++ {
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			if d > r && d < r+60 {
				a := 0.22 * (1 - (d-r)/60)
				im.BlendStraight(x, y, 1.0, 0.55, 0.28, a*a)
			}
		}
	}
	// glowing disc with horizontal bands
	for y := int(cy - r - 2); y <= int(cy+r+2); y++ {
		for x := int(cx - r - 2); x <= int(cx+r+2); x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			cov := circleCov(px-cx, py-cy, r)
			if cov <= 0 {
				continue
			}
			d := math.Hypot(px-cx, py-cy) / r
			cr := 1.00 - 0.10*d
			cg := 0.82 - 0.38*d*d
			cb := 0.50 - 0.26*d*d
			band := 0.92 + 0.08*math.Sin(py*0.32)
			im.BlendStraight(x, y, cr*band, cg*band, cb*band, 0.95*cov)
		}
	}
	// sparkles on the disc
	for i := 0; i < 46; i++ {
		ang := hash01(i, 2.9) * 2 * math.Pi
		rad := r * 0.92 * math.Sqrt(hash01(i, 5.1))
		px := cx + math.Cos(ang)*rad
		py := cy + math.Sin(ang)*rad
		sz := 1.0 + 2.0*hash01(i, 8.8)
		for oy := -3; oy <= 3; oy++ {
			for ox := -3; ox <= 3; ox++ {
				c := circleCov(float64(ox)-math.Mod(px, 1), float64(oy)-math.Mod(py, 1), sz)
				if c > 0 {
					im.BlendStraight(int(px)+ox, int(py)+oy, 1.0, 0.95, 0.8, 0.5*c)
				}
			}
		}
	}
	// orbit ring around the disc
	rr := 195.0
	for y := int(cy - rr - 4); y <= int(cy+rr+4); y++ {
		for x := int(cx - rr - 4); x <= int(cx+rr+4); x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			outer := circleCov(px-cx, py-cy, rr+1.5)
			inner := circleCov(px-cx, py-cy, rr-1.5)
			bord := clamp01(outer - inner)
			if bord > 0 {
				im.BlendStraight(x, y, 1.0, 0.72, 0.42, 0.42*bord)
			}
		}
	}
}

// specMask records specular highlight intensity at camera t=0 (for metrics).
var specMask []float64

func renderGlossyNear(im *FImage, s float64) {
	capsule := func(cx, y0, y1, w float64, cr, cg, cb float64) {
		rad := w / 2
		for y := int(y0) - 3; y <= int(y1)+3; y++ {
			for x := int(cx-w) - 3; x <= int(cx+w)+3; x++ {
				px, py := float64(x)+0.5, float64(y)+0.5
				cov := roundedRectCov(px, py, cx-w/2, y0, cx+w/2, y1, rad)
				if cov <= 0 {
					continue
				}
				u := (px - (cx - w/2)) / w // 0..1 across
				v := (py - y0) / (y1 - y0)
				shade := 0.55 + 0.45*math.Sin(u*math.Pi)
				hl := math.Exp(-math.Pow((u-0.3)/0.10, 2)) * 0.9
				vsh := 1 - 0.25*v
				r := (cr*shade + hl) * vsh
				g := (cg*shade + hl) * vsh
				b := (cb*shade + hl) * vsh
				im.BlendStraight(x, y, r, g, b, 0.97*cov)
			}
		}
	}
	capsule(90+s, 110, 530, 56, 0.16, 0.72, 0.68)
	capsule(870+s, 110, 530, 56, 0.80, 0.26, 0.24)

	// glossy sphere
	cx, cy, r := 480+s, 330.0, 175.0
	lx, ly, lz := -0.473, -0.52, 0.71 // light direction
	hx, hy, hz := lx, ly, lz+1
	hn := math.Sqrt(hx*hx + hy*hy + hz*hz)
	hx, hy, hz = hx/hn, hy/hn, hz/hn
	recordSpec := math.Abs(s-Pad) < 1e-9 // camera t=0
	if recordSpec {
		specMask = make([]float64, ImgW*ImgH)
	}
	for y := int(cy - r - 2); y <= int(cy+r+2); y++ {
		for x := int(cx - r - 2); x <= int(cx+r+2); x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			cov := circleCov(px-cx, py-cy, r)
			if cov <= 0 {
				continue
			}
			nx := (px - cx) / r
			ny := (py - cy) / r
			nz2 := 1 - nx*nx - ny*ny
			if nz2 < 0 {
				nz2 = 0
			}
			nz := math.Sqrt(nz2)
			diff := math.Max(0, nx*lx+ny*ly+nz*lz)
			ndh := math.Max(0, nx*hx+ny*hy+nz*hz)
			spec := math.Pow(ndh, 90) * 1.35
			rim := math.Pow(1-nz, 2.5) * 0.35
			base := 0.22 + 0.85*diff
			rr := 0.75*base + spec + rim*0.4
			gg := 0.16*base + spec*0.98 + rim*0.7
			bb := 0.20*base + spec*0.95 + rim*0.75
			im.BlendStraight(x, y, rr, gg, bb, cov)
			if recordSpec {
				sx := x - Pad
				if sx >= 0 && sx < ImgW {
					specMask[y*ImgW+sx] = spec
				}
			}
		}
	}
}
