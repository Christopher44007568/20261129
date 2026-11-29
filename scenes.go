package main

import (
	"fmt"
	"math"
)

// renderCrackHighlight builds a side-by-side diagnostic of the same region:
// left  - levels without skirts, T-junction gaps exposed and marked red
// right - same levels with skirts, boundaries highlighted but gaps hidden
func renderCrackHighlight(t *Terrain, center Vec3) error {
	const w, h = 700, 700

	bare := BuildClipmap(t, center.X, center.Z, levelCount, baseSpacing, false)
	bare.ComputeNormals()
	skirted := BuildClipmap(t, center.X, center.Z, levelCount, baseSpacing, true)
	skirted.ComputeNormals()

	cam := Camera{
		Eye:    Vec3{center.X + 90, 62, center.Z + 90},
		Target: Vec3{center.X, 4, center.Z},
		Up:     Vec3{0, 1, 0},
		Width:  w,
		Height: h,
		FOVY:   1.05,
		Near:   1,
		Far:    400,
	}

	fbL := NewFramebuffer(cam)
	fbL.SkyFill(skyTop, skyBottom)
	fbL.DrawClipmap(bare)
	highlightSeams(fbL, bare, true)

	fbR := NewFramebuffer(cam)
	fbR.SkyFill(skyTop, skyBottom)
	fbR.DrawClipmap(skirted)
	highlightSeams(fbR, skirted, false)

	legendBar := RGB{0.08, 0.08, 0.1}
	fbL.DrawScreenRect(0, 0, 250, 30, legendBar)
	fbR.DrawScreenRect(0, 0, 250, 30, legendBar)
	// Left panel legend: red disc = T-crack, yellow line = level boundary.
	fbL.DrawScreenRect(12, 9, 12, 12, crackRed)
	fbL.DrawScreenRect(70, 14, 26, 3, seamColor)
	// Right panel legend: yellow line = boundary, dark block = skirt.
	fbR.DrawScreenRect(12, 14, 26, 3, seamColor)
	fbR.DrawScreenRect(70, 9, 12, 12, colorSkirt)

	combined := ComposeSideBySide(fbL.Present(), fbR.Present(), 8)
	return SavePNG("artifacts/crack_highlight.png", combined)
}

// renderSlipTest renders the same fixed world region from two camera centers.
// Because color and height are world-anchored, pixels inside the region that
// belongs to the finest level in both frames must be bit-identical.
func renderSlipTest(t *Terrain) (string, error) {
	const slipLevels = 2
	c0 := Vec3{X: 8, Y: 0, Z: 8}
	// Move by several coarsest-lattice steps so the clipmap genuinely shifts.
	coarsest := baseSpacing * float64(int(1)<<(slipLevels-1))
	c1 := Vec3{X: c0.X + 6*coarsest, Y: 0, Z: c0.Z + 6*coarsest}

	cm0 := BuildClipmap(t, c0.X, c0.Z, slipLevels, baseSpacing, true)
	cm1 := BuildClipmap(t, c1.X, c1.Z, slipLevels, baseSpacing, true)
	cm0.ComputeNormals()
	cm1.ComputeNormals()

	// Wide fixed-world view showing both clipmap centers and their footprints.
	wideCenter := Vec3{X: (c0.X + c1.X) / 2, Z: (c0.Z + c1.Z) / 2}
	wideCam := Camera{
		Eye:         Vec3{wideCenter.X, 180, wideCenter.Z},
		Target:      Vec3{wideCenter.X, 0, wideCenter.Z},
		Up:          Vec3{0, 0, -1},
		Width:       500,
		Height:      500,
		OrthoHeight: 20,
		Near:        1,
		Far:         360,
	}
	fbW0 := NewFramebuffer(wideCam)
	fbW0.SkyFill(RGB{0.9, 0.93, 0.95}, RGB{0.9, 0.93, 0.95})
	fbW0.DrawClipmap(cm0)
	drawCenterMarker(fbW0, cm0)
	fbW1 := NewFramebuffer(wideCam)
	fbW1.SkyFill(RGB{0.9, 0.93, 0.95}, RGB{0.9, 0.93, 0.95})
	fbW1.DrawClipmap(cm1)
	drawCenterMarker(fbW1, cm1)

	// Fixed-world orthographic camera: identical projection in both frames.
	viewCenter := Vec3{X: (c0.X + c1.X) / 2, Z: (c0.Z + c1.Z) / 2}
	// Level 0 spans gridHalf*baseSpacing on each side of its center. View
	// only the rectangle covered by level 0 in BOTH frames (with a small
	// inset so level-1 flange/skirt edges never enter the comparison), so
	// every rendered pixel comes from identical world-anchored geometry.
	// Use a conservative central ROI strictly inside both level-0 footprints
	// and well away from any level-1 flange or skirt geometry.
	ortho := 2.0
	cam := Camera{
		Eye:         Vec3{viewCenter.X, 180, viewCenter.Z},
		Target:      Vec3{viewCenter.X, 0, viewCenter.Z},
		Up:          Vec3{0, 0, -1},
		Width:       500,
		Height:      500,
		OrthoHeight: ortho,
		Near:        1,
		Far:         360,
	}

	fb0 := NewFramebuffer(cam)
	fb0.SkyFill(RGB{0.9, 0.93, 0.95}, RGB{0.9, 0.93, 0.95})
	fb0.DrawClipmap(cm0)
	img0 := fb0.Present()

	fb1 := NewFramebuffer(cam)
	fb1.SkyFill(RGB{0.9, 0.93, 0.95}, RGB{0.9, 0.93, 0.95})
	fb1.DrawClipmap(cm1)
	img1 := fb1.Present()

	imgWide0 := fbW0.Present()
	imgWide1 := fbW1.Present()
	if err := SavePNG("artifacts/center_move_a.png", imgWide0); err != nil {
		return "", err
	}
	if err := SavePNG("artifacts/center_move_b.png", imgWide1); err != nil {
		return "", err
	}

	diff, count, maxDelta := DiffImage(img0, img1)
	if err := SavePNG("artifacts/slip_diff.png", diff); err != nil {
		return "", err
	}

	// Control: identical center must produce a bit-identical image, proving
	// any nonzero count below comes from motion rather than nondeterminism.
	ctrl0 := BuildClipmap(t, c0.X, c0.Z, slipLevels, baseSpacing, true)
	ctrl1 := BuildClipmap(t, c0.X, c0.Z, slipLevels, baseSpacing, true)
	ctrl0.ComputeNormals()
	ctrl1.ComputeNormals()
	fbC0 := NewFramebuffer(cam)
	fbC0.SkyFill(RGB{0.9, 0.93, 0.95}, RGB{0.9, 0.93, 0.95})
	fbC0.DrawClipmap(ctrl0)
	fbC1 := NewFramebuffer(cam)
	fbC1.SkyFill(RGB{0.9, 0.93, 0.95}, RGB{0.9, 0.93, 0.95})
	fbC1.DrawClipmap(ctrl1)
	_, controlDiffs, _ := DiffImage(fbC0.Present(), fbC1.Present())

	// Boundary boxes show the finest-level footprints of each frame.
	report := fmt.Sprintf(
		"slip test: center %.0f,%.0f -> %.0f,%.0f | overlap orthoHeight=%.1f\n",
		c0.X, c0.Z, c1.X, c1.Z, ortho)
	report += fmt.Sprintf(
		"  moved-center differing pixels=%d maxChannelDelta=%d (want 0)\n", count, maxDelta)
	report += fmt.Sprintf("  same-center control differing pixels=%d (want 0)\n", controlDiffs)
	return report, nil
}

