package mapview

import (
	"math"
	"testing"
)

func testView(tier ViewTier) View {
	return View{
		ID: "test", Title: "test", Tier: tier,
		Width: 600, Height: 400, Center: WorldPoint{X: 0, Y: 0},
		PixelsPerWorldUnit: 1, LabelCollisionPadding: 4,
	}
}

func twoLabelMap(includeLow bool) Map {
	features := []Feature{
		pointFeature("high", "place", 0, 0, &Label{
			Text: "HIGH", Tier: TierPrimary, Priority: 100,
			WorldAnchor: WorldPoint{X: 0, Y: 0},
			Style:       TextStyle{FontSize: 20, Weight: 700},
		}),
	}
	if includeLow {
		features = append(features, pointFeature("low", "place", 0, 0, &Label{
			Text: "LOW", Tier: TierSecondary, Priority: 10,
			WorldAnchor: WorldPoint{X: 0, Y: 0},
			Style:       TextStyle{FontSize: 20, Weight: 500},
		}))
	}
	return Map{
		Name:     "two labels",
		Layers:   []Layer{{ID: "place", Name: "地名", Color: "#333", Kind: GeometryPoint, Order: 0}},
		Features: features,
	}
}

func TestPriorityAvoidanceHidesWithoutMoving(t *testing.T) {
	view := testView(ViewLarge)
	layout, err := LayoutMap(twoLabelMap(true), view)
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Labels) != 1 {
		t.Fatalf("visible labels = %d, want 1", len(layout.Labels))
	}
	high := layout.Labels[0]
	if high.FeatureID != "high" {
		t.Fatalf("visible feature = %q, want high", high.FeatureID)
	}
	if len(layout.Hidden) != 1 || layout.Hidden[0].FeatureID != "low" {
		t.Fatalf("hidden labels = %+v, want low", layout.Hidden)
	}
	if layout.Hidden[0].Reason != HiddenByCollision {
		t.Fatalf("hide reason = %q, want %q", layout.Hidden[0].Reason, HiddenByCollision)
	}

	wantAnchor := view.Project(high.WorldAnchor)
	if !nearlyEqual(high.Anchor.X, wantAnchor.X) || !nearlyEqual(high.Anchor.Y, wantAnchor.Y) {
		t.Fatalf("anchor = %+v, want projection %+v", high.Anchor, wantAnchor)
	}
	wantCenterX := wantAnchor.X + high.OffsetPixels.X
	wantCenterY := wantAnchor.Y + high.OffsetPixels.Y
	centerX := high.Box.X + high.Box.Width/2
	centerY := high.Box.Y + high.Box.Height/2
	if !nearlyEqual(centerX, wantCenterX) || !nearlyEqual(centerY, wantCenterY) {
		t.Fatalf("label box center = (%v, %v), want anchor+offset (%v, %v)",
			centerX, centerY, wantCenterX, wantCenterY)
	}

	withoutLow, err := LayoutMap(twoLabelMap(false), view)
	if err != nil {
		t.Fatal(err)
	}
	if len(withoutLow.Labels) != 1 {
		t.Fatalf("visible labels without low = %d, want 1", len(withoutLow.Labels))
	}
	highWithoutLow := withoutLow.Labels[0]
	if high != highWithoutLow {
		t.Fatalf("high-priority placement drifted after low-priority removal:\nwith low: %+v\nwithout:  %+v",
			high, highWithoutLow)
	}
}

