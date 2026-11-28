package main

import (
	"math"
)

type Limb struct {
	A, B Vec2
	RA   float64
	RB   float64
	Back bool
}

type Ribbon struct {
	Points []Vec2
	Widths []float64
}

type Figure struct {
	Phase            Phase
	Hip, Chest, Head Vec2
	HeadR            Vec2
	HeadAngle        float64
	Facing           float64
	TorsoA, TorsoB   Vec2
	TorsoRA, TorsoRB float64
	Limbs            []Limb
	Fists            []Vec2
	Boots            []Limb
	Scarf            []Ribbon
	Face             Ellipse
	Mask             SubjectMask
}

func MakeFigure(phase Phase) Figure {
	switch phase {
	case PhaseCharge:
		return chargeFigure()
	case PhaseDash:
		return dashFigure()
	default:
		return stopFigure()
	}
}

func chargeFigure() Figure {
	f := Figure{
		Phase:     PhaseCharge,
		Hip:       Vec2{390, 494},
		Chest:     Vec2{429, 390},
		Head:      Vec2{477, 320},
		HeadR:     Vec2{58, 68},
		HeadAngle: 0.16,
		Facing:    1,
		TorsoA:    Vec2{399, 493},
		TorsoB:    Vec2{436, 390},
		TorsoRA:   65,
		TorsoRB:   72,
		Scarf: []Ribbon{
			{Points: []Vec2{{443, 360}, {368, 344}, {286, 362}, {224, 342}}, Widths: []float64{24, 22, 15, 2}},
			{Points: []Vec2{{440, 372}, {350, 392}, {274, 416}, {205, 401}}, Widths: []float64{17, 14, 9, 1}},
		},
	}
	f.Face = Ellipse{C: Vec2{486, 326}, R: Vec2{45, 52}, Rotate: 0.16}
	f.Limbs = []Limb{
		{A: Vec2{413, 394}, B: Vec2{335, 433}, RA: 22, RB: 18, Back: true},
		{A: Vec2{335, 433}, B: Vec2{303, 450}, RA: 18, RB: 14, Back: true},
		{A: Vec2{383, 500}, B: Vec2{312, 552}, RA: 31, RB: 24, Back: true},
		{A: Vec2{312, 552}, B: Vec2{288, 626}, RA: 24, RB: 18, Back: true},
		{A: Vec2{403, 499}, B: Vec2{478, 552}, RA: 33, RB: 25},
		{A: Vec2{478, 552}, B: Vec2{540, 625}, RA: 25, RB: 18},
		{A: Vec2{430, 393}, B: Vec2{506, 438}, RA: 23, RB: 18},
		{A: Vec2{506, 438}, B: Vec2{554, 405}, RA: 18, RB: 14},
	}
	f.Fists = []Vec2{{294, 452}, {564, 398}}
	f.Boots = []Limb{
		{A: Vec2{278, 624}, B: Vec2{325, 632}, RA: 22, RB: 16},
		{A: Vec2{531, 623}, B: Vec2{586, 634}, RA: 23, RB: 16},
	}
	f.Mask = buildFigureMask(f)
	return f
}

