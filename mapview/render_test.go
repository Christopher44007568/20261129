package mapview

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderSVGIsValidAndKeepsLegend(t *testing.T) {
	m := SampleMap()
	view := viewForTier(t, ViewSmall)
	layout, err := LayoutMap(m, view)
	if err != nil {
		t.Fatal(err)
	}
	svg, err := RenderSVG(m, layout)
	if err != nil {
		t.Fatal(err)
	}

	elements := make(map[string]bool)
	legendLayers := make(map[string]bool)
	labelFeatures := make(map[string]bool)
	var text strings.Builder
	decoder := xml.NewDecoder(bytes.NewReader(svg))
	inMapLabel := 0
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("generated SVG is not valid XML: %v", err)
		}
		switch value := token.(type) {
		case xml.StartElement:
			elements[value.Name.Local] = true
			for _, attr := range value.Attr {
				switch attr.Name.Local {
				case "data-legend-layer":
					legendLayers[attr.Value] = true
				case "data-feature":
					if value.Name.Local == "text" {
						labelFeatures[attr.Value] = true
					}
				case "class":
					if value.Name.Local == "text" && strings.Contains(attr.Value, "map-label") {
						inMapLabel++
					}
				}
			}
		case xml.CharData:
			text.Write([]byte(value))
		case xml.EndElement:
			if value.Name.Local == "text" && inMapLabel > 0 {
				inMapLabel--
			}
		}
	}
	if elements["svg"] != true || elements["text"] != true {
		t.Fatalf("SVG structure missing expected elements: %v", elements)
	}
	for _, layer := range m.Layers {
		if !legendLayers[string(layer.ID)] {
			t.Fatalf("legend missing layer %q even though its labels may be hidden", layer.ID)
		}
	}
	for _, id := range []string{"city", "yun-river", "central-avenue", "river-expressway"} {
		if !labelFeatures[id] {
			t.Fatalf("small view is missing primary label %q", id)
		}
	}
	if labelFeatures["station"] {
		t.Fatal("small view painted the secondary station label")
	}
	for _, name := range []string{"云川市", "中央大道", "图层图例", "兴趣点", "支路"} {
		if !strings.Contains(text.String(), name) {
			t.Fatalf("SVG text is missing %q", name)
		}
	}
	if strings.Contains(text.String(), "云川站") {
		t.Fatal("hidden secondary label text leaked into SVG")
	}
}

func TestRenderSetIsDeterministicAndComplete(t *testing.T) {
	m := SampleMap()
	views := SampleViews()
	firstDir := t.TempDir()
	first, err := RenderSet(firstDir, m, views)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Layouts) != 3 {
		t.Fatalf("layouts = %d, want 3", len(first.Layouts))
	}
	for _, name := range []string{"large.svg", "medium.svg", "small.svg", "layout.json", "index.html"} {
		if !containsFile(first.Files, name) {
			t.Fatalf("output files = %v, missing %s", first.Files, name)
		}
		if info, err := os.Stat(filepath.Join(firstDir, name)); err != nil || info.Size() == 0 {
			t.Fatalf("output %s is absent or empty: %v", name, err)
		}
	}

	manifestBytes, err := os.ReadFile(filepath.Join(firstDir, "layout.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest SetManifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatalf("layout.json is invalid: %v", err)
	}
	if len(manifest.Views) != 3 {
		t.Fatalf("manifest views = %d, want 3", len(manifest.Views))
	}

	secondDir := t.TempDir()
	if _, err := RenderSet(secondDir, m, views); err != nil {
		t.Fatal(err)
	}
	for _, name := range first.Files {
		a, err := os.ReadFile(filepath.Join(firstDir, name))
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(secondDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(a, b) {
			t.Fatalf("output %s is not deterministic", name)
		}
	}
}

func TestRenderSetRejectsUnsafeViewID(t *testing.T) {
	view := testView(ViewLarge)
	view.ID = "../escape"
	if _, err := RenderSet(t.TempDir(), twoLabelMap(false), []View{view}); err == nil {
		t.Fatal("unsafe view ID was accepted")
	}
}

func viewForTier(t *testing.T, tier ViewTier) View {
	t.Helper()
	for _, view := range SampleViews() {
		if view.Tier == tier {
			return view
		}
	}
	t.Fatalf("sample has no view tier %q", tier)
	return View{}
}

func containsFile(files []string, name string) bool {
	for _, file := range files {
		if file == name {
			return true
		}
	}
	return false
}
