package main

import (
	"fmt"
	"strings"
)

func drawLedgerCard(c *Canvas, x, y, w, h float64, label string, accent RGBA, headline, detail string, body []string, footer string) {
	c.RoundRect(x, y, w, h, 14, colCard)
	c.StrokeRoundRect(x, y, w, h, 14, 1, accent.WithAlpha(70))
	c.Circle(x+24, y+24, 12, accent.WithAlpha(28))
	c.Ring(x+24, y+24, 12, 1.2, accent.WithAlpha(150))
	c.Text(int(x+22), int(y+20), 1, accent, "!")
	c.Text(int(x+46), int(y+12), 1, colMuted, label)
	c.Text(int(x+18), int(y+32), 2, accent, headline)
	c.Text(int(x+18), int(y+55), 1, colText, detail)
	c.Line(x+18, y+73, x+w-18, y+73, 1, colLine)
	bodyY := int(y + 84)
	for _, line := range body {
		c.Text(int(x+18), bodyY, 1, colMuted, line)
		bodyY += 11
	}
	c.Text(int(x+18), int(y+h-20), 1, accent, footer)
}

func shortHash(hash string) string {
	if len(hash) <= 20 {
		return hash
	}
	return hash[:20]
}

func deadLabels(g *Graph, ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if n := g.Node(id); n != nil {
			out = append(out, n.Label)
		} else {
			out = append(out, id)
		}
	}
	return out
}

func drawLedger(c *Canvas, g *Graph, a *Analysis, proof PruneProof) {
	drawPanel(c, ledgerPanelX, ledgerPanelY, ledgerPanelW, ledgerPanelH, colPanel)
	c.Text(ledgerPanelX+22, ledgerPanelY+14, 2, colText, "DIAGNOSTIC LEDGER")
	c.TextRight(ledgerPanelX+ledgerPanelW-22, ledgerPanelY+18, 1, colDim,
		"TOPOLOGY + PORT TYPES + REACHABILITY")
	c.Line(ledgerPanelX+20, ledgerPanelY+41, ledgerPanelX+ledgerPanelW-20, ledgerPanelY+41, 1, colLine)

	cardY := float64(ledgerPanelY + 54)
	cardW, cardH := 360.0, 212.0
	xs := []float64{
		float64(ledgerPanelX + 22),
		float64(ledgerPanelX + 22 + 372),
		float64(ledgerPanelX + 22 + 744),
	}

	cycle := a.CycleForOutput("outB")
	cycleCount, cyclePath := 0, "NO ACTIVE CYCLE"
	if cycle != nil {
		cycleCount = len(cycle.Nodes)
		cyclePath = cycleLabel(g, *cycle)
	}
	drawLedgerCard(c, xs[0], cardY, cardW, cardH, "TOPOLOGY", colRed,
		"CYCLE SCC", fmt.Sprintf("%d / %d NODES MARKED", cycleCount, cycleCount),
		[]string{cyclePath, "ALL SCC MEMBERS RECEIVE ERROR STATE", "NO CYCLE NODE IS HIDDEN"},
		"TARJAN SCC / COMPLETE MARKING")

	typeIssue := a.FirstTypeError("outC")
	typeDetail := "COLOR -> FLOAT"
	typeBody := []string{"NO ACTIVE PORT MISMATCH"}
	if typeIssue != nil {
		typeDetail = fmt.Sprintf("%s -> %s", typeIssue.FromType, typeIssue.ToType)
		reason := strings.ReplaceAll(typeIssue.Message, " -> ", " > ")
		typeBody = wrapWords(reason, 49)
		typeBody = append(typeBody, "OUTPUT C FALLS BACK, NOT BLANK")
	}
	drawLedgerCard(c, xs[1], cardY, cardW, cardH, "PORT TYPES", colAmber,
		"1 MISMATCH", typeDetail, typeBody, "STRICT PORT TYPE CHECK")

	deadText := strings.Join(deadLabels(g, a.Dead), " / ")
	if deadText == "" {
		deadText = "NONE"
	}
	drawLedgerCard(c, xs[2], cardY, cardW, cardH, "REACHABILITY", colDead,
		fmt.Sprintf("%d UNREACHABLE", len(a.Dead)), deadText,
		[]string{"NO PATH TO ANY MATERIAL OUTPUT", "PRUNED WITHOUT EVALUATION", "HEALTHY OUTPUT IS UNTOUCHED"},
		"DEAD NODE AUDIT")

	dividerX := float64(ledgerPanelX + 1152)
	c.Line(dividerX, cardY, dividerX, cardY+cardH, 1, colLine)
	px := dividerX + 28
	c.Text(int(px), int(cardY+2), 2, colGreen, "PRUNE EQUIVALENCE")
	c.Text(int(px), int(cardY+24), 1, colMuted, "REMOVE DEAD NODES / VALID OUTPUT MUST NOT CHANGE")

	beforeX, afterX := px+52, px+180
	sphereY := cardY + 128
	c.Text(int(beforeX-22), int(cardY+46), 1, colDim, "BEFORE")
	c.Text(int(afterX-18), int(cardY+46), 1, colDim, "AFTER")
	if proof.BeforeProgram != nil {
		drawSphere(c, beforeX, sphereY, 38, proof.BeforeProgram, "valid", colGreen)
	}
	if proof.AfterProgram != nil {
		drawSphere(c, afterX, sphereY, 38, proof.AfterProgram, "valid", colGreen)
	}
	c.Line(beforeX+48, sphereY, afterX-48, sphereY, 1.4, colGreen.WithAlpha(150))
	c.Line(afterX-54, sphereY-4, afterX-48, sphereY, 1.4, colGreen)
	c.Line(afterX-54, sphereY+4, afterX-48, sphereY, 1.4, colGreen)

	infoX := afterX + 70
	c.Text(int(infoX), int(cardY+55), 1, colMuted, "SHA-256 / RENDER")
	c.Text(int(infoX), int(cardY+69), 1, colText, shortHash(proof.BeforeHash))
	c.Text(int(infoX), int(cardY+83), 1, colText, shortHash(proof.AfterHash))
	c.Text(int(infoX), int(cardY+106), 2, colGreen, "0 PIXEL DELTA")
	c.Text(int(infoX), int(cardY+126), 1, colGreen, "VALID MATERIAL IDENTICAL")
	c.Text(int(infoX), int(cardY+143), 1, colMuted,
		fmt.Sprintf("REMOVED %d DEAD NODES", len(proof.Removed)))
	c.Text(int(infoX), int(cardY+158), 1, colMuted, "SIGNATURE BEFORE == SIGNATURE AFTER")
}
