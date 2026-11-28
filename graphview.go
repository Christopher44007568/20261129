package main

import "math"

func (g *Graph) nodeOrigin(n *Node) (float64, float64) {
	return float64(graphOriginX + n.X), float64(graphOriginY + n.Y)
}

func portPoints(n *Node, inputs bool) map[string][2]float64 {
	x0, y0 := float64(graphOriginX+n.X), float64(graphOriginY+n.Y)
	ports := n.Outputs
	x := x0 + float64(n.W)
	if inputs {
		ports = n.Inputs
		x = x0
	}
	out := make(map[string][2]float64, len(ports))
	for i, p := range ports {
		y := y0 + float64(n.H)/2
		if len(ports) == 2 {
			y = y0 + 24 + float64(i)*20
		} else if len(ports) >= 3 {
			step := 16.0
			start := y0 + (float64(n.H)-step*float64(len(ports)-1))/2
			y = start + float64(i)*step
		}
		out[p.Name] = [2]float64{x, y}
	}
	return out
}

func (g *Graph) drawEdge(c *Canvas, e Edge, a *Analysis, typeKeys, loopKeys map[string]bool) {
	from, to := g.Node(e.FromNode), g.Node(e.ToNode)
	if from == nil || to == nil {
		return
	}
	p0, ok0 := portPoints(from, false)[e.FromPort]
	p3, ok3 := portPoints(to, true)[e.ToPort]
	if !ok0 || !ok3 {
		return
	}
	dx := math.Max(34, math.Abs(p3[0]-p0[0])*0.45)
	p1 := [2]float64{p0[0] + dx, p0[1]}
	p2 := [2]float64{p3[0] - dx, p3[1]}
	key := g.edgeKey(e)
	ff, tf := a.Flags[e.FromNode], a.Flags[e.ToNode]
	color, width, dash, tag := colGreen, 1.65, 0.0, ""
	switch {
	case ff.Dead || tf.Dead:
		color, width, dash = colDead.WithAlpha(135), 1.25, 7
	case typeKeys[key]:
		color, width, tag = colAmber, 2.1, "!"
		c.Bezier(p0, p1, p2, p3, 5.5, colAmber.WithAlpha(24), 0)
	case ff.Cycle && tf.Cycle:
		color, width = colRed, 2.0
		c.Bezier(p0, p1, p2, p3, 5.5, colRed.WithAlpha(30), 0)
		if loopKeys[key] {
			tag = "!"
		}
	case ff.Cycle || tf.Cycle:
		color, width = colRed.WithAlpha(170), 1.45
	default:
		color = colGreen.WithAlpha(150)
	}
	c.Bezier(p0, p1, p2, p3, width, color, dash)
	if dash == 0 {
		q0 := bezierPoint(p0, p1, p2, p3, 0.94)
		q1 := bezierPoint(p0, p1, p2, p3, 0.985)
		angle := math.Atan2(p3[1]-q0[1], p3[0]-q0[0])
		_ = q1
		for _, sign := range []float64{-1, 1} {
			ax := p3[0] - math.Cos(angle-sign*0.58)*7
			ay := p3[1] - math.Sin(angle-sign*0.58)*7
			c.Line(p3[0], p3[1], ax, ay, width, color)
		}
	}
	if tag != "" {
		mid := bezierPoint(p0, p1, p2, p3, 0.5)
		c.Circle(mid[0], mid[1], 8.5, rgba(7, 10, 14, 245))
		c.Ring(mid[0], mid[1], 8.5, 1.6, color)
		c.TextCentered(int(mid[0]), int(mid[1])-3, 1, color, tag)
	}
}

func (g *Graph) drawPorts(c *Canvas, n *Node, accent RGBA) {
	dead := accent == colDead
	for _, p := range n.Inputs {
		pos := portPoints(n, true)[p.Name]
		color := portColor(p.Type)
		if dead {
			color = colDead
		}
		drawDot(c, pos[0], pos[1], 2.7, color)
	}
	for _, p := range n.Outputs {
		pos := portPoints(n, false)[p.Name]
		color := portColor(p.Type)
		if dead {
			color = colDead
		}
		drawDot(c, pos[0], pos[1], 2.7, color)
	}
}

