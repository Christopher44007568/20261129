package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"portalrender/internal/demo"
	"portalrender/internal/geom"
	"portalrender/internal/portal"
	"portalrender/internal/render"
	"portalrender/internal/scene"
)

type cameraReport struct {
	Position geom.Vec3
	YawDeg   float64
	PitchDeg float64
	FOVYDeg  float64
}

type objectReport struct {
	ID     string
	Kind   string
	Region geom.Region
	Bounds geom.AABB
}

type roomReport struct {
	ID          string
	Name        string
	State       portal.RoomState
	PathRooms   []string
	PortalChain []string
	Objects     []objectReport
}

type scenarioReport struct {
	Name       string
	Image      string
	DebugImage string
	CameraRoom string
	Camera     cameraReport
	Rooms      []roomReport
	Portals    []portal.PortalUse
}

type visibilityReport struct {
	Options   portal.Options
	Scenarios []scenarioReport
}

func main() {
	outDir := flag.String("out", "artifacts", "output directory")
	width := flag.Int("width", 960, "image width")
	height := flag.Int("height", 540, "image height")
	flag.Parse()

	if err := run(*outDir, *width, *height); err != nil {
		fmt.Fprintln(os.Stderr, "portalrender:", err)
		os.Exit(1)
	}
}

func run(outDir string, width, height int) error {
	if width < 64 || height < 64 {
		return fmt.Errorf("image size must be at least 64x64")
	}
	s, err := demo.Build()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	options := portal.DefaultOptions()
	aspect := float64(width) / float64(height)
	scenarios := []struct {
		name      string
		file      string
		debugFile string
		camera    geom.Camera
	}{
		{"doorway", "final.png", "debug_doorway.png", demo.FinalCamera(aspect)},
		{"through_two_portals", "through_portals.png", "debug_through_portals.png", demo.DeepViewCamera(aspect)},
	}

	report := visibilityReport{Options: options}
	for _, item := range scenarios {
		result, err := portal.Compute(s, item.camera, options)
		if err != nil {
			return err
		}
		imagePath := filepath.Join(outDir, item.file)
		if err := savePNG(imagePath, render.RenderScene(s, item.camera, result, width, height)); err != nil {
			return err
		}
		debugPath := filepath.Join(outDir, item.debugFile)
		if err := savePNG(debugPath, render.DebugTopDown(s, item.camera, result, width, height)); err != nil {
			return err
		}
		scenario := makeScenarioReport(item.name, item.file, item.debugFile, item.camera, result)
		report.Scenarios = append(report.Scenarios, scenario)
		printSummary(s, result)
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.WriteFile(filepath.Join(outDir, "visibility.json"), data, 0o644); err != nil {
		return err
	}
	return nil
}

func makeScenarioReport(name, imageName, debugImage string, camera geom.Camera, result portal.Result) scenarioReport {
	report := scenarioReport{
		Name:       name,
		Image:      imageName,
		DebugImage: debugImage,
		CameraRoom: result.CameraRoom,
		Camera: cameraReport{
			Position: camera.Position,
			YawDeg:   camera.Yaw * 180 / 3.141592653589793,
			PitchDeg: camera.Pitch * 180 / 3.141592653589793,
			FOVYDeg:  camera.FOVY * 180 / 3.141592653589793,
		},
		Portals: result.PortalUses,
	}
	for _, room := range result.Rooms {
		item := roomReport{
			ID:          room.RoomID,
			Name:        room.RoomName,
			State:       room.State,
			PathRooms:   room.PathRooms,
			PortalChain: room.PortalChain,
		}
		for _, hit := range room.Objects {
			item.Objects = append(item.Objects, objectReport{
				ID:     hit.Object.ID,
				Kind:   hit.Object.Kind,
				Region: hit.Region,
				Bounds: hit.Object.Bounds,
			})
		}
		report.Rooms = append(report.Rooms, item)
	}
	return report
}

func savePNG(path string, img image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, img)
}

func printSummary(s *scene.Scene, result portal.Result) {
	fmt.Printf("camera room: %s\n", result.CameraRoom)
	for _, room := range result.Rooms {
		fmt.Printf("  %-10s %-8s objects=%d path=%v\n",
			room.RoomID, room.State, len(room.Objects), room.PathRooms)
	}
	for _, use := range result.PortalUses {
		fmt.Printf("  portal %s: %s -> %s via %v\n",
			use.PortalID, use.FromRoom, use.ToRoom, use.Path)
	}
}
