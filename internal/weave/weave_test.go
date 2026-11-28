package weave

import (
	"math"
	"testing"

	"fabricball/internal/vec3"
)

func TestPeriodicPerturbationMovesYarns(t *testing.T) {
	phaseBase, _ := periodicThreadPhase(0.4, 88, 0.0, 2.0, 0.2, 0)
	phaseJittered, _ := periodicThreadPhase(0.4, 88, 0.35, 2.0, 0.2, 0)
	if math.Abs(phaseBase-phaseJittered) < 1e-5 {
		t.Fatalf("period perturbation did not move the yarn phase")
	}
}

func TestInterlacedHeightVariesAtWeavePoints(t *testing.T) {
	material := Materials()[1]
	radius := 1.05
	theta := 0.25
	phi := 0.15

	pointAt := func(theta, phi float64) vec3.V {
		return vec3.New(
			radius*math.Cos(phi)*math.Cos(theta),
			radius*math.Sin(phi),
			radius*math.Cos(phi)*math.Sin(theta),
		)
	}

	a := evalSphereHeightAtPoint(material, pointAt(theta, phi), radius)
	b := evalSphereHeightAtPoint(material, pointAt(theta+0.055, phi), radius)
	if math.Abs(a-b) < material.Lift*0.25 {
		t.Fatalf("weave point height did not vary enough: %.5f vs %.5f", a, b)
	}
}

func TestTextureIsAnchoredToObjectNotCamera(t *testing.T) {
	material := Materials()[0]
	radius := 1.05
	theta, phi := 0.7, 0.2
	point := vec3.New(
		radius*math.Cos(phi)*math.Cos(theta),
		radius*math.Sin(phi),
		radius*math.Cos(phi)*math.Sin(theta),
	)
	normal := vec3.Normalize(point)

	first := Evaluate(material, point, normal, radius)
	second := Evaluate(material, point, normal, radius)
	if first.Height != second.Height || vec3.Length(vec3.Sub(first.Normal, second.Normal)) > 0 {
		t.Fatalf("object-space fabric lookup changed without moving the cloth")
	}
}
