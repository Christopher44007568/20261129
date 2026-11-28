package main

import (
	"fmt"
	"math"
	"sort"
)

// Vec3 is a small vector used by procedural texture nodes.
type Vec3 struct {
	X, Y, Z float64
}

// Sample is the surface location passed to the material graph.
type Sample struct {
	U, V float64
}

// Surface is the evaluated material. The preview renderer consumes these
// values directly, so a healthy graph is visible in the material sphere.
type Surface struct {
	Base      RGB
	Roughness float64
	Metallic  float64
	Emission  float64
}

func (s Surface) Signature() string {
	c := s.Base.Clamp()
	return fmt.Sprintf("%02x%02x%02x/%.8f/%.8f/%.8f",
		int(math.Round(c.R*255)), int(math.Round(c.G*255)), int(math.Round(c.B*255)),
		s.Roughness, s.Metallic, s.Emission)
}

type value struct {
	typ PortType
	f   float64
	c   RGB
	v   Vec3
	m   Surface
}

func floatValue(v float64) value    { return value{typ: TypeFloat, f: v} }
func colorValue(c RGB) value        { return value{typ: TypeColor, c: c} }
func vectorValue(v Vec3) value      { return value{typ: TypeVector, v: v} }
func materialValue(m Surface) value { return value{typ: TypeMaterial, m: m} }

// MaterialProgram is a validated, topologically ordered graph for one output.
type MaterialProgram struct {
	Graph    *Graph
	OutputID string
	order    []*Node
	incoming map[string]map[string]string
}

// CompileMaterial prepares an output for per-pixel evaluation. Invalid
// outputs are rejected; the dashboard deliberately substitutes a diagnostic
// shader instead of leaving the preview empty.
func CompileMaterial(g *Graph, outputID string) (*MaterialProgram, error) {
	report := Analyze(g)
	out := report.Output(outputID)
	if out == nil {
		return nil, fmt.Errorf("unknown material output %q", outputID)
	}
	if !out.Valid {
		return nil, fmt.Errorf("output %q blocked by %s", outputID, out.PreviewMode)
	}
	active := make(map[string]bool, len(out.Active))
	for _, id := range out.Active {
		active[id] = true
	}
	indeg := make(map[string]int, len(out.Active))
	incoming := make(map[string]map[string]string, len(out.Active))
	outgoing := make(map[string][]string, len(out.Active))
	for _, id := range out.Active {
		indeg[id] = 0
		incoming[id] = make(map[string]string)
	}
	for _, e := range g.Edges {
		if !active[e.FromNode] || !active[e.ToNode] {
			continue
		}
		indeg[e.ToNode]++
		incoming[e.ToNode][e.ToPort] = e.FromNode
		outgoing[e.FromNode] = append(outgoing[e.FromNode], e.ToNode)
	}
	var ready []string
	for id, deg := range indeg {
		if deg == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)
	var order []*Node
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		order = append(order, g.Node(id))
		for _, next := range outgoing[id] {
			indeg[next]--
			if indeg[next] == 0 {
				ready = append(ready, next)
				sort.Strings(ready)
			}
		}
	}
	if len(order) != len(out.Active) {
		return nil, fmt.Errorf("output %q contains a cycle", outputID)
	}
	return &MaterialProgram{Graph: g, OutputID: outputID, order: order, incoming: incoming}, nil
}

// Evaluate samples the material graph at one surface location.
func (p *MaterialProgram) Evaluate(s Sample) Surface {
	values := make(map[string]value, len(p.order))
	for _, n := range p.order {
		values[n.ID] = p.evalNode(n, values, s)
	}
	if v, ok := values[p.OutputID]; ok && v.typ == TypeMaterial {
		return v.m
	}
	return Surface{Base: rgb(1, 0, 1), Roughness: 1}
}

func (p *MaterialProgram) input(n *Node, port string, values map[string]value) (value, bool) {
	from, ok := p.incoming[n.ID][port]
	if !ok {
		return value{}, false
	}
	v, ok := values[from]
	return v, ok
}

func (p *MaterialProgram) evalNode(n *Node, values map[string]value, s Sample) value {
	getFloat := func(port string, fallback float64) float64 {
		if v, ok := p.input(n, port, values); ok && v.typ == TypeFloat {
			return v.f
		}
		return fallback
	}
	getColor := func(port string, fallback RGB) RGB {
		if v, ok := p.input(n, port, values); ok && v.typ == TypeColor {
			return v.c
		}
		return fallback
	}
	getVector := func(port string, fallback Vec3) Vec3 {
		if v, ok := p.input(n, port, values); ok && v.typ == TypeVector {
			return v.v
		}
		return fallback
	}
	switch n.Kind {
	case NodeUV:
		return vectorValue(Vec3{X: s.U * 3.1, Y: s.V * 3.1})
	case NodeNoise:
		uv := getVector("Vector", Vec3{X: s.U * 3, Y: s.V * 3})
		scale := n.param("scale", 6)
		return floatValue(fbm(uv.X*scale, uv.Y*scale, 4))
	case NodeVoronoi:
		uv := getVector("Vector", Vec3{X: s.U * 3, Y: s.V * 3})
		scale := n.param("scale", 7)
		return floatValue(voronoi(uv.X*scale, uv.Y*scale))
	case NodeRamp:
		return colorValue(rampColor(n.Group, getFloat("Factor", 0.5)))
	case NodeValue:
		return floatValue(n.param("value", 0.5))
	case NodeMath:
		a := getFloat("A", 0)
		b := getFloat("B", n.param("b", 0.5))
		var result float64
		switch n.Op {
		case "add":
			result = a + b
		case "sub":
			result = a - b
		case "mul":
			result = a * b
		case "pow":
			result = math.Pow(math.Max(a, 0), math.Max(b, 0.001))
		default:
			result = a
		}
		return floatValue(math.Max(0, math.Min(1, result)))
	case NodeClamp:
		v := getFloat("Value", 0)
		return floatValue(math.Max(n.param("min", 0), math.Min(n.param("max", 1), v)))
	case NodePrincipled:
		base := getColor("Base Color", rgb(0.8, 0.8, 0.8))
		rough := math.Max(0.02, math.Min(1, getFloat("Roughness", n.param("roughness", 0.45))))
		metal := math.Max(0, math.Min(1, getFloat("Metallic", n.param("metallic", 0))))
		return materialValue(Surface{
			Base: base, Roughness: rough, Metallic: metal,
			Emission: n.param("emission", 0),
		})
	case NodeOutput:
		if v, ok := p.input(n, "Surface", values); ok {
			return v
		}
	}
	return floatValue(0)
}