func dashFigure() Figure {
	f := Figure{
		Phase:     PhaseDash,
		Hip:       Vec2{650, 477},
		Chest:     Vec2{724, 392},
		Head:      Vec2{795, 321},
		HeadR:     Vec2{57, 66},
		HeadAngle: 0.22,
		Facing:    1,
		TorsoA:    Vec2{660, 480},
		TorsoB:    Vec2{727, 390},
		TorsoRA:   66,
		TorsoRB:   73,
		Scarf: []Ribbon{
			{Points: []Vec2{{752, 358}, {653, 326}, {548, 348}, {430, 310}}, Widths: []float64{27, 25, 15, 2}},
			{Points: []Vec2{{744, 371}, {649, 367}, {539, 395}, {445, 371}}, Widths: []float64{18, 16, 9, 1}},
			{Points: []Vec2{{735, 347}, {643, 304}, {571, 286}}, Widths: []float64{13, 9, 1}},
		},
	}
	f.Face = Ellipse{C: Vec2{811, 330}, R: Vec2{44, 51}, Rotate: 0.22}
	f.Limbs = []Limb{
		{A: Vec2{698, 396}, B: Vec2{611, 438}, RA: 22, RB: 18, Back: true},
		{A: Vec2{611, 438}, B: Vec2{539, 403}, RA: 18, RB: 14, Back: true},
		{A: Vec2{645, 486}, B: Vec2{579, 532}, RA: 31, RB: 24, Back: true},
		{A: Vec2{579, 532}, B: Vec2{482, 578}, RA: 24, RB: 18, Back: true},
		{A: Vec2{657, 482}, B: Vec2{731, 548}, RA: 34, RB: 25},
		{A: Vec2{731, 548}, B: Vec2{837, 592}, RA: 25, RB: 18},
		{A: Vec2{733, 400}, B: Vec2{821, 389}, RA: 23, RB: 18},
		{A: Vec2{821, 389}, B: Vec2{894, 414}, RA: 18, RB: 14},
	}
	f.Fists = []Vec2{{529, 400}, {904, 417}}
	f.Boots = []Limb{
		{A: Vec2{473, 577}, B: Vec2{421, 590}, RA: 22, RB: 15},
		{A: Vec2{830, 591}, B: Vec2{884, 602}, RA: 23, RB: 16},
	}
	f.Mask = buildFigureMask(f)
	return f
}

func stopFigure() Figure {
	f := Figure{
		Phase:     PhaseStop,
		Hip:       Vec2{884, 493},
		Chest:     Vec2{914, 400},
		Head:      Vec2{890, 327},
		HeadR:     Vec2{59, 69},
		HeadAngle: -0.12,
		Facing:    1,
		TorsoA:    Vec2{886, 493},
		TorsoB:    Vec2{914, 399},
		TorsoRA:   66,
		TorsoRB:   73,
		Scarf: []Ribbon{
			{Points: []Vec2{{924, 360}, {835, 330}, {754, 349}, {692, 318}}, Widths: []float64{25, 22, 14, 2}},
			{Points: []Vec2{{919, 374}, {845, 380}, {773, 405}, {709, 387}}, Widths: []float64{17, 14, 8, 1}},
		},
	}
	f.Face = Ellipse{C: Vec2{902, 334}, R: Vec2{46, 53}, Rotate: -0.12}
	f.Limbs = []Limb{
		{A: Vec2{893, 406}, B: Vec2{814, 378}, RA: 22, RB: 18, Back: true},
		{A: Vec2{814, 378}, B: Vec2{756, 335}, RA: 18, RB: 14, Back: true},
		{A: Vec2{878, 500}, B: Vec2{806, 552}, RA: 32, RB: 24, Back: true},
		{A: Vec2{806, 552}, B: Vec2{777, 628}, RA: 24, RB: 18, Back: true},
		{A: Vec2{892, 496}, B: Vec2{978, 548}, RA: 34, RB: 25},
		{A: Vec2{978, 548}, B: Vec2{1053, 626}, RA: 25, RB: 18},
		{A: Vec2{924, 404}, B: Vec2{994, 389}, RA: 23, RB: 18},
		{A: Vec2{994, 389}, B: Vec2{1046, 339}, RA: 18, RB: 14},
	}
	f.Fists = []Vec2{{747, 331}, {1055, 335}}
	f.Boots = []Limb{
		{A: Vec2{769, 627}, B: Vec2{720, 638}, RA: 22, RB: 16},
		{A: Vec2{1044, 625}, B: Vec2{1098, 636}, RA: 23, RB: 16},
	}
	f.Mask = buildFigureMask(f)
	return f
}

func buildFigureMask(f Figure) SubjectMask {
	body := []Capsule{{A: f.TorsoA, B: f.TorsoB, R: math.Max(f.TorsoRA, f.TorsoRB)}}
	for _, l := range f.Limbs {
		body = append(body, Capsule{A: l.A, B: l.B, R: math.Max(l.RA, l.RB)})
	}
	for _, b := range f.Boots {
		body = append(body, Capsule{A: b.A, B: b.B, R: math.Max(b.RA, b.RB)})
	}
	head := Ellipse{C: f.Head, R: Vec2{f.HeadR.X + 10, f.HeadR.Y + 10}, Rotate: f.HeadAngle}
	return SubjectMask{Body: body, Head: head, Face: f.Face.Expanded(3)}
}
