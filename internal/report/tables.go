package report

import (
	"fmt"
	"image/color"
	"io"
	"sort"

	"partmap/internal/engine"
)

func writeInstanceTable(w io.Writer, a engine.Audit, heat engine.HeatStats) {
	fmt.Fprintln(w, "## Instance heat summary")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| instance | part | expected slot | bound slots | health | mean distance | pixels changed |")
	fmt.Fprintln(w, "| ---: | :--- | ---: | :--- | :--- | ---: | ---: |")
	for _, info := range a.Instances {
		health := "healthy"
		if !info.Healthy {
			health = "misbound"
		}
		fmt.Fprintf(w, "| %d | %s | %d | %v | %s | %.4f | %.1f%% |\n",
			info.Instance.ID, info.Instance.Name, info.ExpectSlot,
			info.BoundSlots, health,
			heat.Mean(info.Instance.ID),
			100*heat.ChangedFraction(info.Instance.ID))
	}
	fmt.Fprintln(w)
}

func writeProbeTable(w io.Writer, title string, p engine.EditOutcome) {
	fmt.Fprintf(w, "## Slot-edit probe under %s\n", title)
	fmt.Fprintln(w)
	fmt.Fprintf(w, "edited slot `%d` for target instance `%d`; isolated = %t\n",
		p.EditedSlot, p.TargetInstance, p.Isolated)
	if len(p.BleedInstances) > 0 {
		fmt.Fprintf(w, "bleed reached instances: %v\n", p.BleedInstances)
		fmt.Fprintln(w, "note: under the buggy mapping the slot paints another part, so the target only changes where its adaptive label color shifts.")
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "| instance | pixels | changed | changed % | mean delta | role |")
	fmt.Fprintln(w, "| ---: | ---: | ---: | ---: | ---: | :--- |")
	ids := make([]int, 0, len(p.Diffs))
	for id := range p.Diffs {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		d := p.Diffs[id]
		role := "unchanged"
		if id == p.TargetInstance {
			role = "target"
		} else if d.Changed > 0 {
			role = "BLEED"
		}
		fmt.Fprintf(w, "| %d | %d | %d | %.1f%% | %.4f | %s |\n",
			id, d.Pixels, d.Changed, 100*d.FractionChanged(), d.MeanDelta, role)
	}
	fmt.Fprintln(w)
}

func writeImageList(w io.Writer, pngs map[string]string) {
	fmt.Fprintln(w, "## Rendered artifacts")
	fmt.Fprintln(w)
	keys := make([]string, 0, len(pngs))
	for k := range pngs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(w, "- %s: `%s`\n", k, pngs[k])
	}
	fmt.Fprintln(w)
}

func hexColor(c color.RGBA) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}
