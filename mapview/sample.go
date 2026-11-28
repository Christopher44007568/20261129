package mapview

// SampleMap returns a deterministic fictional city used by the CLI and
// integration checks. Its label anchors intentionally include near-collisions
// so priority avoidance is visible at every detail level.
func SampleMap() Map {
	return Map{
		Name:   "云川市",
		Bounds: Bounds{MinX: 0, MinY: 0, MaxX: 5200, MaxY: 3400},
		Layers: []Layer{
			{ID: "district", Name: "行政区", Color: "#d6c6a5", Kind: GeometryPolygon, Order: 0, Width: 1, Opacity: 0.22},
			{ID: "water", Name: "水系", Color: "#9cc9df", Kind: GeometryPolygon, Order: 1, Width: 1, Opacity: 0.62},
			{ID: "park", Name: "绿地", Color: "#afc99a", Kind: GeometryPolygon, Order: 2, Width: 1, Opacity: 0.55},
			{ID: "arterial", Name: "主干道", Color: "#d45d3e", Kind: GeometryPolyline, Order: 3, Width: 5},
			{ID: "local-road", Name: "支路", Color: "#aaa69d", Kind: GeometryPolyline, Order: 4, Width: 1.8},
			{ID: "place", Name: "地名", Color: "#30353a", Kind: GeometryPoint, Order: 5, Width: 3.5},
			{ID: "poi", Name: "兴趣点", Color: "#795b8f", Kind: GeometryPoint, Order: 6, Width: 2.8},
		},
		Features: []Feature{
			polygonFeature("north-district", "district",
				[]WorldPoint{{X: 1200, Y: 2100}, {X: 4000, Y: 2100}, {X: 4000, Y: 3400}, {X: 1200, Y: 3400}}),
			polygonFeature("old-district", "district",
				[]WorldPoint{{X: 1500, Y: 1050}, {X: 2450, Y: 1050}, {X: 2450, Y: 2000}, {X: 1500, Y: 2000}}),
			polygonFeature("east-district", "district",
				[]WorldPoint{{X: 3300, Y: 1250}, {X: 4650, Y: 1250}, {X: 4650, Y: 2450}, {X: 3300, Y: 2450}}),
			waterFeature(),
			polygonFeature("central-park", "park",
				[]WorldPoint{{X: 2870, Y: 1290}, {X: 3320, Y: 1290}, {X: 3320, Y: 1570}, {X: 2870, Y: 1570}}),
			polygonFeature("riverside-park", "park",
				[]WorldPoint{{X: 1940, Y: 1880}, {X: 2260, Y: 1850}, {X: 2360, Y: 2080}, {X: 2050, Y: 2140}}),
			polylineFeature("central-avenue", "arterial",
				[]WorldPoint{{X: 2600, Y: 0}, {X: 2600, Y: 3400}},
				primaryLabel("中央大道", 800, 2600, 1150, 14, 0)),
			polylineFeature("river-expressway", "arterial",
				[]WorldPoint{{X: 1550, Y: 3400}, {X: 1730, Y: 2820}, {X: 2020, Y: 2110}, {X: 2310, Y: 1240}, {X: 2500, Y: 0}},
				primaryLabel("滨河快速路", 760, 1550, 2650, -24, 0)),
			polylineFeature("north-ring", "arterial",
				[]WorldPoint{{X: 700, Y: 2450}, {X: 4500, Y: 2450}},
				secondaryLabel("北环大道", 520, 3450, 2480)),
			polylineFeature("east-road", "arterial",
				[]WorldPoint{{X: 3650, Y: 0}, {X: 3650, Y: 3400}},
				secondaryLabel("东港路", 500, 3690, 2050)),
			polylineFeature("west-road", "arterial",
				[]WorldPoint{{X: 1200, Y: 700}, {X: 1500, Y: 3000}},
				secondaryLabel("西山路", 460, 1360, 1850)),

			polylineFeature("wutong-street", "local-road",
				[]WorldPoint{{X: 2600, Y: 1950}, {X: 3300, Y: 2100}, {X: 3900, Y: 1900}},
				tertiaryLabel("梧桐街", 230, 3020, 2050)),
			polylineFeature("academy-lane", "local-road",
				[]WorldPoint{{X: 2200, Y: 1200}, {X: 2900, Y: 1300}},
				tertiaryLabel("书院巷", 220, 2550, 1250)),
			polylineFeature("harbor-road", "local-road",
				[]WorldPoint{{X: 2400, Y: 700}, {X: 3300, Y: 650}},
				tertiaryLabel("港前路", 210, 2850, 680)),

			pointFeature("city", "place", 2600, 1650, cityLabel()),
			pointFeature("north-bank", "place", 2800, 2600, secondaryLabel("北岸区", 610, 2800, 2600)),
			pointFeature("qingliu", "place", 3500, 2250, secondaryLabel("青柳区", 580, 3500, 2250)),
			pointFeature("south-port", "place", 2600, 720, secondaryLabel("南港", 560, 2600, 720)),
			pointFeature("old-town", "place", 1850, 1600, tertiaryLabel("旧城", 320, 1850, 1600)),
			pointFeature("university", "place", 2200, 2070, tertiaryLabel("云川大学", 180, 2200, 2070)),

			pointFeature("station", "poi", 3100, 2000, secondaryLabel("云川站", 500, 3100, 2000)),
			pointFeature("museum", "poi", 3150, 1500, tertiaryLabel("云川博物馆", 190, 3150, 1500)),
			pointFeature("bookshop", "poi", 3170, 1510, tertiaryLabel("云川书店", 120, 3170, 1510)),
			pointFeature("plaza", "poi", 2450, 2100, tertiaryLabel("市民广场", 170, 2450, 2100)),
			pointFeature("wharf", "poi", 2250, 760, tertiaryLabel("云川码头", 150, 2250, 760)),
		},
	}
}

