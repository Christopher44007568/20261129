package obj

import (
	"fmt"
	"io"
	"strings"
)

// Write serializes a mesh as a clean, triangulated OBJ.
func Write(w io.Writer, mesh *Mesh) error {
	bw := &errWriter{w: w}
	bw.printf("# OBJ geometry audited and written by objcheck\n")
	if mesh.Name != "" {
		bw.printf("o %s\n", sanitizeName(mesh.Name))
	}
	for _, v := range mesh.Vertices {
		bw.printf("v %s %s %s\n", formatFloat(v.X), formatFloat(v.Y), formatFloat(v.Z))
	}
	for _, uv := range mesh.TexCoords {
		bw.printf("vt %s %s\n", formatFloat(uv.X), formatFloat(uv.Y))
	}
	for _, n := range mesh.Normals {
		bw.printf("vn %s %s %s\n", formatFloat(n.X), formatFloat(n.Y), formatFloat(n.Z))
	}

	var object, group, material, smoothing string
	for _, face := range mesh.Faces {
		if face.Object != object {
			if face.Object != "" {
				bw.printf("o %s\n", sanitizeName(face.Object))
			}
			object = face.Object
		}
		if face.Group != group {
			if face.Group != "" {
				bw.printf("g %s\n", sanitizeName(face.Group))
			}
			group = face.Group
		}
		if face.Material != material {
			if face.Material != "" {
				bw.printf("usemtl %s\n", sanitizeName(face.Material))
			}
			material = face.Material
		}
		if face.Smoothing != smoothing {
			if face.Smoothing != "" {
				bw.printf("s %s\n", sanitizeName(face.Smoothing))
			}
			smoothing = face.Smoothing
		}
		refs := make([]string, len(face.Refs))
		for i, ref := range face.Refs {
			refs[i] = refString(ref)
		}
		bw.printf("f %s\n", strings.Join(refs, " "))
	}
	return bw.err
}

func sanitizeName(name string) string {
	return strings.NewReplacer("\n", " ", "\r", " ").Replace(strings.TrimSpace(name))
}

type errWriter struct {
	w   io.Writer
	err error
}

func (w *errWriter) printf(format string, args ...any) {
	if w.err != nil {
		return
	}
	_, w.err = fmt.Fprintf(w.w, format, args...)
}
