package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
)

var (
	outDir   = flag.String("out", "out", "directory for mip thumbnails and previews")
	pad      = flag.Bool("pad", false, "NPOT fallback: pad base to next power-of-two for the generated preview chain (source file untouched)")
	asJSON   = flag.Bool("json", false, "print the report as JSON")
	previewW = flag.Int("preview-width", 512, "width of the distant-view material preview")
)

func main() {
	flag.Parse()
	files := flag.Args()
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "usage: texturelint [flags] texture.png [more textures...]")
		flag.PrintDefaults()
		os.Exit(2)
	}
	exit := 0
	var reports []*TextureReport
	for _, f := range files {
		rep, err := inspectTexture(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s: %v\n", f, err)
			exit = 1
			continue
		}
		reports = append(reports, rep)
		if !*asJSON {
			printReport(rep)
		}
		for _, fd := range rep.Findings {
			if fd.Severity == SevErr {
				exit = 1
			}
		}
	}
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(reports)
	}
	os.Exit(exit)
}

func inspectTexture(path string) (*TextureReport, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	img, format, err := image.Decode(f)
	f.Close()
	if err != nil {
		return nil, fmt.Errorf("decode (%s): %w", format, err)
	}

	rep := &TextureReport{File: path}
	b := img.Bounds()
	rep.Width, rep.Height = b.Dx(), b.Dy()

	checkSize(rep)
	checkMips(rep, 1) // png/jpeg containers carry exactly one level
	checkAlpha(rep, img)
	checkColorSpace(rep, filepath.Base(path), sniffColorSpace(path))

	// Mip generation reads the base level but never modifies it.
	chainSource := img
	if !rep.PowerOfTwo {
		if *pad {
			if padded, ok := padToPow2(img); ok {
				chainSource = padded
				rep.Findings = append(rep.Findings, Finding{
					Check: "size", Severity: SevInfo,
					Message: fmt.Sprintf("preview chain padded to %dx%d; original file unchanged",
						padded.Bounds().Dx(), padded.Bounds().Dy()),
				})
			}
		} else {
			rep.Findings = append(rep.Findings, Finding{
				Check: "size", Severity: SevInfo,
				Message: "NPOT fallback active: generating a truncated floor(dim/2) chain for preview only; " +
					"runtime should clamp to the base level (no mipmapping)",
			})
		}
	}
	levels := buildMipChain(chainSource)

	stem := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	chainDir := filepath.Join(*outDir, stem+"_mips")
	if err := writeMipChain(levels, chainDir); err != nil {
		return rep, fmt.Errorf("write mip chain: %w", err)
	}
	rep.MipChainDir = chainDir

	sheetPath := filepath.Join(*outDir, stem+"_contact_sheet.png")
	if err := renderContactSheet(levels, sheetPath); err != nil {
		return rep, fmt.Errorf("contact sheet: %w", err)
	}
	previewPath := filepath.Join(*outDir, stem+"_preview.png")
	if err := renderMaterialPreview(levels, previewPath, *previewW, *previewW/2); err != nil {
		return rep, fmt.Errorf("material preview: %w", err)
	}
	rep.PreviewFile = previewPath
	return rep, nil
}

func printReport(r *TextureReport) {
	fmt.Printf("== %s ==\n", r.File)
	fmt.Printf("  size: %dx%d (power-of-two: %v)  mips: %d/%d levels  alpha: %v  colorspace: %s\n",
		r.Width, r.Height, r.PowerOfTwo, r.MipLevels, r.MipExpected, r.HasAlpha, r.ColorSpace)
	for _, fd := range r.Findings {
		fmt.Printf("  [%-5s] %-10s %s\n", fd.Severity, fd.Check, fd.Message)
	}
	if r.Fallback != "" {
		fmt.Printf("  fallback: %s\n", r.Fallback)
	}
	fmt.Printf("  mip thumbnails: %s\n  material preview: %s\n\n", r.MipChainDir, r.PreviewFile)
}
