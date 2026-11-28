package main

import (
	"fmt"
	"image/color"
	"math/rand"
	"os"
	"path/filepath"
)

const (
	imgW, imgH = 960, 540
	fovY       = 55.0
	// Screen-size LOD thresholds: tree height in pixels.
	lodHi   = 260.0 // above: full near mesh
	lodLo   = 130.0 // below: pure impostor; between: cross-fade
	nFrames = 4
)

var outDir = "out"

type frameStats struct{ near, impostor, shadow int }

func (s frameStats) total() int { return s.near + s.impostor + s.shadow }

func main() {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}
	rng := rand.New(rand.NewSource(7))

	// Forest: deterministic scatter, path along -z kept clear.
	var trees []*Tree
	for len(trees) < 26 {
		x := (rng.Float64()*2 - 1) * 20
		z := -10 - rng.Float64()*85
		if x > -2.5 && x < 2.5 && z > -50 {
			continue
		}
		h := 4.5 + rng.Float64()*3.5
		trees = append(trees, GenTree(V3{x, 0, z}, h, rng))
	}

	labels := []string{"total", "near mesh", "impostor", "shadow"}
	var tot, near, imp, sh []float64

	for f := 0; f < nFrames; f++ {
		eye := V3{0, 2.4, 6 - float64(f)*14}
		cam := NewCamera(eye, Add(eye, V3{0, -0.06, -10}), fovY, imgW, imgH)
		ren := NewRenderer(cam,
			[3]float64{0.45, 0.65, 0.9}, [3]float64{0.8, 0.87, 0.95})
		st := frameStats{}

		addGround(ren)
		st.shadow += 2

		for _, t := range trees {
			z := cam.Depth(t.Base)
			if z < 0.5 {
				continue
			}
			hpx := cam.F * t.Height / z // projected screen height
			switch {
			case hpx >= lodHi:
				for _, tri := range t.Mesh {
					ren.Add(tri)
				}
				st.near += len(t.Mesh)
				st.shadow += addShadow(ren, t, true)
			case hpx <= lodLo:
				for _, tri := range t.ImpostorTris(cam, 1) {
					ren.Add(tri)
				}
				st.impostor += 2
				st.shadow += addShadow(ren, t, false)
			default:
				// Cross-fade band: impostor fully opaque underneath,
				// near mesh fades in on top, so coverage sums to 1.
				a := smoothstep((hpx - lodLo) / (lodHi - lodLo))
				for _, tri := range t.ImpostorTris(cam, 1) {
					ren.Add(tri)
				}
				st.impostor += 2
				for _, tri := range t.Mesh {
					tri.Alpha = a
					ren.Add(tri)
				}
				st.near += len(t.Mesh)
				st.shadow += addShadow(ren, t, true)
			}
		}

		ren.Render()
		savePNG(filepath.Join(outDir, fmt.Sprintf("frame%d.png", f)), ren.Img)
		savePNG(filepath.Join(outDir, fmt.Sprintf("mask%d.png", f)), ren.MaskImage())
		tot = append(tot, float64(st.total()))
		near = append(near, float64(st.near))
		imp = append(imp, float64(st.impostor))
		sh = append(sh, float64(st.shadow))
		fmt.Printf("frame %d: total=%d near=%d impostor=%d shadow=%d\n",
			f, st.total(), st.near, st.impostor, st.shadow)
	}

	err := PlotSeries(filepath.Join(outDir, "tricurve.png"),
		"triangles per frame", labels,
		[][]float64{tot, near, imp, sh},
		[]color.RGBA{
			{30, 30, 30, 255},
			{34, 120, 200, 255},
			{220, 120, 30, 255},
			{90, 170, 60, 255},
		}, 800, 400)
	if err != nil {
		panic(err)
	}
	fmt.Println("wrote out/frame{0..3}.png, out/mask{0..3}.png, out/tricurve.png")
}
