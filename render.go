package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"sort"
)

type Camera struct {
	Eye    Vec3
	Target Vec3
	Up     Vec3
	FovY   float64 // radians
	Width  int
	Height int
}

// FrameCamera builds a camera that frames all given points.
func FrameCamera(pts []Vec3, w, h int) Camera {
	c := Vec3{}
	for _, p := range pts {
		c = c.Add(p)
	}
	if len(pts) > 0 {
		c = c.Scale(1 / float64(len(pts)))
	}
	maxR := 1e-3
	for _, p := range pts {
		if d := p.Sub(c).Len(); d > maxR {
			maxR = d
		}
	}
	fov := 50 * math.Pi / 180
	dist := maxR/math.Tan(fov/2)*1.4 + maxR
	dir := Vec3{0.8, 0.55, 1}.Norm()
	return Camera{
		Eye:    c.Add(dir.Scale(dist)),
		Target: c,
		Up:     Vec3{0, 1, 0},
		FovY:   fov,
		Width:  w,
		Height: h,
	}
}

// Project maps a world point to screen pixel coordinates and depth.
func (c Camera) Project(p Vec3) (x, y, depth float64) {
	fwd := c.Target.Sub(c.Eye).Norm()
	right := fwd.Cross(c.Up).Norm()
	up := right.Cross(fwd)
	d := p.Sub(c.Eye)
	cx, cy, cz := d.Dot(right), d.Dot(up), d.Dot(fwd)
	if cz < 1e-6 {
		cz = 1e-6
	}
	f := 1 / math.Tan(c.FovY/2)
	aspect := float64(c.Width) / float64(c.Height)
	ndcX := f * cx / (aspect * cz)
	ndcY := f * cy / cz
	x = (ndcX + 1) * 0.5 * float64(c.Width)
	y = (1 - ndcY) * 0.5 * float64(c.Height)
	return x, y, cz
}

type renderOptions struct {
	Highlight   map[int]bool // defective vertices to mark
	Bones       []Mat4       // optional bone origins to draw
	BoneParents []int
}

// Render draws the skinned mesh with flat shading into a PNG file.
func Render(m *Model, skinned []Vec3, cam Camera, opt renderOptions, path string) error {
	img := image.NewRGBA(image.Rect(0, 0, cam.Width, cam.Height))
	fill(img, color.RGBA{24, 26, 32, 255})

	type tri struct {
		i     int
		depth float64
	}
	tris := make([]tri, len(m.Faces))
	sx := make([]float64, len(skinned))
	sy := make([]float64, len(skinned))
	sd := make([]float64, len(skinned))
	for i, p := range skinned {
		sx[i], sy[i], sd[i] = cam.Project(p)
	}
	for i, f := range m.Faces {
		tris[i] = tri{i, (sd[f[0]] + sd[f[1]] + sd[f[2]]) / 3}
	}
	sort.Slice(tris, func(a, b int) bool { return tris[a].depth > tris[b].depth })

	light := Vec3{0.5, 0.8, 0.6}.Norm()
	for _, t := range tris {
		f := m.Faces[t.i]
		n := skinned[f[1]].Sub(skinned[f[0]]).Cross(skinned[f[2]].Sub(skinned[f[0]])).Norm()
		lum := math.Abs(n.Dot(light))
		shade := 0.25 + 0.75*lum
		col := color.RGBA{
			uint8(90 * shade), uint8(150 * shade), uint8(220 * shade), 255,
		}
		rasterTri(img, sx[f[0]], sy[f[0]], sx[f[1]], sy[f[1]], sx[f[2]], sy[f[2]], col)
	}

	// Skeleton overlay.
	for i, g := range opt.Bones {
		if i < len(opt.BoneParents) && opt.BoneParents[i] >= 0 {
			a := Vec3{g[3], g[7], g[11]}
			b := Vec3{opt.Bones[opt.BoneParents[i]][3], opt.Bones[opt.BoneParents[i]][7], opt.Bones[opt.BoneParents[i]][11]}
			ax, ay, _ := cam.Project(a)
			bx, by, _ := cam.Project(b)
			drawLine(img, int(ax), int(ay), int(bx), int(by), color.RGBA{240, 200, 60, 255})
		}
	}

	// Defective vertex markers on top.
	for vi := range opt.Highlight {
		if vi < 0 || vi >= len(skinned) {
			continue
		}
		x, y, _ := cam.Project(skinned[vi])
		drawDot(img, int(x), int(y), 4, color.RGBA{255, 40, 40, 255})
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func fill(img *image.RGBA, c color.RGBA) {
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
}

func setPx(img *image.RGBA, x, y int, c color.RGBA) {
	if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
		return
	}
	img.SetRGBA(x, y, c)
}

func rasterTri(img *image.RGBA, x0, y0, x1, y1, x2, y2 float64, c color.RGBA) {
	minX := int(math.Max(0, math.Floor(min3(x0, x1, x2))))
	maxX := int(math.Min(float64(img.Bounds().Dx()-1), math.Ceil(max3(x0, x1, x2))))
	minY := int(math.Max(0, math.Floor(min3(y0, y1, y2))))
	maxY := int(math.Min(float64(img.Bounds().Dy()-1), math.Ceil(max3(y0, y1, y2))))
	d := (y1-y2)*(x0-x2) + (x2-x1)*(y0-y2)
	if math.Abs(d) < 1e-12 {
		return
	}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			w0 := ((y1-y2)*(px-x2) + (x2-x1)*(py-y2)) / d
			w1 := ((y2-y0)*(px-x2) + (x0-x2)*(py-y2)) / d
			w2 := 1 - w0 - w1
			if w0 >= 0 && w1 >= 0 && w2 >= 0 {
				setPx(img, x, y, c)
			}
		}
	}
}

func drawLine(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	dx := abs(x1 - x0)
	dy := -abs(y1 - y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		setPx(img, x0, y0, c)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func drawDot(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r {
				setPx(img, cx+x, cy+y, c)
			}
		}
	}
}

func min3(a, b, c float64) float64 { return math.Min(a, math.Min(b, c)) }
func max3(a, b, c float64) float64 { return math.Max(a, math.Max(b, c)) }
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
