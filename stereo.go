package vrfocus

import (
	"errors"
	"fmt"
	"math"
)

// Vec2 is a point or offset in display pixels.
type Vec2 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func (v Vec2) Add(o Vec2) Vec2 {
	return Vec2{X: v.X + o.X, Y: v.Y + o.Y}
}

func (v Vec2) Sub(o Vec2) Vec2 {
	return Vec2{X: v.X - o.X, Y: v.Y - o.Y}
}

// Vec3 is a world-space position in meters. X points right, Y points up,
// and Z points away from the viewer.
type Vec3 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

func (v Vec3) Add(o Vec3) Vec3 {
	return Vec3{X: v.X + o.X, Y: v.Y + o.Y, Z: v.Z + o.Z}
}

func (v Vec3) Sub(o Vec3) Vec3 {
	return Vec3{X: v.X - o.X, Y: v.Y - o.Y, Z: v.Z - o.Z}
}

func (v Vec3) Scale(s float64) Vec3 {
	return Vec3{X: v.X * s, Y: v.Y * s, Z: v.Z * s}
}

func (v Vec3) Dot(o Vec3) float64 {
	return v.X*o.X + v.Y*o.Y + v.Z*o.Z
}

func (v Vec3) Length() float64 {
	return math.Sqrt(v.Dot(v))
}

func (v Vec3) Normalize() Vec3 {
	n := v.Length()
	if n == 0 {
		return Vec3{}
	}
	return v.Scale(1 / n)
}

func (v Vec3) IsFinite() bool {
	return !math.IsNaN(v.X) && !math.IsInf(v.X, 0) &&
		!math.IsNaN(v.Y) && !math.IsInf(v.Y, 0) &&
		!math.IsNaN(v.Z) && !math.IsInf(v.Z, 0)
}

// Eye identifies one side of a stereo pair.
type Eye int

const (
	Left Eye = iota
	Right
)

func (e Eye) String() string {
	if e == Left {
		return "left"
	}
	return "right"
}

// Config describes a parallel-view stereo display. Width and Height are the
// per-eye render dimensions, and FocalPx is the common focal length in pixels.
type Config struct {
	Width                   int     `json:"width"`
	Height                  int     `json:"height"`
	FocalPx                 float64 `json:"focal_px"`
	IPD                     float64 `json:"ipd_m"`
	MaxFusibleDisparityDeg  float64 `json:"max_fusible_disparity_deg"`
	MaxVerticalDisparityDeg float64 `json:"max_vertical_disparity_deg"`
}

// DefaultConfig returns a 640x360 stereo view with a 64 mm interpupillary
// distance and a conservative one-degree cue-fusion limit.
func DefaultConfig() Config {
	return Config{
		Width:                   640,
		Height:                  360,
		FocalPx:                 554,
		IPD:                     0.064,
		MaxFusibleDisparityDeg:  1.0,
		MaxVerticalDisparityDeg: 0.3,
	}
}

func (c Config) Validate() error {
	if c.Width < 2 || c.Height < 2 {
		return errors.New("render dimensions must be at least 2x2")
	}
	if !isFinite(c.FocalPx) || c.FocalPx <= 0 {
		return errors.New("focal length must be positive")
	}
	if !isFinite(c.IPD) || c.IPD <= 0 {
		return errors.New("IPD must be positive")
	}
	if !isFinite(c.MaxFusibleDisparityDeg) || c.MaxFusibleDisparityDeg <= 0 {
		return errors.New("fusible disparity must be positive")
	}
	if !isFinite(c.MaxVerticalDisparityDeg) || c.MaxVerticalDisparityDeg <= 0 {
		return errors.New("vertical fusible disparity must be positive")
	}
	return nil
}

// EyeOrigin returns the world-space nodal point of an eye. The origin remains
// fixed for the entire render, so photometric cues cannot move scene geometry.
func (c Config) EyeOrigin(eye Eye) Vec3 {
	sign := -1.0
	if eye == Right {
		sign = 1.0
	}
	return Vec3{X: sign * c.IPD / 2}
}

func (c Config) principalPoint() Vec2 {
	return Vec2{X: float64(c.Width) / 2, Y: float64(c.Height) / 2}
}

// Project maps a world-space point to this eye's display pixels. It is the
// only path used by both scene geometry and the photometric cue anchor.
func (c Config) Project(eye Eye, p Vec3) (Vec2, error) {
	if !p.IsFinite() {
		return Vec2{}, errors.New("world point is not finite")
	}
	rel := p.Sub(c.EyeOrigin(eye))
	if rel.Z <= 1e-6 {
		return Vec2{}, fmt.Errorf("point is not in front of %s eye", eye)
	}
	return c.projectRelative(rel), nil
}

