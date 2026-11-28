package main

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
)

var (
	colBackground = color.RGBA{18, 20, 26, 255}
	colNormal     = color.RGBA{200, 205, 215, 255}
	colHelper     = color.RGBA{80, 110, 170, 255}
	colOutlier    = color.RGBA{235, 60, 60, 255}
	colEmpty      = color.RGBA{245, 160, 40, 255}
	colAbnormal   = color.RGBA{235, 60, 60, 255}
	colFrame      = color.RGBA{70, 200, 110, 255}
)

const (
	imgW, imgH = 960, 720
	fovY       = 40.0
	margin     = 1.15
)

var viewDir = Vec3{1, 0.75, 1}

func printReport(rep *SceneReport) {
	fmt.Println("== Scene diagnostics ==")
	for _, or := range rep.Objects {
		o := or.Object
		switch {
		case or.Empty:
			fmt.Printf("[EMPTY]    %-16s no vertices (pivot %v)\n", o.Name, o.Position)
		case or.Helper:
			fmt.Printf("[HELPER]   %-16s %d vertices, ignored by framing\n", o.Name, len(o.Vertices))
		default:
			fmt.Printf("[OBJECT]   %-16s %d vertices", o.Name, len(o.Vertices))
			if len(or.Outliers) > 0 {
				fmt.Printf(", %d outlier vertex(es)", len(or.Outliers))
			}
			if or.AbnormalBBox {
				fmt.Printf(", ABNORMAL bbox (diag %.1f)", or.RawMin.Dist(or.RawMax))
			}
			fmt.Println()
		}
	}
	fmt.Printf("naive  bbox: %v .. %v (diag %.2f)\n",
		rep.NaiveMin, rep.NaiveMax, rep.NaiveMin.Dist(rep.NaiveMax))
	fmt.Printf("framing bbox: %v .. %v (diag %.2f)\n",
		rep.FrameMin, rep.FrameMax, rep.FrameMin.Dist(rep.FrameMax))
}

// renderPlain draws the scene with uniform coloring.
func renderPlain(cam *Camera, s *Scene) *Canvas {
	c := NewCanvas(imgW, imgH, colBackground)
	for _, obj := range s.Objects {
		col := colNormal
		if obj.Helper {
			col = colHelper
		}
		c.DrawObject(cam, obj, col)
	}
	return c
}

// renderHighlight draws the scene with anomalies annotated.
func renderHighlight(cam *Camera, rep *SceneReport) *Canvas {
	c := NewCanvas(imgW, imgH, colBackground)
	for _, or := range rep.Objects {
		obj := or.Object
		switch {
		case or.Empty:
			c.DrawPoint3D(cam, obj.Position, 8, colEmpty)
		case or.Helper:
			c.DrawObject(cam, obj, colHelper)
			c.DrawBBox3D(cam, or.RawMin, or.RawMax, colHelper)
		default:
			c.DrawObject(cam, obj, colNormal)
			if or.AbnormalBBox {
				c.DrawBBox3D(cam, or.RawMin, or.RawMax, colAbnormal)
			}
			for _, i := range or.Outliers {
				c.DrawPoint3D(cam, obj.Vertices[i], 6, colOutlier)
			}
		}
	}
	// green box = where robust auto-framing actually looks
	c.DrawBBox3D(cam, rep.FrameMin, rep.FrameMax, colFrame)
	return c
}

func run(outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	scene := BuildDemoScene()
	rep := AnalyzeScene(scene)
	printReport(rep)

	naiveCam := FrameCamera(rep.NaiveMin, rep.NaiveMax, viewDir, fovY, margin)
	autoCam := FrameCamera(rep.FrameMin, rep.FrameMax, viewDir, fovY, margin)

	views := []struct {
		name string
		c    *Canvas
	}{
		{"view_original.png", renderPlain(&naiveCam, scene)},
		{"view_autoframe.png", renderPlain(&autoCam, scene)},
		{"view_highlight.png", renderHighlight(&naiveCam, rep)},
	}
	for _, v := range views {
		path := filepath.Join(outDir, v.name)
		if err := v.c.SavePNG(path); err != nil {
			return err
		}
		fmt.Println("wrote", path)
	}
	return nil
}

func main() {
	outDir := "out"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := run(outDir); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