// SampleViews returns the requested large, medium, and small map views.
func SampleViews() []View {
	return []View{
		{
			ID: "large", Title: "大图 · 城市核心", Tier: ViewLarge,
			Width: 1180, Height: 820, Center: WorldPoint{X: 2600, Y: 1650},
			PixelsPerWorldUnit: 0.35, Background: "#f2eee2", LabelCollisionPadding: 6,
		},
		{
			ID: "medium", Title: "中图 · 城区", Tier: ViewMedium,
			Width: 980, Height: 680, Center: WorldPoint{X: 2600, Y: 1650},
			PixelsPerWorldUnit: 0.22, Background: "#f2eee2", LabelCollisionPadding: 6,
		},
		{
			ID: "small", Title: "小图 · 全市", Tier: ViewSmall,
			Width: 760, Height: 540, Center: WorldPoint{X: 2600, Y: 1650},
			PixelsPerWorldUnit: 0.13, Background: "#f2eee2", LabelCollisionPadding: 6,
		},
	}
}

func waterFeature() Feature {
	return polygonFeature("yun-river", "water",
		[]WorldPoint{
			{X: 1840, Y: 0}, {X: 2160, Y: 0}, {X: 2370, Y: 780},
			{X: 2260, Y: 1420}, {X: 2020, Y: 2050}, {X: 1770, Y: 2720},
			{X: 1630, Y: 3400}, {X: 1320, Y: 3400}, {X: 1520, Y: 2640},
			{X: 1800, Y: 1970}, {X: 1990, Y: 1320}, {X: 2080, Y: 720},
		}).withLabel(primaryLabel("云川江", 920, 2100, 2250, 0, 0))
}

func cityLabel() *Label {
	return &Label{
		Text: "云川市", Tier: TierPrimary, Priority: 1000,
		WorldAnchor: WorldPoint{X: 2600, Y: 1650},
		Style:       TextStyle{FontSize: 30, Weight: 700, LetterSpacing: 1},
	}
}

func primaryLabel(text string, priority int, x, y, offsetX, offsetY float64) *Label {
	return &Label{
		Text: text, Tier: TierPrimary, Priority: priority,
		WorldAnchor:  WorldPoint{X: x, Y: y},
		OffsetPixels: ScreenPoint{X: offsetX, Y: offsetY},
	}
}

func secondaryLabel(text string, priority int, x, y float64) *Label {
	return &Label{
		Text: text, Tier: TierSecondary, Priority: priority,
		WorldAnchor: WorldPoint{X: x, Y: y},
	}
}

func tertiaryLabel(text string, priority int, x, y float64) *Label {
	return &Label{
		Text: text, Tier: TierTertiary, Priority: priority,
		WorldAnchor: WorldPoint{X: x, Y: y},
	}
}

func pointFeature(id string, layer LayerID, x, y float64, label *Label) Feature {
	return Feature{
		ID: id, Layer: layer, Kind: GeometryPoint,
		Geometry: []WorldPoint{{X: x, Y: y}}, Label: label,
	}
}

func polylineFeature(id string, layer LayerID, geometry []WorldPoint, label *Label) Feature {
	return Feature{ID: id, Layer: layer, Kind: GeometryPolyline, Geometry: geometry, Label: label}
}

func polygonFeature(id string, layer LayerID, geometry []WorldPoint) Feature {
	return Feature{ID: id, Layer: layer, Kind: GeometryPolygon, Geometry: geometry}
}

func (f Feature) withLabel(label *Label) Feature {
	f.Label = label
	return f
}
