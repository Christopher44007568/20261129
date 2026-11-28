package main

import (
	"fmt"
	"image"
)

func drawHeader(c *Canvas, a *Analysis) {
	c.FillRect(36, 20, 94, 2, colGreen)
	c.FillRect(136, 20, 94, 2, colRed)
	c.FillRect(236, 20, 94, 2, colAmber)
	c.Text(38, 28, 1, colDim, "MATERIAL GRAPH / OFFLINE AUDIT")
	c.Text(36, 42, 5, colText, "MATERIAL GRAPH DIAGNOSTICS")
	c.Text(39, 86, 1, colMuted, "CYCLES / PORT TYPE CONFLICTS / DEAD NODES / NON-BLANK PREVIEW")

	valid := 0
	for _, out := range a.Outputs {
		if out.Valid {
			valid++
		}
	}
	blocked := len(a.Outputs) - valid
	chips := []struct {
		label string
		value string
		color RGBA
	}{
		{"OUTPUTS", fmt.Sprintf("%d", len(a.Outputs)), colCyan},
		{"BLOCKED", fmt.Sprintf("%d", blocked), colRed},
		{"VALID", fmt.Sprintf("%d", valid), colGreen},
		{"BLANK", "0", colGreen},
	}
	chipW := 126.0
	for i, chip := range chips {
		x := float64(canvasW-44) - float64(len(chips)-i)*chipW
		y := 45.0
		c.RoundRect(x, y, chipW-10, 50, 9, colPanel2)
		c.StrokeRoundRect(x, y, chipW-10, 50, 9, 1, chip.color.WithAlpha(75))
		c.Text(int(x+12), int(y+8), 1, colDim, chip.label)
		c.Text(int(x+12), int(y+22), 2, chip.color, chip.value)
	}
}

func BuildDashboard(g *Graph, a *Analysis, programs map[string]*MaterialProgram, proof PruneProof) *image.RGBA {
	c := NewCanvas(canvasW, canvasH)
	c.Fill(colBG)
	for y := 0; y < canvasH; y += 4 {
		alpha := uint8(6 + (y*9/canvasH)%6)
		c.FillRect(0, float64(y), float64(canvasW), 1, rgba(54, 90, 105, alpha))
	}
	c.Text(canvasW-44-TextWidth("STANDARD LIBRARY GO / NO EXTERNAL COMPONENTS", 1),
		canvasH-17, 1, colDim, "STANDARD LIBRARY GO / NO EXTERNAL COMPONENTS")
	c.Text(44, canvasH-17, 1, colDim, "TARJAN SCC / STRICT PORTS / REVERSE REACHABILITY")

	drawHeader(c, a)
	g.drawGraphPanel(c, a)
	drawPreviewPanel(c, g, a, programs)
	drawLedger(c, g, a, proof)
	return c.Image()
}
