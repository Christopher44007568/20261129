package weave

import (
	"math"
	"testing"

	"fabricball/internal/vec3"
)

func TestLongitudeSeamContinuity(t *testing.T) {
	materials := Materials()
	radius := 1.05
	phi := 0.35

	for _, material := range materials {
		theta := math.Pi - 1e-5
		left := vec3.New(
			radius*math.Cos(phi)*math.Cos(theta),
			radius*math.Sin(phi),
			radius*math.Cos(phi)*math.Sin(theta),
		)
		rightTheta := -math.Pi + 1e-5
		right := vec3.New(
			radius*math.Cos(phi)*math.Cos(rightTheta),
			radius*math.Sin(phi),
			radius*math.Cos(phi)*math.Sin(rightTheta),
		)

		a := Evaluate(material, left, vec3.Normalize(left), radius)
		b := Evaluate(material, right, vec3.Normalize(right), radius)
		if math.Abs(a.Height-b.Height) > 0.01 {
			t.Errorf("%s seam height mismatch: %.5f vs %.5f", material.Name, a.Height, b.Height)
		}
		if vec3.Length(vec3.Sub(a.Normal, b.Normal)) > 0.05 {
			t.Errorf("%s seam normal mismatch: %v vs %v", material.Name, a.Normal, b.Normal)
		}
	}
}
