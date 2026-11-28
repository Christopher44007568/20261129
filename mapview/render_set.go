package mapview

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
)

// SetManifest is the machine-readable companion to the SVG outputs.
type SetManifest struct {
	Map   string   `json:"map"`
	Views []Layout `json:"views"`
}

// RenderResult lists the artifacts written by RenderSet.
type RenderResult struct {
	Directory string   `json:"directory"`
	Files     []string `json:"files"`
	Layouts   []Layout `json:"layouts"`
}

// RenderSet lays out and writes one SVG per view, plus layout.json and
// index.html. It is deliberately deterministic: repeated runs produce
// byte-identical SVG and JSON files for the same map and views.
func RenderSet(dir string, m Map, views []View) (RenderResult, error) {
	if err := m.Validate(); err != nil {
		return RenderResult{}, fmt.Errorf("validate map: %w", err)
	}
	if len(views) == 0 {
		return RenderResult{}, fmt.Errorf("at least one view is required")
	}
	seen := make(map[string]struct{}, len(views))
	for _, view := range views {
		if err := view.Validate(); err != nil {
			return RenderResult{}, err
		}
		if _, exists := seen[view.ID]; exists {
			return RenderResult{}, fmt.Errorf("duplicate view id %q", view.ID)
		}
		seen[view.ID] = struct{}{}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return RenderResult{}, fmt.Errorf("create output directory: %w", err)
	}

	layouts := make([]Layout, 0, len(views))
	result := RenderResult{Directory: dir}
	for _, view := range views {
		layout, err := LayoutMap(m, view)
		if err != nil {
			return RenderResult{}, err
		}
		svg, err := RenderSVG(m, layout)
		if err != nil {
			return RenderResult{}, err
		}
		name := view.ID + ".svg"
		if err := os.WriteFile(filepath.Join(dir, name), svg, 0o644); err != nil {
			return RenderResult{}, fmt.Errorf("write %s: %w", name, err)
		}
		result.Files = append(result.Files, name)
		layouts = append(layouts, layout)
	}
	result.Layouts = layouts

	manifest := SetManifest{Map: m.Name, Views: layouts}
	manifestJSON, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return RenderResult{}, fmt.Errorf("encode layout manifest: %w", err)
	}
	manifestJSON = append(manifestJSON, '\n')
	if err := os.WriteFile(filepath.Join(dir, "layout.json"), manifestJSON, 0o644); err != nil {
		return RenderResult{}, fmt.Errorf("write layout.json: %w", err)
	}
	result.Files = append(result.Files, "layout.json")

	if err := os.WriteFile(filepath.Join(dir, "index.html"), renderGallery(m, layouts), 0o644); err != nil {
		return RenderResult{}, fmt.Errorf("write index.html: %w", err)
	}
	result.Files = append(result.Files, "index.html")
	return result, nil
}

func renderGallery(m Map, layouts []Layout) []byte {
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"zh-CN\">\n<head>\n")
	b.WriteString("<meta charset=\"utf-8\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	fmt.Fprintf(&b, "<title>%s · 三档地图视图</title>\n", html.EscapeString(mapName(m)))
	b.WriteString("<style>body{margin:0;background:#e8e3d7;color:#24292f;font-family:sans-serif}main{max-width:1220px;margin:auto;padding:28px}section{margin:28px 0}img{display:block;max-width:100%;height:auto;border:1px solid #c8c1b2;border-radius:8px;background:#f2eee2}h1{font-size:26px}h2{font-size:17px;margin:0 0 10px}small{color:#5b6168}</style>\n")
	b.WriteString("</head>\n<body>\n<main>\n")
	fmt.Fprintf(&b, "<h1>%s · 大中小三档地图视图</h1>\n", html.EscapeString(mapName(m)))
	b.WriteString("<p><small>标签按层级筛选，优先级冲突只隐藏低优先级标签；所有锚点保持世界坐标位置。</small></p>\n")
	for _, layout := range layouts {
		fmt.Fprintf(&b, "<section>\n<h2>%s <small>%s · %d 个标签</small></h2>\n",
			html.EscapeString(layout.View.Title),
			html.EscapeString(layout.View.Tier.LabelText()),
			len(layout.Labels))
		fmt.Fprintf(&b, "<img src=\"%s.svg\" alt=\"%s\" width=\"%d\" height=\"%d\">\n</section>\n",
			html.EscapeString(layout.View.ID), html.EscapeString(layout.View.Title),
			layout.View.Width, layout.View.Height)
	}
	b.WriteString("</main>\n</body>\n</html>\n")
	return []byte(b.String())
}
