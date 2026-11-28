package main

import (
	"fmt"
	"sort"
	"strings"
)

// IssueKind identifies the validation rule that produced a diagnostic.
type IssueKind string

const (
	IssueCycle    IssueKind = "cycle"
	IssueType     IssueKind = "type"
	IssueMissing  IssueKind = "missing-input"
	IssueTopology IssueKind = "topology"
)

// Issue is one blocking problem attached to a material output.
type Issue struct {
	Kind    IssueKind
	Code    string
	Message string
	Edge    *Edge
	Nodes   []string
}

// CycleGroup is a strongly connected component containing a cycle. Every node
// in Nodes belongs to the same loop and must be marked in the editor.
type CycleGroup struct {
	Nodes []string
	Path  []string
}

// EdgeIssue captures an invalid link and whether it blocks a preview.
type EdgeIssue struct {
	Edge     Edge
	FromType PortType
	ToType   PortType
	Message  string
	Blocking bool
}

// OutputReport is the validation result for one material output.
type OutputReport struct {
	NodeID      string
	Name        string
	Valid       bool
	Active      []string
	Cycles      []CycleGroup
	TypeErrors  []EdgeIssue
	Missing     []Issue
	Topology    []Issue
	PreviewMode string
}

// NodeFlags drive graph coloring.
type NodeFlags struct {
	Reachable bool
	Cycle     bool
	TypeError bool
	Dead      bool
}

// Analysis is the complete topology, type and dead-node audit.
type Analysis struct {
	Graph        *Graph
	Reachable    map[string]bool
	Dead         []string
	CycleGroups  []CycleGroup
	TypeErrors   []EdgeIssue
	Missing      []Issue
	Topology     []Issue
	Outputs      []OutputReport
	Flags        map[string]NodeFlags
	BlockingErrs int
}

