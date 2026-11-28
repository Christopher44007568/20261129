package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var code int
	switch os.Args[1] {
	case "check":
		code = cmdCheck(os.Args[2:])
	case "fill":
		code = cmdFill(os.Args[2:])
	case "demo":
		code = cmdDemo(os.Args[2:])
	default:
		usage()
		code = 2
	}
	os.Exit(code)
}

func usage() {
	fmt.Fprintln(os.Stderr, `animcheck - sampled-animation loop checker (stdlib only)

  animcheck check -in anim.json -out dir   validate clip, render seam/timeline/loop-strip PNGs
  animcheck fill  -in anim.json -out file  write JSON with interpolated fill frames added
  animcheck demo  -out dir                 write example clips (good / bad-seam / missing / duplicate)`)
}

func cmdCheck(args []string) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	in := fs.String("in", "", "input animation JSON")
	out := fs.String("out", ".", "output directory for PNG reports")
	if err := fs.Parse(args); err != nil || *in == "" {
		usage()
		return 2
	}
	a, err := LoadAnim(*in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}
	rep := Check(a)
	for _, is := range rep.Issues {
		level := "WARN"
		if is.Fatal {
			level = "FAIL"
		}
		fmt.Printf("%s [%s] %s\n", level, is.Code, is.Message)
	}
	if len(rep.Issues) == 0 {
		fmt.Println("PASS: all checks clean")
	}

	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}
	frames := FillMissing(a)
	outputs := map[string]*Canvas{
		"seam.png":       RenderSeam(a, rep),
		"timeline.png":   RenderTimeline(a, rep),
		"loop_strip.png": RenderLoopStrip(a, rep, frames),
	}
	for name, c := range outputs {
		p := filepath.Join(*out, name)
		if err := savePNG(p, c); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 2
		}
		fmt.Println("wrote", p)
	}
	if !rep.OK() {
		return 1
	}
	return 0
}

func cmdFill(args []string) int {
	fs := flag.NewFlagSet("fill", flag.ContinueOnError)
	in := fs.String("in", "", "input animation JSON")
	out := fs.String("out", "", "output JSON with fill frames")
	if err := fs.Parse(args); err != nil || *in == "" || *out == "" {
		usage()
		return 2
	}
	a, err := LoadAnim(*in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}
	rep := Check(a)
	for _, is := range rep.Issues {
		if is.Fatal {
			fmt.Fprintf(os.Stderr, "refusing to fill: %s\n", is.Message)
			return 1
		}
	}
	filled := *a
	filled.Samples = FillMissing(a)
	data, err := json.MarshalIndent(filled, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}
	fmt.Printf("wrote %s (%d samples, %d filled)\n", *out, len(filled.Samples), len(filled.Samples)-len(a.Samples))
	return 0
}

// cmdDemo writes four example clips exercising every check.
func cmdDemo(args []string) int {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	out := fs.String("out", "examples", "output directory")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}
	swing := func(n int, amp float64) []Sample {
		var s []Sample
		for k := 0; k <= n; k++ {
			u := float64(k) / float64(n)
			s = append(s, Sample{
				T:     u,
				Angle: amp * (1 - 2*u), // swing +amp -> -amp
				Y:     6 * (1 - (2*u-1)*(2*u-1)),
			})
		}
		return s
	}
	loop := func(n int) []Sample {
		var s []Sample
		for k := 0; k <= n; k++ {
			u := float64(k) / float64(n)
			s = append(s, Sample{
				T:     u,
				Angle: 40 * (1 - 2*u),
				Y:     6 * (1 - (2*u-1)*(2*u-1)),
			})
		}
		// close the loop: last pose mirrors the first
		s[n].Angle = s[0].Angle
		s[n].Y = s[0].Y
		return s
	}
	demos := map[string]Anim{
		"good_loop.json": {Name: "GOOD LOOP", FPS: 8, Start: 0, End: 1, Loop: true, SeamTolerance: 8,
			Samples: func() []Sample {
				s := loop(8)
				s[4].Event = "APEX"
				return s
			}()},
		"bad_seam.json": {Name: "BAD SEAM", FPS: 8, Start: 0, End: 1, Loop: true, SeamTolerance: 8,
			Samples: swing(8, 40)}, // ends at -40, starts at +40: snaps back
		"missing_frames.json": {Name: "MISSING", FPS: 8, Start: 0, End: 1, Loop: true, SeamTolerance: 8,
			Samples: func() []Sample {
				s := loop(8)
				return append(s[:3], s[5:]...) // drop frames 3 and 4
			}()},
		"duplicate.json": {Name: "DUPLICATE", FPS: 8, Start: 0, End: 1, Loop: true, SeamTolerance: 8,
			Samples: func() []Sample {
				s := loop(8)
				dup := s[2]
				return append(s[:3], append([]Sample{dup}, s[3:]...)...)
			}()},
	}
	for name, a := range demos {
		data, err := json.MarshalIndent(a, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 2
		}
		if err := os.WriteFile(filepath.Join(*out, name), data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 2
		}
		fmt.Println("wrote", filepath.Join(*out, name))
	}
	return 0
}
