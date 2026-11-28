package main

import (
	"fmt"
	"math"
)

type Severity int

const (
	SevInfo Severity = iota
	SevWarning
	SevError
)

type Issue struct {
	Code    string // short tag, e.g. "NRM", "UV", "MAT", "SCALE"
	Sev     Severity
	Message string
}

type Status int

const (
	StatusOK Status = iota
	StatusWarning
	StatusError
)

func statusOf(issues []Issue) Status {
	s := StatusOK
	for _, is := range issues {
		switch is.Sev {
		case SevError:
			return StatusError
		case SevWarning:
			s = StatusWarning
		}
	}
	return s
}

// Validate runs geometry, normal, UV, material and scale checks.
func Validate(a Asset) []Issue {
	var issues []Issue
	m := a.Mesh

	if len(m.Verts) == 0 || len(m.Faces) == 0 {
		return []Issue{{"GEO", SevError, "empty mesh"}}
	}

	// --- normals ---
	if len(m.Normals) == 0 {
		issues = append(issues, Issue{"NRM", SevError, "missing vertex normals"})
	} else {
		zero, nonUnit, flipped := 0, 0, 0
		faceN := make([]Vec3, len(m.Faces))
		for i, f := range m.Faces {
			e1 := m.Verts[f[1]].Sub(m.Verts[f[0]])
			e2 := m.Verts[f[2]].Sub(m.Verts[f[0]])
			faceN[i] = e1.Cross(e2).Norm()
		}
		for _, n := range m.Normals {
			l := n.Len()
			if l < 1e-6 {
				zero++
				continue
			}
			if math.Abs(l-1) > 0.05 {
				nonUnit++
			}
		}
		// flipped: vertex normal opposes every adjacent face normal
		adj := make([]Vec3, len(m.Verts))
		for i, f := range m.Faces {
			for _, vi := range f {
				adj[vi] = adj[vi].Add(faceN[i])
			}
		}
		for vi, n := range m.Normals {
			if n.Len() > 1e-6 && adj[vi].Len() > 1e-6 && n.Dot(adj[vi].Norm()) < -0.3 {
				flipped++
			}
		}
		if zero > 0 {
			issues = append(issues, Issue{"NRM", SevError, fmt.Sprintf("%d zero-length normals", zero)})
		}
		if flipped > 0 {
			issues = append(issues, Issue{"NRM", SevError, fmt.Sprintf("%d flipped normals", flipped)})
		}
		if nonUnit > 0 {
			issues = append(issues, Issue{"NRM", SevWarning, fmt.Sprintf("%d non-unit normals", nonUnit)})
		}
	}

	// --- UVs ---
	if len(m.UVs) == 0 {
		issues = append(issues, Issue{"UV", SevError, "missing UV set"})
	} else {
		outOfRange, degenerate := 0, 0
		for _, uv := range m.UVs {
			if uv.X < -0.001 || uv.X > 1.001 || uv.Y < -0.001 || uv.Y > 1.001 {
				outOfRange++
			}
		}
		for _, f := range m.Faces {
			a, b, c := m.UVs[f[0]], m.UVs[f[1]], m.UVs[f[2]]
			area := (b.X-a.X)*(c.Y-a.Y) - (c.X-a.X)*(b.Y-a.Y)
			if math.Abs(area) < 1e-10 {
				degenerate++
			}
		}
		if outOfRange > 0 {
			issues = append(issues, Issue{"UV", SevWarning, fmt.Sprintf("%d UVs outside [0,1]", outOfRange)})
		}
		if degenerate > 0 {
			issues = append(issues, Issue{"UV", SevError, fmt.Sprintf("%d degenerate UV triangles", degenerate)})
		}
	}

	// --- material ---
	if !m.Mat.Present {
		issues = append(issues, Issue{"MAT", SevError, "missing material"})
	}

	// --- scale plausibility ---
	if a.MaxDimMeters <= 0 {
		issues = append(issues, Issue{"SCALE", SevError, "non-positive bounding size"})
	} else if a.MaxDimMeters < 0.05 || a.MaxDimMeters > 50 {
		issues = append(issues, Issue{"SCALE", SevWarning,
			fmt.Sprintf("unusual size %.2fm", a.MaxDimMeters)})
	}

	return issues
}
