package obj

import (
	"strings"
	"testing"
)

func TestParseHandlesBOMContinuationAndNegativeIndices(t *testing.T) {
	text := "\ufeffo Tri\ng Surface\n" +
		"v 0 0 0\nv 1 0 0\nv 0 1 0\nvt 0 0\nvt 1 0\nvt 0 1\n" +
		"f -3/-3 \\\n-2/-2 -1/-1\n"
	mesh, err := Parse(strings.NewReader(text))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if mesh.Name != "Tri" {
		t.Errorf("Name = %q", mesh.Name)
	}
	if len(mesh.Faces) != 1 || len(mesh.Faces[0].Refs) != 3 {
		t.Fatalf("faces = %+v", mesh.Faces)
	}
	refs := mesh.Faces[0].Refs
	if refs[0].V != 0 || refs[1].V != 1 || refs[2].V != 2 {
		t.Errorf("resolved indices = %+v", refs)
	}
	if mesh.Faces[0].Object != "Tri" || mesh.Faces[0].Group != "Surface" {
		t.Errorf("metadata = %+v", mesh.Faces[0])
	}
}

func TestTriangulatePolygonAndWrite(t *testing.T) {
	mesh, err := Parse(strings.NewReader(`v 0 0 0
v 1 0 0
v 1 1 0
v 0 1 0
f 1 2 3 4
`))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got := len(mesh.Triangulate()); got != 2 {
		t.Fatalf("triangles = %d, want 2", got)
	}
	var out strings.Builder
	if err := Write(&out, Analyze(mesh).Corrected); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if !strings.Contains(out.String(), "f 1 2 3\nf 1 3 4\n") {
		t.Errorf("unexpected OBJ output:\n%s", out.String())
	}
}

func TestParseRejectsOutOfRangeIndex(t *testing.T) {
	_, err := Parse(strings.NewReader("v 0 0 0\nv 1 0 0\nv 0 1 0\nf 1 2 9\n"))
	if err == nil {
		t.Fatal("expected an out-of-range index error")
	}
}
