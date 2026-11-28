// vcolorcheck validates vertex color channels, alpha and color-space
// declarations of a PLY mesh, then renders raw / corrected / highlight
// previews and writes machine- and human-readable reports.
//
// Usage:
//
//	vcolorcheck -in mesh.ply -out outputs [-expect sRGB|linear] [-size 512]
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"vcolorcheck/internal/check"
	"vcolorcheck/internal/colorspace"
	"vcolorcheck/internal/mesh"
	"vcolorcheck/internal/render"
)

func main() {
	in := flag.String("in", "", "input ASCII PLY mesh")
	out := flag.String("out", "outputs", "output directory")
	expect := flag.String("expect", "", "optional expected color space: sRGB or linear")
	size := flag.Int("size", 512, "rendered image width/height in pixels")
	flag.Parse()

	if *in == "" {
		fmt.Fprintln(os.Stderr, "vcolorcheck: -in is required")
		flag.Usage()
		os.Exit(2)
	}

	m, err := loadMesh(*in)
	if err != nil {
		fatal(err)
	}
	rep := check.Analyze(m, colorspace.Parse(*expect))

	if err := os.MkdirAll(*out, 0o755); err != nil {
		fatal(err)
	}
	base := filepath.Base(stripExt(*in))
	modes := []struct {
		mode render.Mode
		tag  string
	}{
		{render.Raw, "raw"},
		{render.Corrected, "corrected"},
		{render.Highlight, "highlight"},
	}
	for _, e := range modes {
		img := render.Render(m, rep, e.mode, *size, *size)
		path := filepath.Join(*out, base+"_"+e.tag+".png")
		if err := writePNG(path, img); err != nil {
			fatal(err)
		}
	}

	jsonPath := filepath.Join(*out, base+"_report.json")
	txtPath := filepath.Join(*out, base+"_report.txt")
	if err := writeJSONReport(jsonPath, rep); err != nil {
		fatal(err)
	}
	if err := writeTextReport(txtPath, rep); err != nil {
		fatal(err)
	}

	fmt.Printf("mesh:        %s\n", rep.MeshName)
	fmt.Printf("declared:    %s (assumed %s)\n", spaceLabel(rep.Declared, rep.DeclaredToken), rep.Assumed)
	fmt.Printf("vertices:    %d, flagged: %d\n", rep.TotalVertices, rep.IssueVertices)
	fmt.Printf("range:       %d   alpha: %d   colorspace: %d\n",
		rep.Counts[check.Range], rep.Counts[check.Alpha], rep.Counts[check.ColorSpace])
	fmt.Println("outputs:     " + *out)
	if rep.IssueVertices > 0 {
		os.Exit(1)
	}
}

func loadMesh(path string) (*mesh.Mesh, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return mesh.ParsePLY(f, filepath.Base(path))
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(f, img)
}

func stripExt(p string) string {
	if ext := filepath.Ext(p); ext != "" {
		return p[:len(p)-len(ext)]
	}
	return p
}

func spaceLabel(s colorspace.Space, token string) string {
	if s == colorspace.Unknown {
		if token == "" {
			return "<missing>"
		}
		return "<unrecognized: " + token + ">"
	}
	return s.String()
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "vcolorcheck:", err)
	os.Exit(1)
}
