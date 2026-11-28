package main

import (
	"math"
	"testing"
)

func TestFindOutliersSingleStrayVertex(t *testing.T) {
	obj := genSphere("s", Vec3{}, 1.0)
	obj.Vertices = append(obj.Vertices, Vec3{500, 0, 0})
	out := findOutliers(obj.Vertices)
	if len(out) != 1 || out[0] != len(obj.Vertices)-1 {
		t.Fatalf("expected exactly the stray vertex flagged, got %v", out)
	}
}

func TestFindOutliersCleanMesh(t *testing.T) {
	obj := genSphere("s", Vec3{}, 2.0)
	if out := findOutliers(obj.Vertices); len(out) != 0 {
		t.Fatalf("clean sphere should have no outliers, got %v", out)
	}
}

func TestEmptyNodeDetection(t *testing.T) {
	rep := AnalyzeScene(&Scene{Objects: []*Object{
		{Name: "locator", Position: Vec3{1, 2, 3}},
		genCube("box", Vec3{}, 1),
	}})
	if !rep.Objects[0].Empty {
		t.Fatal("vertex-less node must be reported empty")
	}
	if rep.Objects[1].Empty {
		t.Fatal("mesh node must not be reported empty")
	}
}

func TestFramingIgnoresHelpersOutliersEmpties(t *testing.T) {
	rep := AnalyzeScene(BuildDemoScene())
	if d := rep.NaiveMin.Dist(rep.NaiveMax); d < 100 {
		t.Fatalf("naive bbox should be huge, diag=%v", d)
	}
	if d := rep.FrameMin.Dist(rep.FrameMax); d > 10 {
		t.Fatalf("framing bbox should be tight, diag=%v", d)
	}
	stray := Vec3{400, 120, -300}
	inside := stray.X >= rep.FrameMin.X && stray.X <= rep.FrameMax.X &&
		stray.Y >= rep.FrameMin.Y && stray.Y <= rep.FrameMax.Y &&
		stray.Z >= rep.FrameMin.Z && stray.Z <= rep.FrameMax.Z
	if inside {
		t.Fatal("stray vertex leaked into framing bbox")
	}
}

func TestAbnormalBBoxFlag(t *testing.T) {
	rep := AnalyzeScene(BuildDemoScene())
	flags := map[string]bool{}
	for _, or := range rep.Objects {
		flags[or.Object.Name] = or.AbnormalBBox
	}
	if !flags["Debris_Corrupt"] {
		t.Fatal("corrupted mesh must be flagged abnormal")
	}
	if flags["Hero_Body"] || flags["Prop_Crate"] {
		t.Fatal("healthy meshes must not be flagged abnormal")
	}
	if flags["Ref_GroundGrid"] {
		t.Fatal("declared helper must not be flagged abnormal")
	}
}

func TestFrameCameraFitsBoundingBox(t *testing.T) {
	min := Vec3{-1, -1, -1}
	max := Vec3{1, 1, 1}
	cam := FrameCamera(min, max, Vec3{1, 0.5, 1}, fovY, 1.1)
	c := NewCanvas(400, 300, colBackground)
	for _, corner := range bboxCorners(min, max) {
		x, y, ok := cam.project(corner, c.W, c.H)
		if !ok {
			t.Fatal("corner behind camera")
		}
		if x < 0 || x > float64(c.W) || y < 0 || y > float64(c.H) {
			t.Fatalf("corner projected off-screen: (%v, %v)", x, y)
		}
	}
	if d := cam.Eye.Dist(cam.Target); d < math.Sqrt(3) {
		t.Fatalf("camera too close: %v", d)
	}
}
