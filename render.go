package vrfocus

import (
	"errors"
	"image"
	"math"
)

// FocusCue controls a photometric attention field. All angular sizes are
// measured from the cue anchor, so both eyes receive the same visual profile.
type FocusCue struct {
	AttentionRadiusDeg float64 `json:"attention_radius_deg"`
	PeripheralStartDeg float64 `json:"peripheral_start_deg"`
	PeripheralEndDeg   float64 `json:"peripheral_end_deg"`
	PeripheralFloor    float64 `json:"peripheral_floor"`
	AttentionBoost     float64 `json:"attention_boost"`
}

func DefaultFocusCue() FocusCue {
	return FocusCue{
		AttentionRadiusDeg: 6.5,
		PeripheralStartDeg: 7.0,
		PeripheralEndDeg:   25.0,
		PeripheralFloor:    0.30,
		AttentionBoost:     0.72,
	}
}

func (c FocusCue) Validate() error {
	if !isFinite(c.AttentionRadiusDeg) || c.AttentionRadiusDeg <= 0 {
		return errors.New("attention radius must be positive")
	}
	if !isFinite(c.PeripheralStartDeg) || !isFinite(c.PeripheralEndDeg) ||
		c.PeripheralStartDeg < 0 || c.PeripheralEndDeg <= c.PeripheralStartDeg {
		return errors.New("peripheral attenuation range is invalid")
	}
	if !isFinite(c.PeripheralFloor) || c.PeripheralFloor < 0 || c.PeripheralFloor > 1 {
		return errors.New("peripheral floor must be in [0,1]")
	}
	if !isFinite(c.AttentionBoost) || c.AttentionBoost < 0 {
		return errors.New("attention boost must be non-negative")
	}
	return nil
}

// Gain returns the linear-light multiplier at an angular eccentricity.
func (c FocusCue) Gain(eccentricityDeg float64) float64 {
	attention := math.Exp(-0.5 * math.Pow(eccentricityDeg/c.AttentionRadiusDeg, 2))
	fade := smoothstep(c.PeripheralStartDeg, c.PeripheralEndDeg, eccentricityDeg)
	peripheral := 1 - (1-c.PeripheralFloor)*fade
	return peripheral * (1 + c.AttentionBoost*attention)
}

// AttentionMask is the smooth support of the focus cue, used by the comfort
// map so calibration error is reported only where the cue is visible.
func (c FocusCue) AttentionMask(eccentricityDeg float64) float64 {
	return math.Exp(-0.5 * math.Pow(eccentricityDeg/c.AttentionRadiusDeg, 2))
}

func smoothstep(edge0, edge1, x float64) float64 {
	t := clamp((x-edge0)/(edge1-edge0), 0, 1)
	return t * t * (3 - 2*t)
}

// Frame contains one eye's photometric result and the unchanged world-space
// geometry that produced it.
type Frame struct {
	Eye       Eye
	Image     *image.RGBA
	Depth     []float64
	World     []Vec3
	CueAnchor Vec2
}

// ComfortStats summarizes the per-pixel relative-disparity comfort score.
type ComfortStats struct {
	Minimum      float64 `json:"minimum"`
	Mean         float64 `json:"mean"`
	Maximum      float64 `json:"maximum"`
	BelowHalfPct float64 `json:"below_half_pct"`
}

// StereoResult is a complete render plus the safety values used to make it.
type StereoResult struct {
	Config                  Config
	Cue                     FocusCue
	Scene                   Scene
	Calibration             ResolvedCalibration
	Left                    *Frame
	Right                   *Frame
	Comfort                 *image.RGBA
	ComfortStats            ComfortStats
	TargetLeftPx            Vec2
	TargetRightPx           Vec2
	WorldTargetDisparityPx  float64
	CueResidualDisparityPx  float64
	CueResidualDisparityDeg float64
	TargetConvergenceDeg    float64
	CueWithinFusibleRange   bool
}

