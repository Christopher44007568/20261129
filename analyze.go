package main

// Analyze validates topology, port types and reachability for every material
// output. It is intentionally independent from rendering so the editor can use
// the same result for badges, diagnostics and preview fallback selection.
func Analyze(g *Graph) *Analysis {
	g.index()
	result := &Analysis{
		Graph:     g,
		Reachable: g.reachableTo(g.Outputs),
		Flags:     make(map[string]NodeFlags, len(g.Nodes)),
	}

	for _, n := range g.Nodes {
		if !result.Reachable[n.ID] {
			result.Dead = append(result.Dead, n.ID)
		}
	}
	sortStrings(result.Dead)

	result.CycleGroups = g.cycles()
	cycleNodes := make(map[string]bool)
	for _, c := range result.CycleGroups {
		for _, id := range c.Nodes {
			cycleNodes[id] = true
		}
	}

	result.Topology = g.topologyIssues()
	for _, e := range g.Edges {
		if issue, ok := g.edgeTypeIssue(e); ok {
			issue.Blocking = result.Reachable[e.ToNode]
			result.TypeErrors = append(result.TypeErrors, issue)
		}
	}
	result.Missing = g.missingInputs(result.Reachable)

	for _, n := range g.Nodes {
		flags := NodeFlags{
			Reachable: result.Reachable[n.ID],
			Cycle:     cycleNodes[n.ID],
			Dead:      !result.Reachable[n.ID],
		}
		for _, e := range result.TypeErrors {
			if e.Blocking && (e.Edge.FromNode == n.ID || e.Edge.ToNode == n.ID) {
				flags.TypeError = true
			}
		}
		result.Flags[n.ID] = flags
	}

	for _, outputID := range g.Outputs {
		activeMap := g.reachableTo([]string{outputID})
		report := OutputReport{
			NodeID: outputID,
			Name:   g.outputName(outputID),
			Active: sortedSet(activeMap),
			Valid:  true,
		}
		for _, c := range result.CycleGroups {
			relevant := false
			for _, id := range c.Nodes {
				if activeMap[id] {
					relevant = true
					break
				}
			}
			if relevant {
				report.Cycles = append(report.Cycles, c)
			}
		}
		for _, e := range result.TypeErrors {
			if activeMap[e.Edge.FromNode] && activeMap[e.Edge.ToNode] {
				report.TypeErrors = append(report.TypeErrors, e)
			}
		}
		for _, issue := range result.Missing {
			if len(issue.Nodes) == 0 || activeMap[issue.Nodes[0]] {
				report.Missing = append(report.Missing, issue)
			}
		}
		for _, issue := range result.Topology {
			if issue.Edge == nil || activeMap[issue.Edge.ToNode] {
				report.Topology = append(report.Topology, issue)
			}
		}

		outputNode := g.Node(outputID)
		if outputNode == nil || outputNode.Kind != NodeOutput {
			report.Topology = append(report.Topology, Issue{
				Kind: IssueTopology, Code: "INVALID_OUTPUT",
				Message: "material output node is missing or has the wrong kind",
				Nodes:   []string{outputID},
			})
		}
		if len(report.Cycles) > 0 {
			report.PreviewMode = "diagnostic-cycle"
		} else if len(report.TypeErrors) > 0 {
			report.PreviewMode = "diagnostic-type"
		} else if len(report.Missing) > 0 {
			report.PreviewMode = "diagnostic-missing"
		} else if len(report.Topology) > 0 {
			report.PreviewMode = "diagnostic-topology"
		} else {
			report.PreviewMode = "valid"
		}
		report.Valid = report.PreviewMode == "valid"
		if !report.Valid {
			result.BlockingErrs++
		}
		result.Outputs = append(result.Outputs, report)
	}
	return result
}

func (a *Analysis) Output(id string) *OutputReport {
	for i := range a.Outputs {
		if a.Outputs[i].NodeID == id {
			return &a.Outputs[i]
		}
	}
	return nil
}

func (a *Analysis) CycleForOutput(id string) *CycleGroup {
	for _, out := range a.Outputs {
		if out.NodeID == id && len(out.Cycles) > 0 {
			c := out.Cycles[0]
			return &c
		}
	}
	return nil
}

func (a *Analysis) FirstTypeError(id string) *EdgeIssue {
	for _, out := range a.Outputs {
		if out.NodeID == id && len(out.TypeErrors) > 0 {
			e := out.TypeErrors[0]
			return &e
		}
	}
	return nil
}

// PruneDead removes every node that cannot reach a material output. It returns
// a fresh graph and the removed IDs, leaving the source graph untouched.
func PruneDead(g *Graph) (*Graph, []string) {
	report := Analyze(g)
	dead := make(map[string]bool, len(report.Dead))
	for _, id := range report.Dead {
		dead[id] = true
	}
	out := &Graph{Outputs: append([]string(nil), g.Outputs...)}
	for _, n := range g.Nodes {
		if dead[n.ID] {
			continue
		}
		c := *n
		c.Inputs = append([]Port(nil), n.Inputs...)
		c.Outputs = append([]Port(nil), n.Outputs...)
		c.Params = make(map[string]float64, len(n.Params))
		for k, v := range n.Params {
			c.Params[k] = v
		}
		out.Nodes = append(out.Nodes, &c)
	}
	for _, e := range g.Edges {
		if !dead[e.FromNode] && !dead[e.ToNode] {
			out.Edges = append(out.Edges, e)
		}
	}
	out.index()
	return out, append([]string(nil), report.Dead...)
}