func outputModeFor(a *Analysis, nodeID string) string {
	for _, out := range a.Outputs {
		if out.NodeID == nodeID {
			return out.PreviewMode
		}
	}
	return ""
}

func (g *Graph) drawNode(c *Canvas, n *Node, a *Analysis) {
	x, y := g.nodeOrigin(n)
	w, h := float64(n.W), float64(n.H)
	flags := a.Flags[n.ID]
	accent, state := colGreen, ""
	switch {
	case flags.Dead:
		accent, state = colDead, "DEAD"
	case flags.Cycle:
		accent, state = colRed, "CYCLE"
	case flags.TypeError:
		accent, state = colAmber, "TYPE"
	case n.Kind == NodeOutput:
		accent, state = modeAccent(outputModeFor(a, n.ID)), ""
	}
	fill := colNode
	if flags.Dead {
		fill = hexRGBA("#10161d")
	}
	c.RoundRect(x+2, y+3, w, h, 10, rgba(0, 0, 0, 110))
	if flags.Cycle || flags.TypeError {
		c.StrokeRoundRect(x, y, w, h, 10, 5, accent.WithAlpha(25))
	}
	c.RoundRect(x, y, w, h, 10, fill)
	border := accent
	if !flags.Dead && !flags.Cycle && !flags.TypeError && state == "" {
		border = accent.WithAlpha(130)
	}
	c.StrokeRoundRect(x, y, w, h, 10, 1.35, border)
	top := accent
	if flags.Dead {
		top = colDead.WithAlpha(130)
	}
	c.RoundRect(x+8, y+1.5, w-16, 2.5, 1.2, top)

	groupColor := colGreen
	switch n.Group {
	case "B":
		groupColor = colRed
	case "C":
		groupColor = colAmber
	case "D":
		groupColor = colDead
	}
	c.Text(int(x+8), int(y+7), 1, groupColor, n.Group)
	if state != "" {
		bg := rgba(8, 11, 15, 235)
		drawTag(c, int(x+w)-TextWidth(state, 1)-21, int(y+5), state, accent, bg)
	}
	labelColor := colText
	if flags.Dead {
		labelColor = colMuted
	}
	labelScale := 2
	if TextWidth(n.Label, labelScale) > n.W-16 {
		labelScale = 1
	}
	c.Text(int(x+8), int(y+21), labelScale, labelColor, n.Label)
	c.Text(int(x+8), int(y+41), 1, colDim, kindLabel(n))
	instream := len(n.Inputs)
	outstream := len(n.Outputs)
	c.Text(int(x+8), int(y+55), 1, colDim, "IN "+itoa(instream)+" / OUT "+itoa(outstream))
	g.drawPorts(c, n, accent)
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}

