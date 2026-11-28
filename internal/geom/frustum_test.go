package geom

import (
	"math"
	"testing"
)

func TestAABBRegionClassification(t *testing.T) {
	camera := Camera{
		Position: Vec3{X: 0, Y: 0, Z: 0},
		Yaw:      0,
		FOVY:     math.Pi / 2,
		Aspect:   1,
		Near:     0.1,
		Far:      10,
	}
	frustum := camera.Frustum()
	tests := []struct {
		name string
		box  AABB
		want Region
	}{
		{
			name: "inside",
			box:  NewAABB(Vec3{X: -0.1, Y: -0.1, Z: 4.9}, Vec3{X: 0.1, Y: 0.1, Z: 5.1}),
			want: Inside,
		},
		{
			name: "crossing side plane",
			box:  NewAABB(Vec3{X: 4.8, Y: -0.1, Z: 4.8}, Vec3{X: 5.2, Y: 0.1, Z: 5.2}),
			want: Boundary,
		},
		{
			name: "beyond far plane",
			box:  NewAABB(Vec3{X: -0.1, Y: -0.1, Z: 10.1}, Vec3{X: 0.1, Y: 0.1, Z: 11}),
			want: Outside,
		},
		{
			name: "behind camera",
			box:  NewAABB(Vec3{X: -0.1, Y: -0.1, Z: -1}, Vec3{X: 0.1, Y: 0.1, Z: -0.2}),
			want: Outside,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := frustum.ClassifyAABB(test.box); got != test.want {
				t.Fatalf("ClassifyAABB() = %s, want %s", got, test.want)
			}
		})
	}
}

func TestPointInsideRequiresAllHalfSpaces(t *testing.T) {
	camera := Camera{
		Position: Vec3{},
		Yaw:      0,
		FOVY:     math.Pi / 2,
		Aspect:   1,
		Near:     0.1,
		Far:      10,
	}
	frustum := camera.Frustum()
	if !frustum.Contains(Vec3{Z: 5}, 1e-9) {
		t.Fatal("point in front of camera should be inside the frustum")
	}
	if frustum.Contains(Vec3{X: 6, Z: 5}, 1e-9) {
		t.Fatal("point outside the side plane was accepted")
	}
}
