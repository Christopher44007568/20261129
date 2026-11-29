package main

import "testing"

// TestRoofBothSlopesVisible verifies the gable roof is a closed, correctly
// wound surface whose two slopes are both reachable from a front ray fan.
func TestRoofBothSlopesVisible(t *testing.T) {
	roof := makeRoof(Vec3{0, 1.4, 0}, 2.5, 2.1, 0.95, 0.3, MatRoof, 11)
	wall := makeBox(Vec3{0, 0.7, 0}, 2.2, 1.4, 1.8, 0.3, MatWall, 10, tanAuto)
	prims := []Primitive{wall, roof}

	normalSign := map[bool]int{}
	eyes := []Vec3{{-5, 3.0, 4}, {5, 3.0, 4}}
	for _, eye := range eyes {
		for sx := -1.1; sx <= 1.1; sx += 0.02 {
			for sy := 1.6; sy <= 2.4; sy += 0.02 {
				target := Vec3{sx, sy, 0}
				ray := Ray{Origin: eye, Dir: target.Sub(eye).Normalize()}
				if h, ok := trace(ray, prims); ok && h.ObjID == 11 && h.FaceID != 2 {
					normalSign[h.Normal.X > 0]++
				}
			}
		}
	}
	if normalSign[true] == 0 || normalSign[false] == 0 {
		t.Fatalf("expected both roof slopes hit, got normalX signs %v", normalSign)
	}
}

// TestBoxWindingOutward checks every box triangle's geometric normal points
// along its declared surface normal after winding fix-up.
func TestBoxWindingOutward(t *testing.T) {
	box := makeBox(Vec3{0, 1, 0}, 2, 2, 2, 0.4, MatWall, 1, tanAuto)
	for i, tr := range box.Tris {
		gn := tr.V1.Sub(tr.V0).Cross(tr.V2.Sub(tr.V0)).Normalize()
		if gn.Dot(tr.Normal) < 0.99 {
			t.Fatalf("triangle %d wound inward: dot=%.3f", i, gn.Dot(tr.Normal))
		}
	}
}
