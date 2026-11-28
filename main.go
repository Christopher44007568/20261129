package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const (
	frameWidth     = 960
	frameHeight    = 600
	samplesPerAxis = 2
	probeSize      = 256
)

type cameraReport struct {
	Position [3]float64 `json:"position"`
	Target   [3]float64 `json:"target"`
	Fov      float64    `json:"fov"`
}

type frameReport struct {
	Name               string       `json:"name"`
	File               string       `json:"file"`
	Camera             cameraReport `json:"camera"`
	CameraInsideProxy  bool         `json:"cameraInsideProxy"`
	Pixels             int          `json:"pixels"`
	BlackPixels        int64        `json:"blackPixels"`
	BoxFallbackSamples int64        `json:"boxFallbackSamples"`
	BoxInsideSamples   int64        `json:"boxInsideSamples"`
	SamplesTaken       int64        `json:"samplesTaken"`
}

type report struct {
	FrameWidth     int           `json:"frameWidth"`
	FrameHeight    int           `json:"frameHeight"`
	SamplesPerAxis int           `json:"samplesPerAxis"`
	ProbeSize      int           `json:"probeSize"`
	ProbeBox       boxReport     `json:"probeBox"`
	Frames         []frameReport `json:"frames"`
}

type boxReport struct {
	Center     [3]float64 `json:"center"`
	HalfExtent [3]float64 `json:"halfExtent"`
}

func arr(v Vec3) [3]float64 { return [3]float64{v.X, v.Y, v.Z} }

func main() {
	sc := NewScene()

	start := time.Now()
	cube := bakeProbe(sc, probeSize)
	fmt.Printf("probe baked (%dx%d x6) in %s\n", probeSize, probeSize, time.Since(start).Round(time.Millisecond))

	frames := []struct {
		name string
		cam  Camera
	}{
		// Far view: camera well inside the proxy box.
		{"reflection_far", Camera{V(0.35, 2.15, 2.7), V(0, 1.3, -0.3), 54}},
		// Near-wall view: camera outside the proxy, close to the +Z wall.
		{"reflection_nearwall", Camera{V(2.95, 2.22, 4.82), V(-0.2, 1.18, -0.3), 58}},
		// Crossing view: camera exactly on the proxy boundary plane.
		{"reflection_cross", Camera{V(0, 2.35, 4.2), V(0, 1.3, -0.3), 54}},
	}

	rep := report{
		FrameWidth:     frameWidth,
		FrameHeight:    frameHeight,
		SamplesPerAxis: samplesPerAxis,
		ProbeSize:      probeSize,
		ProbeBox: boxReport{
			Center:     arr(sc.ProbeCenter),
			HalfExtent: arr(sc.ProxyMax.Sub(sc.ProbeCenter)),
		},
	}

	for _, fr := range frames {
		path := "artifacts/" + fr.name + ".png"
		start = time.Now()
		st, err := renderFrame(sc, cube, fr.cam, frameWidth, frameHeight, samplesPerAxis, path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "render failed:", err)
			os.Exit(1)
		}
		rep.Frames = append(rep.Frames, frameReport{
			Name: fr.name,
			File: path,
			Camera: cameraReport{
				Position: arr(fr.cam.Pos),
				Target:   arr(fr.cam.Target),
				Fov:      fr.cam.Fov,
			},
			CameraInsideProxy:  insideBox(fr.cam.Pos, sc.ProxyMin, sc.ProxyMax),
			Pixels:             frameWidth * frameHeight,
			BlackPixels:        st.blackPixels,
			BoxFallbackSamples: st.boxFallback,
			BoxInsideSamples:   st.boxInside,
			SamplesTaken:       st.samplesTaken,
		})
		fmt.Printf("%s: %d px, black=%d, inside=%d, fallback=%d (%s)\n",
			fr.name, frameWidth*frameHeight, st.blackPixels,
			st.boxInside, st.boxFallback, time.Since(start).Round(time.Millisecond))
	}

	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "report marshal failed:", err)
		os.Exit(1)
	}
	if err := os.WriteFile("artifacts/render_report.json", data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "report write failed:", err)
		os.Exit(1)
	}
	fmt.Println("wrote artifacts/render_report.json")
}
