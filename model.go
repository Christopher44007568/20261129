package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Influence is one (bone, weight) pair affecting a vertex.
type Influence struct {
	Bone   int     `json:"bone"`
	Weight float64 `json:"weight"`
}

type Vertex struct {
	Pos        Vec3        `json:"pos"`
	Influences []Influence `json:"influences"`
}

// Bone stores a local bind transform (translation + optional axis-angle
// rotation) and a parent index (-1 for roots).
type Bone struct {
	Name      string  `json:"name"`
	Parent    int     `json:"parent"`
	Translate Vec3    `json:"translate"`
	RotAxis   Vec3    `json:"rotAxis,omitempty"`
	RotAngle  float64 `json:"rotAngle,omitempty"` // radians
}

// PoseRotation rotates one bone (local, applied after its bind rotation).
type PoseRotation struct {
	Bone  int     `json:"bone"`
	Axis  Vec3    `json:"axis"`
	Angle float64 `json:"angle"` // radians
}

type Pose struct {
	Name      string         `json:"name"`
	Rotations []PoseRotation `json:"rotations"`
}

type Model struct {
	Bones    []Bone          `json:"bones"`
	Vertices []Vertex        `json:"vertices"`
	Faces    [][3]int        `json:"faces"`
	Poses    map[string]Pose `json:"poses,omitempty"`
}

func LoadModel(path string) (*Model, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m Model
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := m.sanity(); err != nil {
		return nil, err
	}
	return &m, nil
}

func (m *Model) Save(path string) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (m *Model) sanity() error {
	for i, b := range m.Bones {
		if b.Parent >= i {
			return fmt.Errorf("bone %d (%s): parent %d must be an earlier bone or -1", i, b.Name, b.Parent)
		}
		if b.Parent < -1 {
			return fmt.Errorf("bone %d (%s): invalid parent %d", i, b.Name, b.Parent)
		}
	}
	for i, f := range m.Faces {
		for _, vi := range f {
			if vi < 0 || vi >= len(m.Vertices) {
				return fmt.Errorf("face %d: vertex index %d out of range", i, vi)
			}
		}
	}
	for name, p := range m.Poses {
		for _, r := range p.Rotations {
			if r.Bone < 0 || r.Bone >= len(m.Bones) {
				return fmt.Errorf("pose %s: bone index %d out of range", name, r.Bone)
			}
		}
	}
	return nil
}

// BindLocal returns the bone's local bind matrix.
func (b Bone) BindLocal() Mat4 {
	t := Translate(b.Translate[0], b.Translate[1], b.Translate[2])
	if b.RotAngle != 0 {
		return t.Mul(RotateAxis(b.RotAxis, b.RotAngle))
	}
	return t
}

// BindGlobals computes world-space bind matrices for all bones.
func (m *Model) BindGlobals() []Mat4 {
	g := make([]Mat4, len(m.Bones))
	for i, b := range m.Bones {
		l := b.BindLocal()
		if b.Parent >= 0 {
			g[i] = g[b.Parent].Mul(l)
		} else {
			g[i] = l
		}
	}
	return g
}
