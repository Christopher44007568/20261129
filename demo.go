package main

import "sort"

// MaterialCase ties a graph output to its preview card metadata.
type MaterialCase struct {
	OutputID string
	Title    string
	Subtitle string
}

var demoMaterialCases = []MaterialCase{
	{OutputID: "outA", Title: "GLAZED CLAY", Subtitle: "CERAMIC / VALID SUBGRAPH"},
	{OutputID: "outB", Title: "ORBITAL METAL", Subtitle: "METAL / TOPOLOGY LOOP"},
	{OutputID: "outC", Title: "WOVEN FABRIC", Subtitle: "CLOTH / PORT CONFLICT"},
}

func sortStrings(items []string) {
	sort.Strings(items)
}

// demoGraph intentionally mixes healthy, cyclic, mistyped and unreachable
// regions. The dead island contains no path to any output.
func demoGraph() *Graph {
	const (
		rowA = 95
		rowB = 275
		rowC = 455
		rowD = 635
	)
	cols := []int{20, 178, 336, 494, 652, 810, 968}

	nodes := []*Node{
		makeNode("uvA", "UV MAP", "A", NodeUV, "", cols[0], rowA),
		makeNode("noiseA", "NOISE", "A", NodeNoise, "", cols[1], rowA),
		makeNode("rampA", "CLAY RAMP", "A", NodeRamp, "", cols[2], rowA),
		makeNode("roughA", "ROUGHNESS", "A", NodeValue, "", cols[3], rowA),
		makeNode("principledA", "PRINCIPLED", "A", NodePrincipled, "", cols[4], rowA),
		makeNode("outA", "OUTPUT A", "A", NodeOutput, "", cols[5], rowA),

		makeNode("noiseB", "NOISE B", "B", NodeNoise, "", cols[0], rowB),
		makeNode("mathAdd", "MATH ADD", "B", NodeMath, "add", cols[1], rowB),
		makeNode("mathPow", "MATH POW", "B", NodeMath, "pow", cols[2], rowB),
		makeNode("clampB", "CLAMP", "B", NodeClamp, "", cols[3], rowB),
		makeNode("rampB", "METAL RAMP", "B", NodeRamp, "", cols[4], rowB),
		makeNode("principledB", "PRINCIPLED", "B", NodePrincipled, "", cols[5], rowB),
		makeNode("outB", "OUTPUT B", "B", NodeOutput, "", cols[6], rowB),

		makeNode("noiseC", "NOISE C", "C", NodeNoise, "", cols[0], rowC),
		makeNode("rampC", "CLOTH RAMP", "C", NodeRamp, "", cols[1], rowC),
		makeNode("principledC", "PRINCIPLED", "C", NodePrincipled, "", cols[2], rowC),
		makeNode("outC", "OUTPUT C", "C", NodeOutput, "", cols[3], rowC),

		makeNode("voronoiD", "VORONOI", "D", NodeVoronoi, "", 700, rowD),
		makeNode("rampD", "DEAD RAMP", "D", NodeRamp, "", 858, rowD),
		makeNode("valueD", "UNUSED", "D", NodeValue, "", 1016, rowD),
	}

	g := &Graph{Nodes: nodes, Outputs: []string{"outA", "outB", "outC"}}
	g.addEdge("uvA", "UV", "noiseA", "Vector")
	g.addEdge("noiseA", "Value", "rampA", "Factor")
	g.addEdge("rampA", "Color", "principledA", "Base Color")
	g.addEdge("roughA", "Value", "principledA", "Roughness")
	g.addEdge("principledA", "BSDF", "outA", "Surface")

	g.addEdge("noiseB", "Value", "mathAdd", "A")
	g.addEdge("mathAdd", "Value", "mathPow", "A")
	g.addEdge("mathPow", "Value", "clampB", "Value")
	g.addEdge("clampB", "Value", "mathAdd", "B")
	g.addEdge("mathPow", "Value", "rampB", "Factor")
	g.addEdge("rampB", "Color", "principledB", "Base Color")
	g.addEdge("principledB", "BSDF", "outB", "Surface")

	g.addEdge("noiseC", "Value", "rampC", "Factor")
	g.addEdge("rampC", "Color", "principledC", "Base Color")
	g.addEdge("rampC", "Color", "principledC", "Roughness")
	g.addEdge("principledC", "BSDF", "outC", "Surface")

	g.addEdge("voronoiD", "Distance", "rampD", "Factor")
	g.index()

	g.Node("noiseA").Params["scale"] = 4.6
	g.Node("noiseB").Params["scale"] = 5.4
	g.Node("noiseC").Params["scale"] = 11.0
	g.Node("roughA").Params["value"] = 0.27
	g.Node("mathAdd").Params["b"] = 0.35
	g.Node("mathPow").Params["b"] = 1.7
	g.Node("clampB").Params["min"] = 0.0
	g.Node("clampB").Params["max"] = 1.0
	g.Node("valueD").Params["value"] = 0.72
	return g
}

func materialCaseFor(outputID string) MaterialCase {
	for _, c := range demoMaterialCases {
		if c.OutputID == outputID {
			return c
		}
	}
	return MaterialCase{OutputID: outputID, Title: outputID, Subtitle: "MATERIAL"}
}