// drawCenterMarker overlays a center cross and the finest-level footprint so
// the camera-follow behavior is visible in the top-down movement images.
func drawCenterMarker(fb *Framebuffer, cm *Clipmap) {
	marker := RGB{0.05, 0.25, 0.95}
	cx, cz := cm.Center.X, cm.Center.Z
	radius := gridHalf * baseSpacing
	lift := 40.0
	fb.DrawWorldLineOverlay(Vec3{cx - radius, lift, cz}, Vec3{cx + radius, lift, cz}, marker, 1)
	fb.DrawWorldLineOverlay(Vec3{cx, lift, cz - radius}, Vec3{cx, lift, cz + radius}, marker, 1)
	corners := [4]Vec3{
		{cx - radius, lift, cz - radius},
		{cx + radius, lift, cz - radius},
		{cx + radius, lift, cz + radius},
		{cx - radius, lift, cz + radius},
	}
	for i := 0; i < 4; i++ {
		fb.DrawWorldLineOverlay(corners[i], corners[(i+1)%4], marker, 1)
	}
}

func (cm *Clipmap) textReport() string {
	perLevel := map[int][2]float64{}
	for _, s := range cm.Seams {
		v := perLevel[s.Level]
		v[0] = math.Max(v[0], s.Gap)
		v[1] += s.Gap
		perLevel[s.Level] = v
	}
	report := fmt.Sprintf(
		"clipmap: levels=%d baseSpacing=%.1f vertices=%d triangles=%d seams=%d\n",
		len(cm.Levels), cm.BaseSpacing, len(cm.Vertices), len(cm.Triangles), len(cm.Seams))
	for i := 1; i < len(cm.Levels); i++ {
		v := perLevel[i]
		count := gridHalf * 4
		report += fmt.Sprintf(
			"  level %d boundary: maxGap=%.4f avgGap=%.4f (spacing %.1f)\n",
			i, v[0], v[1]/float64(count), cm.Levels[i].Spacing)
	}
	report += fmt.Sprintf("worst T-junction gap=%.4f skirt depth=%.4f coverage=%.2fx\n",
		cm.MaxGap, cm.SkirtDepth, cm.SkirtDepth/math.Max(cm.MaxGap, 1e-9))
	return report
}