func sortedSet(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func containsString(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func uniqueSorted(items []string) []string {
	set := make(map[string]bool, len(items))
	for _, item := range items {
		set[item] = true
	}
	return sortedSet(set)
}

// reachableTo collects every node that can reach one of the requested roots.
func (g *Graph) reachableTo(roots []string) map[string]bool {
	reverse := make(map[string][]string)
	for _, e := range g.Edges {
		reverse[e.ToNode] = append(reverse[e.ToNode], e.FromNode)
	}
	seen := make(map[string]bool)
	stack := append([]string(nil), roots...)
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[id] {
			continue
		}
		seen[id] = true
		stack = append(stack, reverse[id]...)
	}
	return seen
}

// tarjan returns all strongly connected components. Components are sorted for
// deterministic artifacts.
func (g *Graph) tarjan() [][]string {
	adj := make(map[string][]string)
	for _, n := range g.Nodes {
		adj[n.ID] = nil
	}
	for _, e := range g.Edges {
		if g.Node(e.FromNode) != nil && g.Node(e.ToNode) != nil {
			adj[e.FromNode] = append(adj[e.FromNode], e.ToNode)
		}
	}
	for id := range adj {
		sort.Strings(adj[id])
	}

	index := 0
	indices := map[string]int{}
	low := map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	var comps [][]string

	var visit func(string)
	visit = func(v string) {
		indices[v] = index
		low[v] = index
		index++
		stack = append(stack, v)
		onStack[v] = true
		for _, w := range adj[v] {
			if _, seen := indices[w]; !seen {
				visit(w)
				if low[w] < low[v] {
					low[v] = low[w]
				}
			} else if onStack[w] && indices[w] < low[v] {
				low[v] = indices[w]
			}
		}
		if low[v] != indices[v] {
			return
		}
		var comp []string
		for {
			w := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[w] = false
			comp = append(comp, w)
			if w == v {
				break
			}
		}
		comps = append(comps, comp)
	}

	ids := g.nodeIDs()
	for _, id := range ids {
		if _, seen := indices[id]; !seen {
			visit(id)
		}
	}
	for i := range comps {
		sort.Strings(comps[i])
	}
	sort.Slice(comps, func(i, j int) bool { return comps[i][0] < comps[j][0] })
	return comps
}

func (g *Graph) hasSelfLoop(id string) bool {
	for _, e := range g.Edges {
		if e.FromNode == id && e.ToNode == id {
			return true
		}
	}
	return false
}

// cyclePath finds one closed path inside an SCC for readable diagnostics.
func (g *Graph) cyclePath(scc []string) []string {
	member := make(map[string]bool, len(scc))
	for _, id := range scc {
		member[id] = true
	}
	adj := make(map[string][]string)
	for _, e := range g.Edges {
		if member[e.FromNode] && member[e.ToNode] {
			adj[e.FromNode] = append(adj[e.FromNode], e.ToNode)
		}
	}
	for id := range adj {
		sort.Strings(adj[id])
	}
	for _, start := range scc {
		var path []string
		used := make(map[string]bool)
		var walk func(string) bool
		walk = func(v string) bool {
			path = append(path, v)
			used[v] = true
			for _, w := range adj[v] {
				if w == start && len(path) > 1 {
					path = append(path, start)
					return true
				}
				if !used[w] && walk(w) {
					return true
				}
			}
			used[v] = false
			path = path[:len(path)-1]
			return false
		}
		if walk(start) {
			return path
		}
	}
	if g.hasSelfLoop(scc[0]) {
		return []string{scc[0], scc[0]}
	}
	return append(append([]string(nil), scc...), scc[0])
}

func (g *Graph) cycles() []CycleGroup {
	var out []CycleGroup
	for _, comp := range g.tarjan() {
		cyclic := len(comp) > 1
		if !cyclic && g.hasSelfLoop(comp[0]) {
			cyclic = true
		}
		if cyclic {
			out = append(out, CycleGroup{Nodes: comp, Path: g.cyclePath(comp)})
		}
	}
	return out
}

func (g *Graph) topologyIssues() []Issue {
	var issues []Issue
	seenPorts := make(map[string]string)
	for _, e := range g.Edges {
		fromNode, toNode := g.Node(e.FromNode), g.Node(e.ToNode)
		if fromNode == nil || toNode == nil {
			issues = append(issues, Issue{
				Kind: IssueTopology, Code: "DANGLING_EDGE",
				Message: fmt.Sprintf("%s references a missing node", g.edgeKey(e)),
				Edge:    &e, Nodes: []string{e.FromNode, e.ToNode},
			})
			continue
		}
		outPort, okOut := g.output(e.FromNode, e.FromPort)
		inPort, okIn := g.input(e.ToNode, e.ToPort)
		if !okOut || !okIn {
			issues = append(issues, Issue{
				Kind: IssueTopology, Code: "MISSING_PORT",
				Message: fmt.Sprintf("%s references a missing socket", g.edgeKey(e)),
				Edge:    &e, Nodes: []string{e.FromNode, e.ToNode},
			})
			continue
		}
		slot := e.ToNode + "." + e.ToPort
		if prev, exists := seenPorts[slot]; exists {
			issues = append(issues, Issue{
				Kind: IssueTopology, Code: "MULTI_INPUT",
				Message: fmt.Sprintf("%s and %s both drive %s", prev, g.edgeKey(e), slot),
				Edge:    &e, Nodes: []string{e.FromNode, e.ToNode},
			})
		}
		seenPorts[slot] = g.edgeKey(e)
		_ = outPort
		_ = inPort
	}
	return issues
}

func (g *Graph) edgeTypeIssue(e Edge) (EdgeIssue, bool) {
	outPort, okOut := g.output(e.FromNode, e.FromPort)
	inPort, okIn := g.input(e.ToNode, e.ToPort)
	if !okOut || !okIn || outPort.Type == inPort.Type {
		return EdgeIssue{}, false
	}
	msg := fmt.Sprintf("%s.%s (%s) -> %s.%s (%s)",
		e.FromNode, e.FromPort, outPort.Type, e.ToNode, e.ToPort, inPort.Type)
	return EdgeIssue{Edge: e, FromType: outPort.Type, ToType: inPort.Type, Message: msg}, true
}

func (g *Graph) missingInputs(active map[string]bool) []Issue {
	var issues []Issue
	for _, n := range g.Nodes {
		if !active[n.ID] {
			continue
		}
		connected := make(map[string]bool)
		for _, e := range g.Edges {
			if e.ToNode == n.ID {
				connected[e.ToPort] = true
			}
		}
		for _, p := range n.Inputs {
			if p.Required && !connected[p.Name] {
				issues = append(issues, Issue{
					Kind: IssueMissing, Code: "REQUIRED_INPUT",
					Message: fmt.Sprintf("%s.%s (%s) is required", n.ID, p.Name, p.Type),
					Nodes:   []string{n.ID},
				})
			}
		}
	}
	return issues
}

func (g *Graph) outputName(id string) string {
	n := g.Node(id)
	if n == nil {
		return id
	}
	return n.Label
}

func cycleLabel(g *Graph, c CycleGroup) string {
	parts := make([]string, len(c.Path))
	for i, id := range c.Path {
		if n := g.Node(id); n != nil {
			parts[i] = n.Label
		} else {
			parts[i] = id
		}
	}
	return strings.Join(parts, " > ")
}