func (g *Graph) drawGraphPanel(c *Canvas, a *Analysis) {
	drawPanel(c, graphPanelX, graphPanelY, graphPanelW, graphPanelH, colPanel)
	c.Text(graphPanelX+22, graphPanelY+17, 3, colText, "NODE GRAPH")
	c.Text(graphPanelX+22, graphPanelY+47, 1, colMuted, "TOPOLOGY / PORT TYPES / REACHABILITY")

	legend := []struct {
		label string
		color RGBA
	}{
		{"VALID", colGreen},
		{"CYCLE", colRed},
		{"TYPE", colAmber},
		{"DEAD", colDead},
	}
	legendX := graphPanelX + graphPanelW - 22 - 4*112
	for i, item := range legend {
		x := legendX + i*112
		drawDot(c, float64(x+3), float64(graphPanelY+27), 3, item.color)
		c.Text(x+12, graphPanelY+24, 1, colMuted, item.label)
	}
	c.Line(graphPanelX+20, graphPanelY+68, graphPanelX+graphPanelW-20, graphPanelY+68, 1, colLine)

	for gy := graphPanelY + 84; gy < graphPanelY+graphPanelH-38; gy += 26 {
		for gx := graphPanelX + 18; gx < graphPanelX+graphPanelW-18; gx += 26 {
			c.FillRect(float64(gx), float64(gy), 1, 1, colGrid)
		}
	}

	typeKeys := make(map[string]bool)
	for _, e := range a.TypeErrors {
		if e.Blocking {
			typeKeys[g.edgeKey(e.Edge)] = true
		}
	}
	loopKeys := make(map[string]bool)
	for _, group := range a.CycleGroups {
		if len(group.Path) < 2 {
			continue
		}
		from, to := group.Path[len(group.Path)-2], group.Path[len(group.Path)-1]
		for _, e := range g.Edges {
			if e.FromNode == from && e.ToNode == to {
				loopKeys[g.edgeKey(e)] = true
			}
		}
	}
	for _, e := range g.Edges {
		g.drawEdge(c, e, a, typeKeys, loopKeys)
	}

	laneStatus := map[string]struct {
		text  string
		color RGBA
	}{
		"A": {"6 NODES / VERIFIED", colGreen},
		"B": {"SCC 3 / 3 MARKED", colRed},
		"C": {"1 COLOR -> FLOAT", colAmber},
		"D": {"3 UNREACHABLE", colDead},
	}
	for _, group := range []string{"A", "B", "C", "D"} {
		var laneNodes []*Node
		minY := 1 << 30
		for _, n := range g.Nodes {
			if n.Group == group {
				laneNodes = append(laneNodes, n)
				if n.Y < minY {
					minY = n.Y
				}
			}
		}
		if len(laneNodes) == 0 {
			continue
		}
		labelY := graphOriginY + minY - 26
		status := laneStatus[group]
		c.Text(graphOriginX, labelY, 1, status.color, g.laneName(group))
		badgeW := TextWidth(status.text, 1) + 16
		c.RoundRect(
			float64(graphPanelX+graphPanelW-22-badgeW), float64(labelY-5),
			float64(badgeW), 16, 5, rgba(7, 10, 14, 230))
		c.TextRight(graphPanelX+graphPanelW-30, labelY+2, 1, status.color, status.text)
	}
	var deadMinX, deadMinY, deadMaxX, deadMaxY int
	deadMinX, deadMinY = 1<<30, 1<<30
	for _, n := range g.Nodes {
		if n.Group != "D" {
			continue
		}
		x0, y0 := graphOriginX+n.X, graphOriginY+n.Y
		if x0 < deadMinX {
			deadMinX = x0
		}
		if y0 < deadMinY {
			deadMinY = y0
		}
		if x0+n.W > deadMaxX {
			deadMaxX = x0 + n.W
		}
		if y0+n.H > deadMaxY {
			deadMaxY = y0 + n.H
		}
	}
	if deadMaxX > deadMinX {
		c.StrokeRoundRect(
			float64(deadMinX-12), float64(deadMinY-12),
			float64(deadMaxX-deadMinX+24), float64(deadMaxY-deadMinY+24),
			16, 1, colDead.WithAlpha(52))
	}
	for _, n := range g.Nodes {
		g.drawNode(c, n, a)
	}
	c.Text(graphPanelX+22, graphPanelY+graphPanelH-23, 1, colDim,
		"TARJAN SCC / EVERY MEMBER OF A LOOP IS MARKED")
	typeLegend := []struct {
		label string
		typ   PortType
	}{
		{"FLOAT", TypeFloat},
		{"COLOR", TypeColor},
		{"VECTOR", TypeVector},
		{"MATERIAL", TypeMaterial},
	}
	typeX := graphPanelX + 390
	c.Text(typeX, graphPanelY+graphPanelH-23, 1, colDim, "PORT TYPES")
	typeX += 75
	for _, item := range typeLegend {
		drawDot(c, float64(typeX), float64(graphPanelY+graphPanelH-20), 2.5, portColor(item.typ))
		c.Text(typeX+8, graphPanelY+graphPanelH-23, 1, colMuted, item.label)
		typeX += TextWidth(item.label, 1) + 30
	}
}
