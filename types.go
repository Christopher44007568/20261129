package main

type MatKind uint8

const (
	MatGround MatKind = iota
	MatPath
	MatBark
	MatFoliage
	MatPole
)

type Vertex struct {
	Pos    Vec3
	Normal Vec3
	UV     Vec2
	Tint   RGB
}

type Triangle struct {
	V      [3]Vertex
	Mat    MatKind
	Object int
	LOD    int
	Seed   int
}

type Mesh struct {
	Tris []Triangle
}

type ObjectKind uint8

const (
	KindTree ObjectKind = iota
	KindPole
)

type SceneObject struct {
	Name       string
	Kind       ObjectKind
	Anchor     Vec3
	Seed       int
	Height     float64
	ViewLODs   [4]*Mesh
	ShadowLODs [4]*Mesh
	ViewLOD    int
	ShadowLOD  int
}

type LODThresholds struct {
	View   [3]float64
	Shadow [3]float64
}

func selectLOD(distance float64, thresholds [3]float64) int {
	for i := 0; i < 3; i++ {
		if distance < thresholds[i] {
			return i
		}
	}
	return 3
}

type PassStats struct {
	DrawCalls        int     `json:"DrawCalls"`
	TrianglesIn      int     `json:"TrianglesIn"`
	TrianglesCull    int     `json:"TrianglesCull"`
	FragmentsIn      int     `json:"FragmentsIn"`
	FragmentsDraw    int     `json:"FragmentsDraw"`
	AlphaDiscard     int     `json:"AlphaDiscard"`
	DepthFail        int     `json:"DepthFail"`
	VertexTransforms int     `json:"VertexTransforms"`
	Cost             float64 `json:"Cost"`
}

func (s PassStats) Add(o PassStats) PassStats {
	return PassStats{
		DrawCalls:        s.DrawCalls + o.DrawCalls,
		TrianglesIn:      s.TrianglesIn + o.TrianglesIn,
		TrianglesCull:    s.TrianglesCull + o.TrianglesCull,
		FragmentsIn:      s.FragmentsIn + o.FragmentsIn,
		FragmentsDraw:    s.FragmentsDraw + o.FragmentsDraw,
		AlphaDiscard:     s.AlphaDiscard + o.AlphaDiscard,
		DepthFail:        s.DepthFail + o.DepthFail,
		VertexTransforms: s.VertexTransforms + o.VertexTransforms,
		Cost:             s.Cost + o.Cost,
	}
}

func (s *PassStats) Finish() {
	s.Cost = 8*float64(s.DrawCalls) +
		0.20*float64(s.TrianglesIn) +
		0.04*float64(s.VertexTransforms) +
		0.08*float64(s.FragmentsIn) +
		0.30*float64(s.FragmentsDraw) +
		0.12*float64(s.AlphaDiscard) +
		0.05*float64(s.DepthFail)
}
