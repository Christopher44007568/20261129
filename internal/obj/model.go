package obj

import (
	"fmt"
	"math"
	"strings"
)

// Vec2 is a texture-space coordinate.
type Vec2 struct {
	X, Y float64
}

// Vec3 is a position, normal, or direction in model space.
type Vec3 struct {
	X, Y, Z float64
}

func (a Vec3) Add(b Vec3) Vec3    { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3    { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Mul(s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) Dot(b Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Cross(b Vec3) Vec3 {
	return Vec3{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}
func (a Vec3) Length() float64      { return math.Sqrt(a.Dot(a)) }
func (a Vec3) Normalize() Vec3      { return normalize(a) }
func (a Vec2) Sub(b Vec2) Vec2      { return Vec2{a.X - b.X, a.Y - b.Y} }
func (a Vec2) Cross(b Vec2) float64 { return a.X*b.Y - a.Y*b.X }

func normalize(v Vec3) Vec3 {
	n := v.Length()
	if n < 1e-12 {
		return Vec3{}
	}
	return v.Mul(1 / n)
}

// Ref points at one OBJ corner. Missing attribute indices are -1.
type Ref struct {
	V  int
	VT int
	VN int
}

// Face retains the metadata needed to write a useful corrected OBJ.
type Face struct {
	Refs      []Ref
	Line      int
	Object    string
	Group     string
	Material  string
	Smoothing string
}

// Mesh is a parsed Wavefront OBJ geometry file.
type Mesh struct {
	Name      string
	Vertices  []Vec3
	TexCoords []Vec2
	Normals   []Vec3
	Faces     []Face
	Warnings  []string
}

// Triangle is one triangle produced from an OBJ face.
type Triangle struct {
	FaceIndex int
	Refs      [3]Ref
	Line      int
	Object    string
	Group     string
	Material  string
	Smoothing string
}

// Position returns the corner position from the mesh.
func (t Triangle) Position(m *Mesh, i int) Vec3 {
	return m.Vertices[t.Refs[i].V]
}

// UV returns the corner texture coordinate and whether it exists.
func (t Triangle) UV(m *Mesh, i int) (Vec2, bool) {
	ref := t.Refs[i].VT
	if ref < 0 || ref >= len(m.TexCoords) {
		return Vec2{}, false
	}
	return m.TexCoords[ref], true
}

// GeometricNormal returns the non-normalized cross product of the first two edges.
func (t Triangle) GeometricNormal(m *Mesh) Vec3 {
	a := t.Position(m, 0)
	b := t.Position(m, 1)
	c := t.Position(m, 2)
	return b.Sub(a).Cross(c.Sub(a))
}

// Centroid returns the triangle centroid.
func (t Triangle) Centroid(m *Mesh) Vec3 {
	return t.Position(m, 0).Add(t.Position(m, 1)).Add(t.Position(m, 2)).Mul(1.0 / 3.0)
}

// Triangulate expands polygon faces with a deterministic fan. OBJ files in the
// wild are overwhelmingly convex and this keeps face metadata stable.
func (m *Mesh) Triangulate() []Triangle {
	var out []Triangle
	for i, face := range m.Faces {
		if len(face.Refs) < 3 {
			continue
		}
		for k := 1; k+1 < len(face.Refs); k++ {
			out = append(out, Triangle{
				FaceIndex: i,
				Refs:      [3]Ref{face.Refs[0], face.Refs[k], face.Refs[k+1]},
				Line:      face.Line,
				Object:    face.Object,
				Group:     face.Group,
				Material:  face.Material,
				Smoothing: face.Smoothing,
			})
		}
	}
	return out
}

// Bounds returns the model-space bounding box.
func (m *Mesh) Bounds() (Vec3, Vec3) {
	if len(m.Vertices) == 0 {
		return Vec3{}, Vec3{}
	}
	min, max := m.Vertices[0], m.Vertices[0]
	for _, v := range m.Vertices[1:] {
		min.X = math.Min(min.X, v.X)
		min.Y = math.Min(min.Y, v.Y)
		min.Z = math.Min(min.Z, v.Z)
		max.X = math.Max(max.X, v.X)
		max.Y = math.Max(max.Y, v.Y)
		max.Z = math.Max(max.Z, v.Z)
	}
	return min, max
}

// Clone deep-copies the mutable parts of a mesh.
func (m *Mesh) Clone() *Mesh {
	c := *m
	c.Vertices = append([]Vec3(nil), m.Vertices...)
	c.TexCoords = append([]Vec2(nil), m.TexCoords...)
	c.Normals = append([]Vec3(nil), m.Normals...)
	c.Faces = make([]Face, len(m.Faces))
	for i, f := range m.Faces {
		c.Faces[i] = f
		c.Faces[i].Refs = append([]Ref(nil), f.Refs...)
	}
	return &c
}

func refString(r Ref) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d", r.V+1)
	if r.VT >= 0 || r.VN >= 0 {
		b.WriteByte('/')
	}
	if r.VT >= 0 {
		fmt.Fprintf(&b, "%d", r.VT+1)
	}
	if r.VN >= 0 {
		fmt.Fprintf(&b, "/%d", r.VN+1)
	}
	return b.String()
}

func formatFloat(v float64) string {
	if math.Abs(v) < 0.0000005 {
		v = 0
	}
	s := fmt.Sprintf("%.6f", v)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" {
		return "0"
	}
	return s
}
