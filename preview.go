package main

import (
	"fmt"
	"strings"
)

type PruneProof struct {
	BeforeProgram *MaterialProgram
	AfterProgram  *MaterialProgram
	BeforeHash    string
	AfterHash     string
	PixelDelta    int
	Removed       []string
}

func drawPreviewCard(c *Canvas, x, y, w, h float64, g *Graph, a *Analysis, out OutputReport, program *MaterialProgram) {
	accent := modeAccent(out.PreviewMode)
	c.RoundRect(x+2, y+3, w, h, 16, rgba(0, 0, 0, 95))
	c.RoundRect(x, y, w, h, 16, colCard)
	c.StrokeRoundRect(x, y, w, h, 16, 1.1, accent.WithAlpha(115))
	c.FillRect(x+1, y+1, 3, h-2, accent.WithAlpha(190))

	sphereX, sphereY := x+104, y+117
	drawSphere(c, sphereX, sphereY, 78, program, out.PreviewMode, accent)
	textX := int(x + 196)
	c.RoundRect(x+18, y+h-11, 172, 11, 2, accent.Scale(0.34))
	sphereCaption := "DIAGNOSTIC SHADER"
	if out.Valid {
		sphereCaption = "GRAPH MATERIAL"
	}
	c.Text(int(x+24), int(y+h-9), 1, accent, sphereCaption)

	drawTag(c, textX, int(y+11), modeLabel(out.PreviewMode), accent, rgba(7, 10, 14, 235))
	caseInfo := materialCaseFor(out.NodeID)
	c.Text(textX, int(y+33), 3, colText, caseInfo.Title)
	c.Text(textX, int(y+61), 1, colMuted, caseInfo.Subtitle)
	c.Line(float64(textX), y+76, x+w-22, y+76, 1, colLine)

	if out.Valid {
		surface := Surface{}
		if program != nil {
			surface = program.Evaluate(Sample{U: 0.58, V: 0.43})
		}
		c.Text(textX, int(y+86), 1, colMuted, "EVALUATED MATERIAL")
		c.Text(textX, int(y+103), 2, colText, "BASE  "+surface.Base.Hex())
		c.Text(textX, int(y+123), 1, colMuted,
			fmt.Sprintf("ROUGH %.3f   METAL %.2f", surface.Roughness, surface.Metallic))
		c.Text(textX, int(y+138), 1, colMuted,
			fmt.Sprintf("ACTIVE NODES %d   ZERO ERRORS", len(out.Active)))
		c.Text(textX, int(y+164), 1, colGreen, "GRAPH SHADER / LIVE")
		c.Text(textX, int(y+179), 1, colDim, "VALID SUBGRAPH RENDERED")
		return
	}

	switch out.PreviewMode {
	case "diagnostic-cycle":
		cycle := a.CycleForOutput(out.NodeID)
		count := 0
		path := ""
		if cycle != nil {
			count = len(cycle.Nodes)
			path = cycleLabel(g, *cycle)
		}
		c.Text(textX, int(y+86), 2, accent, fmt.Sprintf("%d / %d NODES MARKED", count, count))
		c.Text(textX, int(y+106), 1, colMuted, "LOOP PATH")
		c.TextWrapped(textX, int(y+119), 1, 3, colText, path, 45)
		c.Text(textX, int(y+163), 1, accent, "PREVIEW BLOCKED, NOT BLANK")
	case "diagnostic-type":
		issue := a.FirstTypeError(out.NodeID)
		c.Text(textX, int(y+86), 2, accent, "1 PORT MISMATCH")
		if issue != nil {
			c.Text(textX, int(y+107), 1, colMuted,
				fmt.Sprintf("%s -> %s", issue.FromType, issue.ToType))
			reason := strings.ReplaceAll(issue.Message, " -> ", "\n> ")
			c.TextWrapped(textX, int(y+122), 1, 3, colText, reason, 45)
		}
		c.Text(textX, int(y+163), 1, accent, "PREVIEW BLOCKED, NOT BLANK")
	default:
		c.Text(textX, int(y+86), 2, accent, "GRAPH INCOMPLETE")
		c.Text(textX, int(y+107), 1, colMuted, "MISSING OR BROKEN CONNECTION")
		c.Text(textX, int(y+128), 1, colText, "FALLBACK MATERIAL IS STILL VISIBLE")
		c.Text(textX, int(y+163), 1, accent, "PREVIEW BLOCKED, NOT BLANK")
	}
	c.Text(textX, int(y+179), 1, colDim, "DIAGNOSTIC SHADER ACTIVE")
}

func drawPreviewPanel(c *Canvas, g *Graph, a *Analysis, programs map[string]*MaterialProgram) {
	drawPanel(c, previewPanelX, previewPanelY, previewPanelW, previewPanelH, colPanel)
	c.Text(previewPanelX+20, previewPanelY+17, 3, colText, "PREVIEW WINDOW")
	c.Text(previewPanelX+20, previewPanelY+47, 1, colMuted, "MATERIAL BALLS / FALLBACK SHADER")
	c.TextRight(previewPanelX+previewPanelW-20, previewPanelY+24, 1, colGreen, "NO BLANK VIEWPORT")

	for i, item := range demoMaterialCases {
		out := a.Output(item.OutputID)
		if out == nil {
			continue
		}
		cardY := float64(previewPanelY + 66 + i*246)
		drawPreviewCard(c, float64(previewPanelX+18), cardY, 512, 234, g, a, *out, programs[item.OutputID])
	}
}
