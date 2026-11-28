package vrfocus

import (
	"image"
	"math"
)

func buildComfortMap(
	cfg Config,
	cue FocusCue,
	cal ResolvedCalibration,
	left *Frame,
	worldDisparity float64,
) (*image.RGBA, ComfortStats) {
	maxH := cfg.MaxFusibleDisparityPx()
	maxV := cfg.MaxVerticalDisparityPx()
	cuePenalty := math.Hypot(
		cal.AppliedResidualPx/maxH,
		cal.AppliedVerticalPx/maxV,
	)

	heat := image.NewRGBA(image.Rect(0, 0, cfg.Width, cfg.Height))
	stats := ComfortStats{Minimum: 1, Maximum: 0}
	belowHalf := 0
	rightOrigin := cfg.EyeOrigin(Right)

	for y := 0; y < cfg.Height; y++ {
		for x := 0; x < cfg.Width; x++ {
			i := y*cfg.Width + x
			pixelX := float64(x) + 0.5

			scenePenalty := 1.0
			rel := left.World[i].Sub(rightOrigin)
			if rel.Z > 1e-6 {
				rightX := cfg.projectRelative(rel).X
				residualPx := (rightX - pixelX) - worldDisparity
				scenePenalty = math.Abs(residualPx) / maxH
			}

			dx := pixelX - left.CueAnchor.X
			dy := float64(y) + 0.5 - left.CueAnchor.Y
			eccentricity := PixelOffsetToDegrees(math.Hypot(dx, dy), cfg.FocalPx)
			mask := cue.AttentionMask(eccentricity)
			penalty := math.Max(scenePenalty, cuePenalty*mask)
			score := clamp(1-penalty, 0, 1)

			offset := heat.PixOffset(x, y)
			color := comfortColor(score)
			heat.Pix[offset+0] = color[0]
			heat.Pix[offset+1] = color[1]
			heat.Pix[offset+2] = color[2]
			heat.Pix[offset+3] = 255

			stats.Minimum = math.Min(stats.Minimum, score)
			stats.Maximum = math.Max(stats.Maximum, score)
			stats.Mean += score
			if score < 0.5 {
				belowHalf++
			}
		}
	}
	count := float64(cfg.Width * cfg.Height)
	stats.Mean /= count
	stats.BelowHalfPct = 100 * float64(belowHalf) / count
	return heat, stats
}

func comfortColor(score float64) [4]uint8 {
	red := [3]float64{214, 47, 39}
	yellow := [3]float64{244, 177, 36}
	green := [3]float64{30, 190, 117}
	from, to := red, green
	t := score
	if score < 0.5 {
		to = yellow
		t = score * 2
	} else {
		from = yellow
		t = (score - 0.5) * 2
	}
	return [4]uint8{
		uint8(math.Round(from[0] + (to[0]-from[0])*t)),
		uint8(math.Round(from[1] + (to[1]-from[1])*t)),
		uint8(math.Round(from[2] + (to[2]-from[2])*t)),
		255,
	}
}
