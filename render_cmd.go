package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func renderOpts(m *Model, pose *Pose, highlight bool) renderOptions {
	opt := renderOptions{Bones: m.PoseGlobals(pose)}
	for _, b := range m.Bones {
		opt.BoneParents = append(opt.BoneParents, b.Parent)
	}
	if highlight {
		opt.Highlight = map[int]bool{}
		for _, vi := range Validate(m).Vertices() {
			opt.Highlight[vi] = true
		}
	}
	return opt
}

func renderToFile(m *Model, pose *Pose, highlight bool, path string) error {
	skinned := m.SkinAll(pose)
	cam := FrameCamera(skinned, 900, 700)
	return Render(m, skinned, cam, renderOpts(m, pose, highlight), path)
}

func cmdRender(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("render expects <model.json> <out.png> [pose] [--highlight]")
	}
	m, err := LoadModel(args[0])
	if err != nil {
		return err
	}
	poseName := ""
	highlight := false
	for _, a := range args[2:] {
		if a == "--highlight" {
			highlight = true
		} else {
			poseName = a
		}
	}
	pose, err := findPose(m, poseName)
	if err != nil {
		return err
	}
	if err := renderToFile(m, pose, highlight, args[1]); err != nil {
		return err
	}
	fmt.Printf("wrote %s (pose=%q highlight=%v)\n", args[1], poseName, highlight)
	return nil
}

func findPose(m *Model, name string) (*Pose, error) {
	if name == "" {
		return nil, nil
	}
	p, ok := m.Poses[name]
	if !ok {
		return nil, fmt.Errorf("pose %q not found", name)
	}
	return &p, nil
}

// cmdDemo runs the whole pipeline: sample model, report, fix, renders.
func cmdDemo(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("demo expects <outdir>")
	}
	dir := args[0]
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	m := SampleModel()
	rawPath := filepath.Join(dir, "model_defective.json")
	if err := m.Save(rawPath); err != nil {
		return err
	}

	fmt.Println("== validation (before fix) ==")
	fmt.Print(Validate(m).String())
	fmt.Printf("bind-pose drift before fix: %.3e\n\n", m.MaxBindDrift())

	extreme := m.Poses["extreme"]
	renders := []struct {
		name      string
		pose      *Pose
		highlight bool
	}{
		{"render_static.png", nil, false},
		{"render_extreme_before_fix.png", &extreme, false},
		{"render_defects_highlight.png", &extreme, true},
	}
	for _, r := range renders {
		if err := renderToFile(m, r.pose, r.highlight, filepath.Join(dir, r.name)); err != nil {
			return err
		}
		fmt.Println("wrote", r.name)
	}

	fmt.Println("\n== auto-fix ==")
	rep := Fix(m)
	for _, a := range rep.Actions {
		fmt.Printf("  fix vertex %d: %s\n", a.Vertex, a.Detail)
	}
	fmt.Println(rep.String())
	if rep.BindDriftMax > 1e-6 {
		return fmt.Errorf("bind pose changed by fix (drift %.3e)", rep.BindDriftMax)
	}
	fmt.Println("bind pose unchanged after fix: OK")

	fmt.Println("\n== validation (after fix) ==")
	fmt.Print(Validate(m).String())

	fixedPath := filepath.Join(dir, "model_fixed.json")
	if err := m.Save(fixedPath); err != nil {
		return err
	}
	if err := renderToFile(m, &extreme, false, filepath.Join(dir, "render_extreme_after_fix.png")); err != nil {
		return err
	}
	fmt.Println("wrote render_extreme_after_fix.png")
	fmt.Println("wrote", fixedPath)
	return nil
}