func TestHierarchyRemovesWholeTiers(t *testing.T) {
	m := SampleMap()
	views := SampleViews()
	for _, view := range views {
		layout, err := LayoutMap(m, view)
		if err != nil {
			t.Fatalf("%s: %v", view.ID, err)
		}
		for _, placement := range layout.Labels {
			if !view.Tier.Allows(placement.Tier) {
				t.Fatalf("%s paints disallowed tier %s on %s", view.ID, placement.Tier, placement.FeatureID)
			}
		}
		tierHidden := make(map[LabelTier]int)
		for _, hidden := range layout.Hidden {
			if hidden.Reason != HiddenByTier {
				continue
			}
			if view.Tier.Allows(hidden.Tier) {
				t.Fatalf("%s hides allowed tier %s on %s", view.ID, hidden.Tier, hidden.FeatureID)
			}
			tierHidden[hidden.Tier]++
		}
		switch view.Tier {
		case ViewLarge:
			if tierHidden[TierPrimary]+tierHidden[TierSecondary]+tierHidden[TierTertiary] != 0 {
				t.Fatalf("large hidden tiers = %v, want none", tierHidden)
			}
		case ViewMedium:
			if tierHidden[TierTertiary] == 0 {
				t.Fatal("medium did not remove tertiary labels")
			}
		case ViewSmall:
			if tierHidden[TierSecondary] == 0 || tierHidden[TierTertiary] == 0 {
				t.Fatalf("small tier cuts = %v, want secondary and tertiary", tierHidden)
			}
		}
	}
}

func TestPrimaryTypographyDoesNotShrink(t *testing.T) {
	m := SampleMap()
	views := SampleViews()
	var citySize float64
	for i, view := range views {
		layout, err := LayoutMap(m, view)
		if err != nil {
			t.Fatal(err)
		}
		var city *LabelPlacement
		for j := range layout.Labels {
			if layout.Labels[j].FeatureID == "city" {
				city = &layout.Labels[j]
				break
			}
		}
		if city == nil {
			t.Fatalf("%s dropped the primary city label", view.ID)
		}
		if i == 0 {
			citySize = city.Style.FontSize
			continue
		}
		if city.Style.FontSize != citySize {
			t.Fatalf("%s city font size = %v, want unchanged %v", view.ID, city.Style.FontSize, citySize)
		}
	}
	if citySize != 30 {
		t.Fatalf("city font size = %v, want 30", citySize)
	}
}

func TestLegendSurvivesHiddenLabels(t *testing.T) {
	m := SampleMap()
	var small View
	for _, view := range SampleViews() {
		if view.Tier == ViewSmall {
			small = view
		}
	}
	layout, err := LayoutMap(m, small)
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Legend) != len(m.Layers) {
		t.Fatalf("legend entries = %d, want all %d layers", len(layout.Legend), len(m.Layers))
	}
	poi := legendEntry(t, layout, "poi")
	if poi.VisibleLabels != 0 || poi.TotalLabels == 0 || poi.HiddenLabels != poi.TotalLabels {
		t.Fatalf("poi legend = %+v, want all labels hidden but entry retained", poi)
	}
	local := legendEntry(t, layout, "local-road")
	if local.VisibleLabels != 0 || local.TotalLabels == 0 {
		t.Fatalf("local-road legend = %+v, want retained with hidden labels", local)
	}
	for _, entry := range layout.Legend {
		if entry.Name == "" {
			t.Fatalf("legend entry for %q has no name", entry.Layer)
		}
	}
}

func TestWorldAnchorRoundTrip(t *testing.T) {
	view := testView(ViewLarge)
	for _, point := range []WorldPoint{{X: 0, Y: 0}, {X: 40, Y: -25}, {X: -120, Y: 75}} {
		screen := view.Project(point)
		got := view.ToWorld(screen)
		if !nearlyEqual(got.X, point.X) || !nearlyEqual(got.Y, point.Y) {
			t.Fatalf("round trip %+v -> %+v -> %+v", point, screen, got)
		}
	}
}

func legendEntry(t *testing.T, layout Layout, layer LayerID) LegendEntry {
	t.Helper()
	for _, entry := range layout.Legend {
		if entry.Layer == layer {
			return entry
		}
	}
	t.Fatalf("legend has no entry for %q", layer)
	return LegendEntry{}
}

func nearlyEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}