// Render creates both eye images and a comfort heatmap. Calibration offsets
// are consumed only by the cue field; Scene and ray origins never depend on
// them, so the world-space geometry is identical for any calibration.
func Render(cfg Config, scene Scene, cue FocusCue, cal Calibration) (*StereoResult, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if err := scene.Validate(); err != nil {
		return nil, err
	}
	if err := cue.Validate(); err != nil {
		return nil, err
	}
	resolved, err := cfg.ResolveCalibration(cal)
	if err != nil {
		return nil, err
	}

	targetLeft, err := cfg.Project(Left, scene.FocusTarget)
	if err != nil {
		return nil, err
	}
	targetRight, err := cfg.Project(Right, scene.FocusTarget)
	if err != nil {
		return nil, err
	}
	worldDisparity := targetRight.X - targetLeft.X
	targetConvergence := math.Atan2(math.Abs(worldDisparity), cfg.FocalPx) * 180 / math.Pi

	left, err := renderEye(cfg, scene, cue, Left, targetLeft.Add(resolved.AppliedLeft))
	if err != nil {
		return nil, err
	}
	right, err := renderEye(cfg, scene, cue, Right, targetRight.Add(resolved.AppliedRight))
	if err != nil {
		return nil, err
	}
	comfort, stats := buildComfortMap(cfg, cue, resolved, left, worldDisparity)

	return &StereoResult{
		Config:                  cfg,
		Cue:                     cue,
		Scene:                   scene,
		Calibration:             resolved,
		Left:                    left,
		Right:                   right,
		Comfort:                 comfort,
		ComfortStats:            stats,
		TargetLeftPx:            targetLeft,
		TargetRightPx:           targetRight,
		WorldTargetDisparityPx:  worldDisparity,
		CueResidualDisparityPx:  resolved.AppliedResidualPx,
		CueResidualDisparityDeg: resolved.AppliedResidualDeg,
		TargetConvergenceDeg:    targetConvergence,
		CueWithinFusibleRange: math.Abs(resolved.AppliedResidualPx) <= resolved.FusionLimitPx+1e-9 &&
			math.Abs(resolved.AppliedVerticalPx) <= resolved.VerticalLimitPx+1e-9,
	}, nil
}

func renderEye(cfg Config, scene Scene, cue FocusCue, eye Eye, anchor Vec2) (*Frame, error) {
	count := cfg.Width * cfg.Height
	frame := &Frame{
		Eye:       eye,
		Image:     image.NewRGBA(image.Rect(0, 0, cfg.Width, cfg.Height)),
		Depth:     make([]float64, count),
		World:     make([]Vec3, count),
		CueAnchor: anchor,
	}
	origin := cfg.EyeOrigin(eye)
	for y := 0; y < cfg.Height; y++ {
		for x := 0; x < cfg.Width; x++ {
			i := y*cfg.Width + x
			dir := cfg.RayDirection(eye, float64(x)+0.5, float64(y)+0.5)
			h := scene.Raycast(origin, dir)
			frame.Depth[i] = h.Point.Z
			frame.World[i] = h.Point

			dx := float64(x) + 0.5 - anchor.X
			dy := float64(y) + 0.5 - anchor.Y
			eccentricity := PixelOffsetToDegrees(math.Hypot(dx, dy), cfg.FocalPx)
			color := scene.shade(h, dir).Scale(cue.Gain(eccentricity))
			setPixel(frame.Image, x, y, color)
		}
	}
	return frame, nil
}

func setPixel(img *image.RGBA, x, y int, color rgb) {
	offset := img.PixOffset(x, y)
	img.Pix[offset+0] = encodeChannel(color.R)
	img.Pix[offset+1] = encodeChannel(color.G)
	img.Pix[offset+2] = encodeChannel(color.B)
	img.Pix[offset+3] = 255
}

func encodeChannel(v float64) uint8 {
	v = 1 - math.Exp(-math.Max(0, v)*1.8)
	v = clamp(v, 0, 1)
	if v <= 0.0031308 {
		v *= 12.92
	} else {
		v = 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	return uint8(math.Round(clamp(v, 0, 1) * 255))
}
