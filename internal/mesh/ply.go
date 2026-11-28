package mesh

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"vcolorcheck/internal/colorspace"
)

// plyProp describes one vertex property column.
type plyProp struct {
	name string
	kind string // float, uchar, int
}

// ParsePLY reads an ASCII PLY stream. Only ASCII encoding is supported;
// binary PLY is rejected with a clear error rather than misinterpreted.
func ParsePLY(r io.Reader, name string) (*Mesh, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	if !sc.Scan() || strings.TrimSpace(sc.Text()) != "ply" {
		return nil, fmt.Errorf("%s: not a PLY stream (missing magic)", name)
	}

	m := &Mesh{Name: name, ColorSpace: colorspace.Unknown}
	var vertexProps []plyProp
	vertexCount, faceCount := 0, 0
	faceCountType, faceItemType := "uchar", "int"
	headerDone := false

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if line == "end_header" {
			headerDone = true
			break
		}
		f := strings.Fields(line)
		switch f[0] {
		case "format":
			if len(f) < 2 || f[1] != "ascii" {
				return nil, fmt.Errorf("%s: only ASCII PLY is supported, got %q", name, line)
			}
		case "comment":
			if len(f) >= 2 && strings.EqualFold(f[1], "colorspace") && len(f) >= 3 {
				m.Declared = f[2]
				m.ColorSpace = colorspace.Parse(f[2])
			}
		case "element":
			if len(f) < 3 {
				continue
			}
			n, err := strconv.Atoi(f[2])
			if err != nil {
				return nil, fmt.Errorf("%s: bad element count: %w", name, err)
			}
			switch f[1] {
			case "vertex":
				vertexCount = n
			case "face":
				faceCount = n
			}
		case "property":
			if len(f) < 3 {
				continue
			}
			if f[1] == "list" {
				// property list <countType> <itemType> vertex_indices
				if len(f) >= 5 {
					faceCountType, faceItemType = f[2], f[3]
				}
				continue
			}
			vertexProps = append(vertexProps, plyProp{kind: f[1], name: f[2]})
		}
	}
	if !headerDone {
		return nil, fmt.Errorf("%s: truncated header", name)
	}
	if vertexCount == 0 {
		return nil, fmt.Errorf("%s: no vertex element declared", name)
	}

	m.Vertices = make([]Vertex, 0, vertexCount)
	for i := 0; i < vertexCount; i++ {
		if !sc.Scan() {
			return nil, fmt.Errorf("%s: expected %d vertices, got %d", name, vertexCount, i)
		}
		fields := strings.Fields(sc.Text())
		v, err := parseVertex(fields, vertexProps)
		if err != nil {
			return nil, fmt.Errorf("%s vertex %d: %w", name, i, err)
		}
		m.Vertices = append(m.Vertices, v)
	}

	if faceCount > 0 {
		m.Faces = make([][3]int, 0, faceCount)
		for i := 0; i < faceCount; i++ {
			if !sc.Scan() {
				return nil, fmt.Errorf("%s: expected %d faces, got %d", name, faceCount, i)
			}
			fields := strings.Fields(sc.Text())
			idx, err := parseFace(fields, faceCountType, faceItemType)
			if err != nil {
				return nil, fmt.Errorf("%s face %d: %w", name, i, err)
			}
			m.Faces = append(m.Faces, idx)
		}
	}

	for _, p := range vertexProps {
		switch strings.ToLower(p.name) {
		case "alpha", "a":
			m.HasAlpha = true
		}
	}
	return m, sc.Err()
}

func parseVertex(fields []string, props []plyProp) (Vertex, error) {
	var v Vertex
	v.A = 1
	if len(fields) < len(props) {
		return v, fmt.Errorf("short vertex row: %d fields, want %d", len(fields), len(props))
	}
	for i, p := range props {
		raw, err := strconv.ParseFloat(fields[i], 64)
		if err != nil {
			// Preserve non-finite tokens when the scanner tolerates them.
			switch fields[i] {
			case "nan", "NaN":
				raw = math.NaN()
			case "inf", "+inf":
				raw = math.Inf(1)
			case "-inf":
				raw = math.Inf(-1)
			default:
				return v, fmt.Errorf("property %s: %w", p.name, err)
			}
		}
		if p.kind == "uchar" || p.kind == "uint8" {
			raw /= 255.0
		}
		switch strings.ToLower(p.name) {
		case "x":
			v.X = raw
		case "y":
			v.Y = raw
		case "z":
			v.Z = raw
		case "red", "r", "diffuse_red":
			v.R = raw
		case "green", "g", "diffuse_green":
			v.G = raw
		case "blue", "b", "diffuse_blue":
			v.B = raw
		case "alpha", "a", "diffuse_alpha":
			v.A = raw
		}
	}
	return v, nil
}

func parseFace(fields []string, countType, itemType string) ([3]int, error) {
	var idx [3]int
	if len(fields) < 1 {
		return idx, fmt.Errorf("empty face row")
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil {
		return idx, fmt.Errorf("face list count: %w", err)
	}
	if n != 3 {
		return idx, fmt.Errorf("only triangles supported, face has %d vertices", n)
	}
	if len(fields) < 1+n {
		return idx, fmt.Errorf("short face row: %d fields, want %d", len(fields), 1+n)
	}
	for i := 0; i < n; i++ {
		v, err := strconv.Atoi(fields[1+i])
		if err != nil {
			return idx, fmt.Errorf("face index: %w", err)
		}
		idx[i] = v
	}
	_ = countType
	_ = itemType
	return idx, nil
}
