package main

import (
	"fmt"
	"sort"
)

// PortType is the value carried by a material node port.
type PortType uint8

const (
	TypeFloat PortType = iota
	TypeColor
	TypeVector
	TypeMaterial
)

func (t PortType) String() string {
	switch t {
	case TypeFloat:
		return "FLOAT"
	case TypeColor:
		return "COLOR"
	case TypeVector:
		return "VECTOR"
	case TypeMaterial:
		return "MATERIAL"
	default:
		return "UNKNOWN"
	}
}

// Port describes one typed socket. Required inputs create diagnostics when
// nothing is connected.
type Port struct {
	Name     string
	Type     PortType
	Required bool
}

// NodeKind selects the evaluator used at preview time.
type NodeKind uint8

const (
	NodeUV NodeKind = iota
	NodeNoise
	NodeRamp
	NodeValue
	NodeMath
	NodeClamp
	NodePrincipled
	NodeOutput
	NodeVoronoi
)

// Node is a material graph node. X/Y are local coordinates in the graph panel.
type Node struct {
	ID      string
	Label   string
	Kind    NodeKind
	Op      string
	Group   string
	X       int
	Y       int
	W       int
	H       int
	Inputs  []Port
	Outputs []Port
	Params  map[string]float64
}

// Edge connects an output socket to an input socket.
type Edge struct {
	FromNode string
	FromPort string
	ToNode   string
	ToPort   string
}

// Graph contains the material nodes, their links and the material outputs.
type Graph struct {
	Nodes   []*Node
	Edges   []Edge
	Outputs []string
	byID    map[string]*Node
}

func (g *Graph) index() {
	g.byID = make(map[string]*Node, len(g.Nodes))
	for _, n := range g.Nodes {
		if n.W == 0 {
			n.W = 138
		}
		if n.H == 0 {
			n.H = 68
		}
		g.byID[n.ID] = n
	}
}

func (g *Graph) Node(id string) *Node {
	if g.byID == nil {
		g.index()
	}
	return g.byID[id]
}

func (g *Graph) input(nodeID, port string) (Port, bool) {
	n := g.Node(nodeID)
	if n == nil {
		return Port{}, false
	}
	for _, p := range n.Inputs {
		if p.Name == port {
			return p, true
		}
	}
	return Port{}, false
}

func (g *Graph) output(nodeID, port string) (Port, bool) {
	n := g.Node(nodeID)
	if n == nil {
		return Port{}, false
	}
	for _, p := range n.Outputs {
		if p.Name == port {
			return p, true
		}
	}
	return Port{}, false
}

func (g *Graph) outgoing(nodeID string) []Edge {
	var out []Edge
	for _, e := range g.Edges {
		if e.FromNode == nodeID {
			out = append(out, e)
		}
	}
	return out
}

func (g *Graph) incoming(nodeID string) []Edge {
	var out []Edge
	for _, e := range g.Edges {
		if e.ToNode == nodeID {
			out = append(out, e)
		}
	}
	return out
}

func floatPort(name string, required bool) Port {
	return Port{Name: name, Type: TypeFloat, Required: required}
}

func colorPort(name string, required bool) Port {
	return Port{Name: name, Type: TypeColor, Required: required}
}

func vectorPort(name string, required bool) Port {
	return Port{Name: name, Type: TypeVector, Required: required}
}

func materialPort(name string) Port {
	return Port{Name: name, Type: TypeMaterial, Required: true}
}

func makeNode(id, label, group string, kind NodeKind, op string, x, y int) *Node {
	n := &Node{ID: id, Label: label, Group: group, Kind: kind, Op: op, X: x, Y: y, Params: map[string]float64{}}
	switch kind {
	case NodeUV:
		n.Outputs = []Port{vectorPort("UV", false)}
	case NodeNoise:
		n.Inputs = []Port{vectorPort("Vector", false), floatPort("Scale", false)}
		n.Outputs = []Port{floatPort("Value", false)}
	case NodeRamp:
		n.Inputs = []Port{floatPort("Factor", true)}
		n.Outputs = []Port{colorPort("Color", false)}
	case NodeValue:
		n.Outputs = []Port{floatPort("Value", false)}
	case NodeMath:
		n.Inputs = []Port{floatPort("A", true), floatPort("B", false)}
		n.Outputs = []Port{floatPort("Value", false)}
	case NodeClamp:
		n.Inputs = []Port{floatPort("Value", true)}
		n.Outputs = []Port{floatPort("Value", false)}
	case NodePrincipled:
		n.Inputs = []Port{
			colorPort("Base Color", true),
			floatPort("Roughness", false),
			floatPort("Metallic", false),
		}
		n.Outputs = []Port{materialPort("BSDF")}
	case NodeOutput:
		n.Inputs = []Port{materialPort("Surface")}
	case NodeVoronoi:
		n.Inputs = []Port{vectorPort("Vector", true)}
		n.Outputs = []Port{floatPort("Distance", false)}
	}
	return n
}

func (n *Node) param(key string, fallback float64) float64 {
	if n.Params == nil {
		return fallback
	}
	if v, ok := n.Params[key]; ok {
		return v
	}
	return fallback
}

func (g *Graph) addEdge(fromNode, fromPort, toNode, toPort string) {
	g.Edges = append(g.Edges, Edge{FromNode: fromNode, FromPort: fromPort, ToNode: toNode, ToPort: toPort})
}

func (g *Graph) copy() *Graph {
	out := &Graph{Outputs: append([]string(nil), g.Outputs...)}
	for _, n := range g.Nodes {
		c := *n
		c.Inputs = append([]Port(nil), n.Inputs...)
		c.Outputs = append([]Port(nil), n.Outputs...)
		c.Params = make(map[string]float64, len(n.Params))
		for k, v := range n.Params {
			c.Params[k] = v
		}
		out.Nodes = append(out.Nodes, &c)
	}
	out.Edges = append([]Edge(nil), g.Edges...)
	out.index()
	return out
}

func (g *Graph) nodeIDs() []string {
	ids := make([]string, 0, len(g.Nodes))
	for _, n := range g.Nodes {
		ids = append(ids, n.ID)
	}
	sort.Strings(ids)
	return ids
}

func (g *Graph) edgeKey(e Edge) string {
	return fmt.Sprintf("%s.%s>%s.%s", e.FromNode, e.FromPort, e.ToNode, e.ToPort)
}
