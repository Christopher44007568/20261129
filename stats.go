package main

// statsOut mirrors artifacts/preview/render_stats.json.
type statsOut struct {
	Scene       string    `json:"scene"`
	ProbeA      probeInfo `json:"probe_a"`
	ProbeB      probeInfo `json:"probe_b"`
	LeftEye     eyeStats  `json:"left_eye"`
	RightEye    eyeStats  `json:"right_eye"`
	PathStops   int       `json:"path_stops"`
	OutputFiles []string  `json:"output_files"`
}

type probeInfo struct {
	Name           string     `json:"name"`
	Position       [3]float64 `json:"position"`
	Radius         float64    `json:"radius"`
	Valid          bool       `json:"valid"`
	CubeResolution int        `json:"cube_resolution"`
}

type eyeStats struct {
	Pixels             int     `json:"pixels"`
	EnvSamples         int     `json:"env_samples"`
	RejectProbeA       int     `json:"reject_probe_a"`
	RejectProbeB       int     `json:"reject_probe_b"`
	MeanEnvWeight      float64 `json:"mean_env_weight"`
	MeanBoundaryWeight float64 `json:"mean_boundary_weight"`
	MeanCorrection     float64 `json:"mean_correction"`
}

func probeStat(p *Probe) probeInfo {
	return probeInfo{
		Name:           p.Name,
		Position:       [3]float64{p.Pos.X, p.Pos.Y, p.Pos.Z},
		Radius:         p.Radius,
		Valid:          true,
		CubeResolution: p.Res,
	}
}

// eyeStatsFrom aggregates per-pixel features of one eye.
func eyeStatsFrom(feats []Feat) eyeStats {
	st := eyeStats{Pixels: len(feats)}
	var refl int
	for _, f := range feats {
		if f.RejectA {
			st.RejectProbeA++
		}
		if f.RejectB {
			st.RejectProbeB++
		}
		if !f.Reflective {
			continue
		}
		refl++
		if f.WEnv > 0.5 {
			st.EnvSamples++
		}
		st.MeanEnvWeight += f.WEnv
		st.MeanBoundaryWeight += f.Boundary
		st.MeanCorrection += f.Correction
	}
	if refl > 0 {
		st.MeanEnvWeight /= float64(refl)
		st.MeanBoundaryWeight /= float64(refl)
		st.MeanCorrection /= float64(refl)
	}
	return st
}
