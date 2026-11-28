package mapview

import (
	"bytes"
	"fmt"
	"html"
	"strings"
)

const svgFontStack = `'Noto Sans CJK SC','Source Han Sans SC','PingFang SC','Microsoft YaHei',sans-serif`

// RenderSVG renders a laid-out view using only the standard library. No font
// rasterizer or graphics SDK is involved.
func RenderSVG(m Map, layout Layout) ([]byte, error) {
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("validate map: %w", err)
	}
	if err := layout.View.Validate(); err != nil {
		return nil, err
	}

	background := layout.View.Background
	if background == "" {
		background = "#f4f0e6"
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, `<?xml version="1.0" encoding="UTF-8"?>`+"\n")
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="map-title map-desc">`+"\n",
		layout.View.Width, layout.View.Height, layout.View.Width, layout.View.Height)
	fmt.Fprintf(&b, `  <title id="map-title">%s</title>`+"\n", escape(layout.View.Title))
	desc := fmt.Sprintf("%s；%d 个标签已绘制，%d 个按层级或避让隐藏。",
		mapName(m), len(layout.Labels), len(layout.Hidden))
	fmt.Fprintf(&b, `  <desc id="map-desc">%s</desc>`+"\n", escape(desc))
	fmt.Fprintf(&b, `  <defs><style><![CDATA[
    .map-label { paint-order: stroke fill; stroke: #fffdf6; stroke-width: 3px; stroke-linejoin: round; }
    .map-label.tier-primary { letter-spacing: 0.5px; }
    .legend-text { font-family: %s; fill: #263238; }
  ]]></style></defs>`+"\n", svgFontStack)
	fmt.Fprintf(&b, `  <rect width="100%%" height="100%%" fill="%s"/>`+"\n", escape(background))

	layerByID := make(map[LayerID]Layer, len(m.Layers))
	for _, layer := range m.Layers {
		layerByID[layer.ID] = layer
	}
	fmt.Fprintf(&b, `  <g id="map-features">`+"\n")
	for _, layer := range m.SortedLayers() {
		for _, feature := range m.Features {
			if feature.Layer != layer.ID {
				continue
			}
			writeFeature(&b, layout.View, feature, layer)
		}
	}
	fmt.Fprintf(&b, `  </g>`+"\n")

	fmt.Fprintf(&b, `  <g id="map-labels">`+"\n")
	for _, placement := range layout.Labels {
		writeLabel(&b, placement)
	}
	fmt.Fprintf(&b, `  </g>`+"\n")
	writeLegend(&b, layout, layerByID)
	fmt.Fprintf(&b, `</svg>`+"\n")
	return b.Bytes(), nil
}

func mapName(m Map) string {
	if m.Name == "" {
		return "地图"
	}
	return m.Name
}

func writeFeature(b *bytes.Buffer, view View, feature Feature, layer Layer) {
	points := make([]ScreenPoint, len(feature.Geometry))
	for i, point := range feature.Geometry {
		points[i] = view.Project(point)
	}
	color := layer.Color
	if color == "" {
		color = "#6b7280"
	}
	width := layer.Width
	if width <= 0 {
		width = 2
	}
	opacity := layer.Opacity
	if opacity <= 0 {
		opacity = 1
	}
	switch feature.Kind {
	case GeometryPolygon:
		fillOpacity := opacity
		if fillOpacity == 1 {
			fillOpacity = 0.38
		}
		fmt.Fprintf(b, `    <path data-feature="%s" d="%s" fill="%s" fill-opacity="%.2f" stroke="%s" stroke-opacity="%.2f" stroke-width="%.2f"/>`+"\n",
			escape(feature.ID), pathData(points, true), escape(color), fillOpacity, escape(color), opacity, width)
	case GeometryPolyline:
		fmt.Fprintf(b, `    <path data-feature="%s" d="%s" fill="none" stroke="%s" stroke-opacity="%.2f" stroke-width="%.2f" stroke-linecap="round" stroke-linejoin="round"/>`+"\n",
			escape(feature.ID), pathData(points, false), escape(color), opacity, width)
	case GeometryPoint:
		radius := width
		if radius < 2.5 {
			radius = 2.5
		}
		fmt.Fprintf(b, `    <circle data-feature="%s" cx="%.2f" cy="%.2f" r="%.2f" fill="%s" fill-opacity="%.2f"/>`+"\n",
			escape(feature.ID), points[0].X, points[0].Y, radius, escape(color), opacity)
	}
}

func pathData(points []ScreenPoint, closed bool) string {
	var b strings.Builder
	for i, point := range points {
		if i == 0 {
			fmt.Fprintf(&b, "M %.2f %.2f", point.X, point.Y)
		} else {
			fmt.Fprintf(&b, " L %.2f %.2f", point.X, point.Y)
		}
	}
	if closed {
		b.WriteString(" Z")
	}
	return b.String()
}

func writeLabel(b *bytes.Buffer, p LabelPlacement) {
	x := p.Box.X + p.Box.Width/2
	y := p.Box.Y + p.Box.Height/2
	fmt.Fprintf(b, `    <text class="map-label tier-%s" data-feature="%s" data-layer="%s" data-tier="%s" data-world-x="%.4f" data-world-y="%.4f" data-screen-x="%.2f" data-screen-y="%.2f" x="%.2f" y="%.2f" text-anchor="middle" dominant-baseline="central" font-family="%s" font-size="%.2f" font-weight="%d" fill="#20262b" letter-spacing="%.2f">%s</text>`+"\n",
		p.Tier.String(), escape(p.FeatureID), escape(string(p.Layer)), p.Tier.String(),
		p.WorldAnchor.X, p.WorldAnchor.Y, p.Anchor.X, p.Anchor.Y,
		x, y, svgFontStack, p.Style.FontSize, p.Style.Weight, p.Style.LetterSpacing, escape(p.Text))
}

func writeLegend(b *bytes.Buffer, layout Layout, layers map[LayerID]Layer) {
	const (
		x       = 16.0
		rowH    = 21.0
		headH   = 34.0
		padding = 11.0
		width   = 218.0
	)
	height := headH + float64(len(layout.Legend))*rowH + padding
	y := layout.View.HeightFloat() - height - 16
	if y < 16 {
		y = 16
	}
	fmt.Fprintf(b, `  <g id="layer-legend" transform="translate(%.2f %.2f)">`+"\n", x, y)
	fmt.Fprintf(b, `    <rect x="0" y="0" width="%.2f" height="%.2f" rx="10" fill="#fffef9" fill-opacity="0.95" stroke="#d8d2c2"/>`+"\n", width, height)
	fmt.Fprintf(b, `    <text class="legend-text" x="12" y="21" font-size="14" font-weight="700">图层图例</text>`+"\n")
	fmt.Fprintf(b, `    <text class="legend-text" x="%.2f" y="21" text-anchor="end" font-size="10" fill="#6b6f76">%s</text>`+"\n",
		width-12, escape(layout.View.Tier.LabelText()))
	for i, entry := range layout.Legend {
		rowY := headH + float64(i)*rowH
		writeLegendRow(b, entry, rowY, width, layers)
	}
	fmt.Fprintf(b, `  </g>`+"\n")
}

func writeLegendRow(b *bytes.Buffer, entry LegendEntry, y, width float64, layers map[LayerID]Layer) {
	color := entry.Color
	if color == "" {
		color = "#6b7280"
	}
	layer := layers[entry.Layer]
	widthHint := layer.Width
	if widthHint <= 0 {
		widthHint = 2
	}
	fmt.Fprintf(b, `    <g data-legend-layer="%s" data-visible-labels="%d" data-hidden-labels="%d">`+"\n",
		escape(string(entry.Layer)), entry.VisibleLabels, entry.HiddenLabels)
	switch entry.Kind {
	case GeometryPolyline:
		fmt.Fprintf(b, `      <line x1="12" y1="%.2f" x2="26" y2="%.2f" stroke="%s" stroke-width="%.2f"/>`+"\n",
			y+rowCenter(entry)+4, y+rowCenter(entry)+4, escape(color), widthHint)
	case GeometryPoint:
		fmt.Fprintf(b, `      <circle cx="19" cy="%.2f" r="4" fill="%s"/>`+"\n", y+rowCenter(entry)+4, escape(color))
	default:
		fmt.Fprintf(b, `      <rect x="12" y="%.2f" width="14" height="10" rx="2" fill="%s" fill-opacity="0.7"/>`+"\n",
			y+rowCenter(entry)-1, escape(color))
	}
	fmt.Fprintf(b, `      <text class="legend-text" x="34" y="%.2f" font-size="11">%s</text>`+"\n",
		y+rowCenter(entry)+4, escape(entry.Name))
	fmt.Fprintf(b, `      <text class="legend-text" x="%.2f" y="%.2f" text-anchor="end" font-size="10" fill="#6b6f76">%d/%d</text>`+"\n",
		width-12, y+rowCenter(entry)+4, entry.VisibleLabels, entry.TotalLabels)
	fmt.Fprintf(b, `    </g>`+"\n")
}

func rowCenter(entry LegendEntry) float64 {
	return 10.5
}

func escape(s string) string {
	return html.EscapeString(s)
}
