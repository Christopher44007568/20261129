package main

import "math"

type ParallaxMetric struct {
	Layer            string  `json:"layer"`
	LongitudeDegrees float64 `json:"longitude_degrees"`
	DepthMeters      float64 `json:"depth_meters"`
	ShiftPixels      float64 `json:"shift_pixels"`
	RelativeToFarPx  float64 `json:"relative_to_far_pixels"`
}

type ScenarioReport struct {
	Width        int              `json:"width"`
	Height       int              `json:"height"`
	HFOVDegrees  float64          `json:"hfov_degrees"`
	CameraYawDeg float64          `json:"camera_yaw_degrees"`
	TranslationM [3]float64       `json:"translation_metres"`
	Coverage     HoleStats        `json:"raw_coverage"`
	Fill         FillStats        `json:"fill"`
	Horizon      HorizonMetric    `json:"horizon"`
	Parallax     []ParallaxMetric `json:"parallax_samples"`
}

type HorizonMetric struct {
	SourceRow       float64 `json:"source_row"`
	MaxDeviationPx  float64 `json:"max_abs_deviation_pixels"`
	MeanDeviationPx float64 `json:"mean_abs_deviation_pixels"`
}

func buildReport(src *RGBD, cam Camera, holes HoleStats, fill FillStats) ScenarioReport {
	report := ScenarioReport{
		Width:        src.W,
		Height:       src.H,
		HFOVDegrees:  src.HFOV * 180 / math.Pi,
		CameraYawDeg: cam.Yaw * 180 / math.Pi,
		TranslationM: [3]float64{cam.Position.X, cam.Position.Y, cam.Position.Z},
		Coverage:     holes,
		Fill:         fill,
		Horizon:      measureHorizon(src, cam),
	}
	layers := []struct {
		name  string
		lon   float64
		depth float64
	}{
		{"cabin", -21.0, 42},
		{"pine_mid", 26.0, 18},
		{"pine_near", 41.0, 12.5},
		{"pine_foreground", -55.0, 8.8},
		{"boulder", -4.0, 6.8},
	}
	farShift := imageShiftPixels(src, cam, layers[0].lon, 0, skyDepth)
	for _, layer := range layers {
		shift := imageShiftPixels(src, cam, layer.lon, 0, layer.depth)
		report.Parallax = append(report.Parallax, ParallaxMetric{
			Layer:            layer.name,
			LongitudeDegrees: layer.lon,
			DepthMeters:      layer.depth,
			ShiftPixels:      round3(shift),
			RelativeToFarPx:  round3(shift - farShift),
		})
	}
	return report
}

func imageShiftPixels(src *RGBD, cam Camera, lonDeg, latDeg, depth float64) float64 {
	lon := lonDeg * math.Pi / 180
	lat := latDeg * math.Pi / 180
	point := direction(lon, lat)
	point = Vec3{X: point.X * depth, Y: point.Y * depth, Z: point.Z * depth}
	u, _, _, ok := projectPoint(point, cam, src.W, src.HFOV, src.HorizonY)
	if !ok {
		return 0
	}
	sourceX, _ := src.PixelAtLonLat(lon, lat)
	return sourceX - u
}

func measureHorizon(src *RGBD, cam Camera) HorizonMetric {
	sourceRow := src.HorizonY - 0.5
	maxDev, sum := 0.0, 0.0
	count := 0
	for lonDeg := -70.0; lonDeg <= 70.0; lonDeg += 1 {
		lon := lonDeg * math.Pi / 180
		point := direction(lon, 0)
		point = Vec3{X: point.X * farDepth, Y: 0, Z: point.Z * farDepth}
		_, v, _, ok := projectPoint(point, cam, src.W, src.HFOV, src.HorizonY)
		if !ok {
			continue
		}
		dev := math.Abs(v - sourceRow)
		maxDev = mathMax(maxDev, dev)
		sum += dev
		count++
	}
	if count == 0 {
		return HorizonMetric{SourceRow: sourceRow}
	}
	return HorizonMetric{
		SourceRow:       sourceRow,
		MaxDeviationPx:  round3(maxDev),
		MeanDeviationPx: round3(sum / float64(count)),
	}
}

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}
