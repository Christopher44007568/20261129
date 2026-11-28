package obj

import (
	"strings"
	"testing"
)

const quad = `v 0 0 0
v 1 0 0
v 1 1 0
v 0 1 0
vn 0 0 1
vt 0 0
vt 1 0
vt 1 1
vt 0 1
`

func analyzeOBJ(t *testing.T, text string) *Audit {
	t.Helper()
	mesh, err := Parse(strings.NewReader(text))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return Analyze(mesh)
}

func TestConsistentQuadIsUntouched(t *testing.T) {
	a := analyzeOBJ(t, quad+`f 1/1/1 2/2/1 3/3/1
f 1/1/1 3/3/1 4/4/1
`)
	if a.Stats.WindingIssues != 0 || a.Stats.NormalIssues != 0 || a.Stats.UVIssues != 0 {
		t.Fatalf("unexpected issues: %+v", a.Stats)
	}
	for i, tri := range a.Triangles {
		if tri.OriginalRefs != tri.CorrectedRefs {
			t.Errorf("triangle %d changed: %+v -> %+v", i, tri.OriginalRefs, tri.CorrectedRefs)
		}
	}
}

func TestTopologyFlipsOnlyReversedTriangle(t *testing.T) {
	a := analyzeOBJ(t, quad+`f 1/1/1 2/2/1 3/3/1
f 1/1/1 4/4/1 3/3/1
`)
	if a.Stats.WindingIssues != 1 {
		t.Fatalf("WindingIssues = %d, want 1 (%+v)", a.Stats.WindingIssues, a.Stats)
	}
	if got := a.Triangles[0].WindingFixed; got {
		t.Error("correct first triangle was flipped")
	}
	if got := a.Triangles[1].WindingFixed; !got {
		t.Error("reversed second triangle was not flipped")
	}
	tri := a.Corrected.Faces[1].Refs
	if tri[0].V != 0 || tri[1].V != 2 || tri[2].V != 3 {
		t.Errorf("corrected refs = %+v, want positions 0 2 3", tri)
	}
}

func TestMirroredUVIslandKeepsHandedness(t *testing.T) {
	mirrored := quad + `vt 1 0
vt 0 0
vt 0 1
vt 1 1
`
	a := analyzeOBJ(t, mirrored+`f 1/5/1 2/6/1 3/7/1
f 1/5/1 3/7/1 4/8/1
`)
	if a.Stats.UVIssues != 0 {
		t.Fatalf("UVIssues = %d, want 0", a.Stats.UVIssues)
	}
	if a.Stats.MirroredUVIslands != 1 {
		t.Fatalf("MirroredUVIslands = %d, want 1 (%+v)", a.Stats.MirroredUVIslands, a.UVIslands)
	}
	if a.Stats.UVIslands != 1 {
		t.Fatalf("UVIslands = %d, want 1 (%+v)", a.Stats.UVIslands, a.UVIslands)
	}
}

func TestMixedUVIslandFixesOnlyOutlier(t *testing.T) {
	a := analyzeOBJ(t, quad+`f 1/1/1 2/2/1 3/3/1
f 1/3/1 3/1/1 4/4/1
`)
	if a.Stats.UVIssues != 1 {
		t.Fatalf("UVIssues = %d, want 1 (%+v)", a.Stats.UVIssues, a.UVIslands)
	}
	if a.Triangles[1].UVFixed == false || a.Triangles[0].UVFixed {
		t.Fatalf("wrong UV triangles repaired: %+v", a.Triangles)
	}
	if a.Stats.MixedUVIslands != 1 {
		t.Fatalf("MixedUVIslands = %d, want 1", a.Stats.MixedUVIslands)
	}
}

func TestReversedNormalGroupIsRepaired(t *testing.T) {
	text := `v 0 0 0
v 1 0 0
v 0 1 0
vn 0 0 -1
f 1//1 2//1 3//1
`
	a := analyzeOBJ(t, text)
	if a.Stats.NormalIssues == 0 && a.Stats.WindingIssues == 0 {
		t.Fatalf("reversed normal was accepted: %+v", a.Stats)
	}
	if a.Corrected.Faces[0].Refs[1].VN < 0 {
		t.Fatal("corrected face lost its normal reference")
	}
}

func TestClosedMeshKeepsCorrectWindingWhenNormalsAreInverted(t *testing.T) {
	mesh := cubeMesh()
	for i := range mesh.Faces {
		face := mesh.Faces[i]
		n := faceNormal(mesh, face.Refs)
		for j := range face.Refs {
			mesh.Normals = append(mesh.Normals, n.Mul(-1))
			face.Refs[j].VN = len(mesh.Normals) - 1
		}
		mesh.Faces[i] = face
	}
	a := Analyze(mesh)
	if a.Stats.WindingIssues != 0 {
		t.Fatalf("closed outward mesh was globally flipped: %+v", a.Stats)
	}
	if a.Stats.NormalIssues == 0 {
		t.Fatalf("inverted normals were not repaired: %+v", a.Stats)
	}
	for i := range a.Triangles {
		if a.Triangles[i].OriginalRefs != a.Triangles[i].CorrectedRefs {
			t.Fatalf("triangle %d winding changed: %+v -> %+v", i,
				a.Triangles[i].OriginalRefs, a.Triangles[i].CorrectedRefs)
		}
	}
}

func cubeMesh() *Mesh {
	vertices := []Vec3{
		{-1, -1, -1}, {1, -1, -1}, {1, 1, -1}, {-1, 1, -1},
		{-1, -1, 1}, {1, -1, 1}, {1, 1, 1}, {-1, 1, 1},
	}
	quads := [][4]int{
		{4, 5, 6, 7}, // +Z
		{1, 2, 6, 5}, // +X
		{0, 4, 7, 3}, // -X
		{3, 7, 6, 2}, // +Y
		{0, 1, 5, 4}, // -Y
		{0, 3, 2, 1}, // -Z
	}
	m := &Mesh{Name: "cube", Vertices: vertices}
	for _, q := range quads {
		m.Faces = append(m.Faces, Face{Refs: []Ref{
			{V: q[0], VT: -1, VN: -1}, {V: q[1], VT: -1, VN: -1},
			{V: q[2], VT: -1, VN: -1}, {V: q[3], VT: -1, VN: -1},
		}})
	}
	return m
}

func faceNormal(mesh *Mesh, refs []Ref) Vec3 {
	a := mesh.Vertices[refs[0].V]
	b := mesh.Vertices[refs[1].V]
	c := mesh.Vertices[refs[2].V]
	return b.Sub(a).Cross(c.Sub(a)).Normalize()
}
