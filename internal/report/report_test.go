package report

import (
	"bytes"
	"image/color"
	"strconv"
	"strings"
	"testing"

	"partmap/internal/engine"
)

func TestMarkdownListsEverySlotIncludingUnused(t *testing.T) {
	scene := engine.NewDemoScene()
	audit := engine.BuildAudit(scene)
	renderer := engine.NewRenderer(scene, audit)
	_, heat := renderer.Heatmap(renderer.RenderCorrect(), renderer.RenderBuggy())

	correct := engine.ProbeEdit(scene, audit, 2, 2, probeColor, false)
	buggy := engine.ProbeEdit(scene, audit, 2, 2, probeColor, true)

	var buf bytes.Buffer
	WriteMarkdown(&buf, audit, heat, correct, buggy, map[string]string{})
	out := buf.String()

	for _, row := range audit.Slots {
		token := "| " + strconv.Itoa(row.Slot.ID) + " |"
		if !strings.Contains(out, token) {
			t.Errorf("slot %d missing from checklist", row.Slot.ID)
		}
	}
	for _, want := range []string{
		"| unused |", "| orphan |", "| misbound |", "MISMATCH", "BLEED",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report missing token %q", want)
		}
	}
	if !strings.Contains(out, "isolated = true") {
		t.Error("correct-mapping probe should report isolation")
	}
}

var probeColor = color.RGBA{R: 0xFF, G: 0xD7, B: 0x00, A: 0xFF}
