package obj

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Parse reads the geometry primitives commonly used by OBJ exporters. Unknown
// directives such as mtllib or material properties are intentionally ignored.
func Parse(r io.Reader) (*Mesh, error) {
	mesh := &Mesh{Name: "model"}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)

	var current ObjectState
	lineNo := 0
	logicalLine := 0
	var logical strings.Builder
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if lineNo == 1 {
			line = strings.TrimPrefix(line, "\ufeff")
		}
		if logical.Len() == 0 {
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			logicalLine = lineNo
		}
		continued := strings.HasSuffix(line, "\\")
		if continued {
			line = strings.TrimSpace(strings.TrimSuffix(line, "\\"))
		}
		if logical.Len() > 0 {
			logical.WriteByte(' ')
		}
		logical.WriteString(line)
		if continued {
			continue
		}
		if err := parseLine(mesh, logical.String(), logicalLine, &current); err != nil {
			return nil, err
		}
		logical.Reset()
	}
	if logical.Len() > 0 {
		if err := parseLine(mesh, logical.String(), logicalLine, &current); err != nil {
			return nil, err
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read OBJ: %w", err)
	}
	if len(mesh.Vertices) == 0 {
		return nil, fmt.Errorf("OBJ contains no vertices")
	}
	if len(mesh.Faces) == 0 {
		return nil, fmt.Errorf("OBJ contains no faces")
	}
	return mesh, nil
}

func parseLine(mesh *Mesh, line string, lineNo int, current *ObjectState) error {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return nil
	}
	switch fields[0] {
	case "v":
		v, err := parseVertex(fields[1:])
		if err != nil {
			return lineError(lineNo, "vertex", err)
		}
		mesh.Vertices = append(mesh.Vertices, v)
	case "vt":
		uv, err := parseUV(fields[1:])
		if err != nil {
			return lineError(lineNo, "texture coordinate", err)
		}
		mesh.TexCoords = append(mesh.TexCoords, uv)
	case "vn":
		n, err := parseNormal(fields[1:])
		if err != nil {
			return lineError(lineNo, "normal", err)
		}
		mesh.Normals = append(mesh.Normals, n)
	case "f":
		refs, err := parseFace(fields[1:], mesh)
		if err != nil {
			return lineError(lineNo, "face", err)
		}
		if len(refs) < 3 {
			mesh.Warnings = append(mesh.Warnings, fmt.Sprintf("line %d: face has fewer than 3 vertices", lineNo))
			return nil
		}
		mesh.Faces = append(mesh.Faces, Face{
			Refs: refs, Line: lineNo,
			Object: current.Object, Group: current.Group,
			Material: current.Material, Smoothing: current.Smoothing,
		})
	case "o":
		current.Object = strings.Join(fields[1:], " ")
		if current.Object != "" {
			mesh.Name = current.Object
		}
	case "g":
		current.Group = strings.Join(fields[1:], " ")
	case "usemtl":
		current.Material = strings.Join(fields[1:], " ")
	case "s":
		if len(fields) > 1 {
			current.Smoothing = fields[1]
		}
	}
	return nil
}

type ObjectState struct {
	Object    string
	Group     string
	Material  string
	Smoothing string
}

func parseVertex(args []string) (Vec3, error) {
	if len(args) < 3 {
		return Vec3{}, fmt.Errorf("expected x y z")
	}
	x, err := parseFloat(args[0])
	if err != nil {
		return Vec3{}, err
	}
	y, err := parseFloat(args[1])
	if err != nil {
		return Vec3{}, err
	}
	z, err := parseFloat(args[2])
	if err != nil {
		return Vec3{}, err
	}
	w := 1.0
	if len(args) > 3 {
		w, err = parseFloat(args[3])
		if err != nil {
			return Vec3{}, err
		}
	}
	if w != 0 && w != 1 {
		x, y, z = x/w, y/w, z/w
	}
	return Vec3{x, y, z}, nil
}

func parseUV(args []string) (Vec2, error) {
	if len(args) < 1 {
		return Vec2{}, fmt.Errorf("expected u")
	}
	u, err := parseFloat(args[0])
	if err != nil {
		return Vec2{}, err
	}
	v := 0.0
	if len(args) > 1 {
		v, err = parseFloat(args[1])
		if err != nil {
			return Vec2{}, err
		}
	}
	return Vec2{u, v}, nil
}

func parseNormal(args []string) (Vec3, error) {
	if len(args) < 3 {
		return Vec3{}, fmt.Errorf("expected x y z")
	}
	x, err := parseFloat(args[0])
	if err != nil {
		return Vec3{}, err
	}
	y, err := parseFloat(args[1])
	if err != nil {
		return Vec3{}, err
	}
	z, err := parseFloat(args[2])
	if err != nil {
		return Vec3{}, err
	}
	return Vec3{x, y, z}, nil
}

func parseFace(args []string, mesh *Mesh) ([]Ref, error) {
	if len(args) < 3 {
		return nil, fmt.Errorf("expected at least 3 corners")
	}
	refs := make([]Ref, 0, len(args))
	for _, arg := range args {
		ref, err := parseRef(arg, mesh)
		if err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, nil
}

func parseRef(raw string, mesh *Mesh) (Ref, error) {
	parts := strings.Split(raw, "/")
	if len(parts) > 3 || parts[0] == "" {
		return Ref{}, fmt.Errorf("invalid corner %q", raw)
	}
	v, err := resolveIndex(parts[0], len(mesh.Vertices))
	if err != nil {
		return Ref{}, fmt.Errorf("corner %q: %w", raw, err)
	}
	ref := Ref{V: v, VT: -1, VN: -1}
	if len(parts) > 1 && parts[1] != "" {
		ref.VT, err = resolveIndex(parts[1], len(mesh.TexCoords))
		if err != nil {
			return Ref{}, fmt.Errorf("corner %q: texture index: %w", raw, err)
		}
	}
	if len(parts) > 2 && parts[2] != "" {
		ref.VN, err = resolveIndex(parts[2], len(mesh.Normals))
		if err != nil {
			return Ref{}, fmt.Errorf("corner %q: normal index: %w", raw, err)
		}
	}
	return ref, nil
}

func resolveIndex(raw string, count int) (int, error) {
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid index %q", raw)
	}
	if n > 0 {
		if n > count {
			return 0, fmt.Errorf("index %d exceeds count %d", n, count)
		}
		return n - 1, nil
	}
	if n < 0 {
		idx := count + n
		if idx < 0 {
			return 0, fmt.Errorf("relative index %d exceeds count %d", n, count)
		}
		return idx, nil
	}
	return 0, fmt.Errorf("index 0 is invalid")
}

func parseFloat(raw string) (float64, error) {
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", raw)
	}
	return v, nil
}

func lineError(line int, kind string, err error) error {
	return fmt.Errorf("line %d: %s: %w", line, kind, err)
}
