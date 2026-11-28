package main

import (
	"fmt"
	"os"
)

const usage = `skincheck - skinned-mesh weight validator, fixer and renderer

Usage:
  skincheck gen <model.json>                      write a defective sample model
  skincheck check <model.json>                    report weight/index defects
  skincheck fix <model.json> <fixed.json>         auto-repair weights in place
  skincheck render <model.json> <out.png> [pose] [--highlight]
                                                  render bind pose or named pose
  skincheck demo <outdir>                         full pipeline with sample model
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "gen":
		err = cmdGen(os.Args[2:])
	case "check":
		err = cmdCheck(os.Args[2:])
	case "fix":
		err = cmdFix(os.Args[2:])
	case "render":
		err = cmdRender(os.Args[2:])
	case "demo":
		err = cmdDemo(os.Args[2:])
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func cmdGen(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("gen expects <model.json>")
	}
	m := SampleModel()
	if err := m.Save(args[0]); err != nil {
		return err
	}
	fmt.Printf("wrote %s: %d bones, %d vertices, %d faces (defects injected)\n",
		args[0], len(m.Bones), len(m.Vertices), len(m.Faces))
	return nil
}

func cmdCheck(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("check expects <model.json>")
	}
	m, err := LoadModel(args[0])
	if err != nil {
		return err
	}
	rep := Validate(m)
	fmt.Print(rep.String())
	fmt.Printf("bind-pose drift: %.3e\n", m.MaxBindDrift())
	if len(rep.Defects) > 0 {
		os.Exit(1)
	}
	return nil
}

func cmdFix(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("fix expects <model.json> <fixed.json>")
	}
	m, err := LoadModel(args[0])
	if err != nil {
		return err
	}
	fmt.Println("before fix:")
	fmt.Print(Validate(m).String())
	rep := Fix(m)
	for _, a := range rep.Actions {
		fmt.Printf("  fix vertex %d: %s\n", a.Vertex, a.Detail)
	}
	fmt.Println(rep.String())
	if rep.BindDriftMax > 1e-6 {
		return fmt.Errorf("bind pose changed by fix (drift %.3e)", rep.BindDriftMax)
	}
	fmt.Println("after fix:")
	fmt.Print(Validate(m).String())
	return m.Save(args[1])
}