func (c Config) projectRelative(rel Vec3) Vec2 {
	center := c.principalPoint()
	return Vec2{
		X: center.X + c.FocalPx*rel.X/rel.Z,
		Y: center.Y - c.FocalPx*rel.Y/rel.Z,
	}
}

// RayDirection returns a normalized world-space ray through a display pixel.
func (c Config) RayDirection(eye Eye, px, py float64) Vec3 {
	center := c.principalPoint()
	return Vec3{
		X: (px - center.X) / c.FocalPx,
		Y: -(py - center.Y) / c.FocalPx,
		Z: 1,
	}.Normalize()
}

// HorizontalDisparityPx returns the signed screen-space separation of the same
// world point between the left and right displays.
func (c Config) HorizontalDisparityPx(p Vec3) (float64, error) {
	left, err := c.Project(Left, p)
	if err != nil {
		return 0, err
	}
	right, err := c.Project(Right, p)
	if err != nil {
		return 0, err
	}
	return right.X - left.X, nil
}

// MaxFusibleDisparityPx is the residual disparity allowed for a focus cue.
// Residual means "relative to the world-space focus anchor": the scene anchor
// itself is generated from one world point and may require normal vergence.
func (c Config) MaxFusibleDisparityPx() float64 {
	return c.FocalPx * math.Tan(c.MaxFusibleDisparityDeg*math.Pi/180)
}

func (c Config) MaxVerticalDisparityPx() float64 {
	return c.FocalPx * math.Tan(c.MaxVerticalDisparityDeg*math.Pi/180)
}

func PixelOffsetToDegrees(px, focalPx float64) float64 {
	return math.Atan2(px, focalPx) * 180 / math.Pi
}

// Calibration is an optical/display correction measured separately for each
// eye. It is applied to the cue field only, never to the stereo camera or scene.
type Calibration struct {
	Left  Vec2 `json:"left"`
	Right Vec2 `json:"right"`
}

// ResolvedCalibration records the correction that can safely be shown.
type ResolvedCalibration struct {
	AppliedLeft        Vec2    `json:"applied_left"`
	AppliedRight       Vec2    `json:"applied_right"`
	RawResidualPx      float64 `json:"raw_residual_px"`
	AppliedResidualPx  float64 `json:"applied_residual_px"`
	RawResidualDeg     float64 `json:"raw_residual_deg"`
	AppliedResidualDeg float64 `json:"applied_residual_deg"`
	RawVerticalPx      float64 `json:"raw_vertical_px"`
	AppliedVerticalPx  float64 `json:"applied_vertical_px"`
	FusionLimitPx      float64 `json:"fusion_limit_px"`
	VerticalLimitPx    float64 `json:"vertical_limit_px"`
	Clamped            bool    `json:"clamped"`
}

// ResolveCalibration preserves the common alignment offset but clamps the
// left/right differential. That differential is the only part of a calibration
// that creates a new binocular disparity for the cue.
func (c Config) ResolveCalibration(cal Calibration) (ResolvedCalibration, error) {
	if err := c.Validate(); err != nil {
		return ResolvedCalibration{}, err
	}
	if !isFinite(cal.Left.X) || !isFinite(cal.Left.Y) ||
		!isFinite(cal.Right.X) || !isFinite(cal.Right.Y) {
		return ResolvedCalibration{}, errors.New("calibration offset is not finite")
	}

	limit := c.MaxFusibleDisparityPx()
	verticalLimit := c.MaxVerticalDisparityPx()
	raw := cal.Right.X - cal.Left.X
	applied := clamp(raw, -limit, limit)
	delta := (raw - applied) / 2
	rawY := cal.Right.Y - cal.Left.Y
	appliedY := clamp(rawY, -verticalLimit, verticalLimit)
	deltaY := (rawY - appliedY) / 2

	resolved := ResolvedCalibration{
		AppliedLeft:        Vec2{X: cal.Left.X + delta, Y: cal.Left.Y + deltaY},
		AppliedRight:       Vec2{X: cal.Right.X - delta, Y: cal.Right.Y - deltaY},
		RawResidualPx:      raw,
		AppliedResidualPx:  applied,
		RawResidualDeg:     PixelOffsetToDegrees(raw, c.FocalPx),
		AppliedResidualDeg: PixelOffsetToDegrees(applied, c.FocalPx),
		RawVerticalPx:      rawY,
		AppliedVerticalPx:  appliedY,
		FusionLimitPx:      limit,
		VerticalLimitPx:    verticalLimit,
		Clamped:            raw != applied || rawY != appliedY,
	}
	return resolved, nil
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
