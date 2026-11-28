package render

import (
	"math"
	"testing"

	"fabricball/internal/vec3"
	"fabricball/internal/weave"
)

func TestCameraRotationDoesNotChangeObjectSpaceHit(t *testing.T) {
	material := weave.Materials()[0]
	base := NewRenderer(64, 0, 0.08)
	rotated := NewRenderer(64, 1.1, 0.08)

	point := vec3.New(0.31, 0.22, 0.94)
	rayA := Ray{Origin: vec3.Sub(point, base.Camera.Front), Direction: base.Camera.Front}
	rayB := Ray{Origin: vec3.Sub(point, rotated.Camera.Front), Direction: rotated.Camera.Front}

	hitA, okA := base.Sphere.Intersect(rayA)
	hitB, okB := rotated.Sphere.Intersect(rayB)
	if !okA || !okB {
		t.Fatalf("rotated camera failed to hit object point")
	}

	localA := vec3.Sub(hitA.Point, base.Sphere.Center)
	localB := vec3.Sub(hitB.Point, rotated.Sphere.Center)
	surfA := weave.Evaluate(material, localA, hitA.Normal, base.Sphere.Radius)
	surfB := weave.Evaluate(material, localB, hitB.Normal, rotated.Sphere.Radius)
	if math.Abs(surfA.Height-surfB.Height) > 1e-3 {
		t.Fatalf("fabric height changed under camera rotation: %.6f vs %.6f", surfA.Height, surfB.Height)
	}
}
