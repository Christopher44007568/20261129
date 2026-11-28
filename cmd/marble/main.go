// 纯 Go 程序化大理石：不使用任何图形 SDK。
// 输出三张图：抛光板、带踢面的台阶、局部放大。
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"marble/internal/marble"
	"marble/internal/render"
)

const (
	W = 720
	H = 720
)

func main() {
	field := marble.New(20261129)
	outDir := "artifacts"

	must(renderSlab(field, filepath.Join(outDir, "slab.png")))
	must(renderStairs(field, filepath.Join(outDir, "stairs.png")))
	must(renderZoom(field, filepath.Join(outDir, "zoom.png")))
	must(renderContactSheet(outDir))

	fmt.Println("done: artifacts/slab.png, stairs.png, zoom.png, contact_sheet.png")
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// lights 所有视图共享，保证观感一致。
func lights() []render.Light {
	return []render.Light{
		// 两盏灯统一为中性白，避免某通道单独过曝截断产生紫/青边。
		{Dir: render.Norm(render.Vec3{X: -0.4, Y: 0.85, Z: -0.3}), Color: [3]float64{1, 1, 1}, Intensity: 0.9},
		{Dir: render.Norm(render.Vec3{X: 0.6, Y: 0.5, Z: 0.7}), Color: [3]float64{1, 1, 1}, Intensity: 0.22},
	}
}

// makeShader 把大理石材料场接到软件渲染器上。凹凸法线在材料切空间
// 计算，再用表面切线基变换到世界空间；颜色与凹凸来自同一次 Eval 路径。
// camPos 用于逐像素计算视线，让抛光高光随表面朝向变化。
func makeShader(f *marble.Field, camPos render.Vec3) render.Shader {
	const eps = 0.06
	const bumpScale = 0.55
	return func(worldPos, n, t, b render.Vec3, u, v float64) [3]float64 {
		s := f.Eval(u, v)
		tx, ty, tz := f.Normal(u, v, eps, bumpScale)
		// 切空间 -> 世界空间
		worldN := render.Norm(render.Add(
			render.Add(render.Scale(t, tx), render.Scale(b, ty)),
			render.Scale(n, tz),
		))
		view := render.Norm(render.Sub(camPos, worldPos))
		return render.Lit(worldN, view, s.Color, 90, lights())
	}
}

func renderSlab(f *marble.Field, path string) error {
	cam := render.Camera{
		Pos: render.Vec3{X: 1.6, Y: 2.4, Z: -3.4}, Target: render.Vec3{X: 0, Y: 0, Z: 0},
		Up: render.Vec3{X: 0, Y: 1, Z: 0}, FovY: 42 * math.Pi / 180,
	}
	r := render.New(W, H, cam)
	r.Clear([3]float64{0.07, 0.08, 0.10})
	mesh := render.BuildSlab(4.0, 4.0, 1, 1, 1.6)
	r.Draw(mesh, makeShader(f, cam.Pos))
	return encode(path, r.Image())
}

func renderStairs(f *marble.Field, path string) error {
	cam := render.Camera{
		Pos: render.Vec3{X: 2.2, Y: 2.1, Z: -4.6}, Target: render.Vec3{X: 0, Y: 0.55, Z: 1.2},
		Up: render.Vec3{X: 0, Y: 1, Z: 0}, FovY: 46 * math.Pi / 180,
	}
	r := render.New(W, H, cam)
	r.Clear([3]float64{0.07, 0.08, 0.10})
	mesh := render.BuildStairs(3.2, 0.9, 0.45, 4, 1.6)
	r.Draw(mesh, makeShader(f, cam.Pos))
	return encode(path, r.Image())
}

// renderZoom 直接对材料场做高分辨率正交采样，等效于放大镜：没有透视，
// 只展示颜色与凹凸在一小块连续区域内的细节。
func renderZoom(f *marble.Field, path string) error {
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	// 放大区域在抛光板材料空间内挑选：扫描候选窗口，选脉络占比与基底
	// 亮度都均衡的一块，保证同时包含白基底与清晰脉络。坐标与大板同源，
	// 只是采样更密，因此放大图与大板上的对应位置完全一致。
	const span = 1.1
	u0, v0 := pickZoomRegion(f, span)
	const eps = 0.004
	const bumpScale = 0.5
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			fx := float64(x) / float64(W)
			fy := float64(y) / float64(H)
			u := u0 + fx*span
			v := v0 + fy*span
			s := f.Eval(u, v)
			// 正视时视线沿 +z（切空间），凹凸直接用材料法线。
			nx, ny, nz := f.Normal(u, v, eps, bumpScale)
			col := render.Lit(
				render.Vec3{X: nx, Y: ny, Z: nz},
				render.Vec3{X: 0, Y: 0, Z: 1}, s.Color, 120, lights(),
			)
			col = render.Tone(col)
			img.SetRGBA(x, y, color.RGBA{
				R: clamp8(col[0]), G: clamp8(col[1]), B: clamp8(col[2]), A: 255,
			})
		}
	}
	return encode(path, img)
}

// pickZoomRegion 在中心区域的候选窗口中选出脉络占比最均衡的一块。
func pickZoomRegion(f *marble.Field, span float64) (float64, float64) {
	const grid = 9
	const probe = 24
	bestU, bestV, bestScore := 0.0, 0.0, math.Inf(1)
	for gy := 0; gy < grid; gy++ {
		for gx := 0; gx < grid; gx++ {
			ou := -1.6 + float64(gx)*(3.2-span)/float64(grid-1)
			ov := -1.6 + float64(gy)*(3.2-span)/float64(grid-1)
			var maskSum, lumSum float64
			for py := 0; py < probe; py++ {
				for px := 0; px < probe; px++ {
					u := ou + float64(px)/probe*span
					v := ov + float64(py)/probe*span
					s := f.Eval(u, v)
					maskSum += s.Mask
					lumSum += (s.Color[0] + s.Color[1] + s.Color[2]) / 3.0
				}
			}
			meanMask := maskSum / (probe * probe)
			meanLum := lumSum / (probe * probe)
			// 既要脉络稀疏清晰（占比约 10%），又要保证基底明亮，避免选到暗脉团。
			score := 2.0*math.Abs(meanMask-0.12) + 2.0*math.Max(0, 0.78-meanLum)
			if score < bestScore {
				bestScore, bestU, bestV = score, ou, ov
			}
		}
	}
	return bestU, bestV
}

// renderContactSheet 把三张图横向拼成一张总览，不引入额外文字依赖。
func renderContactSheet(outDir string) error {
	paths := []string{"slab.png", "stairs.png", "zoom.png"}
	imgs := make([]image.Image, 0, 3)
	for _, p := range paths {
		im, err := loadPNG(filepath.Join(outDir, p))
		if err != nil {
			return err
		}
		imgs = append(imgs, im)
	}
	pad, h := 16, H
	sheet := image.NewRGBA(image.Rect(0, 0, W*3+pad*4, h+pad*2))
	for i, im := range imgs {
		ox := pad + i*(W+pad)
		for y := 0; y < h; y++ {
			for x := 0; x < W; x++ {
				sheet.Set(ox+x, pad+y, im.At(x, y))
			}
		}
	}
	return encode(filepath.Join(outDir, "contact_sheet.png"), sheet)
}

func loadPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func encode(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func clamp8(x float64) uint8 {
	x = math.Max(0, math.Min(1, x))
	return uint8(x*255 + 0.5)
}
