package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
)

type LevelRecord struct {
	Level      int     `json:"level"`
	Width      int     `json:"width"`
	Height     int     `json:"height"`
	Roughness  float64 `json:"roughness"`
	Alpha      float64 `json:"alpha"`
	AverageLum float64 `json:"average_luminance"`
	PeakLum    float64 `json:"peak_luminance"`
	PeakToMean float64 `json:"peak_to_mean"`
	EnergyErr  float64 `json:"energy_error"`
	EnergyGain float64 `json:"energy_normalization_gain"`
}

type NaiveRecord struct {
	Level         int     `json:"level"`
	Roughness     float64 `json:"roughness"`
	RelativeL2    float64 `json:"relative_l2"`
	EnergyErr     float64 `json:"energy_error"`
	PeakRetention float64 `json:"peak_retention"`
}

type ReferenceRecord struct {
	Level             int     `json:"level"`
	Width             int     `json:"width"`
	Height            int     `json:"height"`
	Roughness         float64 `json:"roughness"`
	Alpha             float64 `json:"alpha"`
	ProductionMethod  string  `json:"production_method"`
	ReferenceMethod   string  `json:"reference_method"`
	RelativeL2        float64 `json:"relative_l2"`
	MeanRelativeError float64 `json:"mean_relative_error"`
	MaxRelativeError  float64 `json:"max_relative_error"`
	P99RelativeError  float64 `json:"p99_relative_error"`
	ProductionMean    float64 `json:"production_average_luminance"`
	ReferenceMean     float64 `json:"reference_average_luminance"`
}

type Validation struct {
	Width                  int             `json:"width"`
	Height                 int             `json:"height"`
	MipCount               int             `json:"mip_count"`
	Samples                int             `json:"samples"`
	RoughnessMapping       string          `json:"roughness_mapping"`
	EnergyMethod           string          `json:"energy_method"`
	SourceAverageRGB       []float64       `json:"source_average_rgb"`
	SourceAverageLuminance float64         `json:"source_average_luminance"`
	MaxMipAverageError     float64         `json:"max_mip_average_error"`
	LowRoughnessPeakToMean float64         `json:"low_roughness_peak_to_mean"`
	MaxMipPeakToMean       float64         `json:"max_mip_peak_to_mean"`
	Levels                 []LevelRecord   `json:"levels"`
	NaiveComparisons       []NaiveRecord   `json:"naive_comparisons"`
	ReferenceError         ReferenceRecord `json:"reference_error"`
}

type FilterErrorData struct {
	Level            int
	Width            int
	Height           int
	Roughness        float64
	Alpha            float64
	ProductionMethod string
	ReferenceMethod  string
	Production       *EnvImage
	Reference        *EnvImage
	Rel              []float64
	RelativeL2       float64
	MeanRelative     float64
	MaxRelative      float64
	P99Relative      float64
	DisplayScale     float64
}

func compareLuminance(a, b *EnvImage) (relL2, energyErr, peakRetention float64) {
	var num, den float64
	for i := range a.Px {
		la := luminance(a.Px[i])
		lb := luminance(b.Px[i])
		d := la - lb
		num += d * d
		den += lb * lb
	}
	if den > 0 {
		relL2 = math.Sqrt(num / den)
	}
	am := a.MeanLuminance()
	bm := b.MeanLuminance()
	if bm > 0 {
		energyErr = math.Abs(am-bm) / bm
	}
	if bp := b.PeakLuminance(); bp > 0 {
		peakRetention = a.PeakLuminance() / bp
	}
	return
}

func computeQuadratureError(src *EnvImage, prod *EnvImage, level int, rough, alpha float64) *FilterErrorData {
	ref := prefilterQuadrature(src, prod.W, prod.H, alpha)
	energyNormalize(ref, src.MeanRGB())
	refMean := ref.MeanLuminance()
	ambient := 0.08*refMean + 1e-6
	rel := make([]float64, prod.W*prod.H)
	var sumRel, maxRel float64
	var num, den float64
	for i := range rel {
		lp := luminance(prod.Px[i])
		lr := luminance(ref.Px[i])
		e := math.Abs(lp-lr) / (lr + ambient)
		rel[i] = e
		sumRel += e
		maxRel = maxf(maxRel, e)
		d := lp - lr
		num += d * d
		den += lr * lr
	}
	sorted := append([]float64(nil), rel...)
	sort.Float64s(sorted)
	p99 := sorted[int(0.99*float64(len(sorted)-1))]
	scale := maxf(0.01, p99*1.08)
	return &FilterErrorData{
		Level:            level,
		Width:            prod.W,
		Height:           prod.H,
		Roughness:        rough,
		Alpha:            alpha,
		ProductionMethod: "2x source resolution quadrature",
		ReferenceMethod:  "full source resolution quadrature",
		Production:       prod,
		Reference:        ref,
		Rel:              rel,
		RelativeL2:       math.Sqrt(num / den),
		MeanRelative:     sumRel / float64(len(rel)),
		MaxRelative:      maxRel,
		P99Relative:      p99,
		DisplayScale:     scale,
	}
}

func buildValidation(chain *MipChain, errData *FilterErrorData) *Validation {
	v := &Validation{
		Width:                  chain.Source.W,
		Height:                 chain.Source.H,
		MipCount:               len(chain.Levels),
		Samples:                512,
		RoughnessMapping:       "r(l)=l/(mips-1), alpha=r^2",
		EnergyMethod:           "solid-angle weighted average normalization per mip",
		SourceAverageRGB:       []float64{chain.SourceMe.X, chain.SourceMe.Y, chain.SourceMe.Z},
		SourceAverageLuminance: chain.SourceLm,
	}
	for _, m := range chain.Levels {
		rec := LevelRecord{
			Level:      m.Level,
			Width:      m.W,
			Height:     m.H,
			Roughness:  m.Roughness,
			Alpha:      m.Alpha,
			AverageLum: m.MeanLum,
			PeakLum:    m.PeakLum,
			PeakToMean: m.PeakLum / m.MeanLum,
			EnergyErr:  m.EnergyErr,
			EnergyGain: m.EnergyGain,
		}
		v.Levels = append(v.Levels, rec)
		v.MaxMipAverageError = maxf(v.MaxMipAverageError, m.EnergyErr)
	}
	v.LowRoughnessPeakToMean = chain.Levels[1].PeakLum / chain.Levels[1].MeanLum
	v.MaxMipPeakToMean = chain.Levels[len(chain.Levels)-1].PeakLum / chain.Levels[len(chain.Levels)-1].MeanLum

	naive := chain.Source
	for level := 1; level < len(chain.Levels); level++ {
		naive = boxDownsample(naive)
		if level != 1 && level != 3 && level != 6 && level != 9 {
			continue
		}
		m := chain.Levels[level]
		rel, energy, retention := compareLuminance(naive, m.Image)
		v.NaiveComparisons = append(v.NaiveComparisons, NaiveRecord{
			Level:         level,
			Roughness:     m.Roughness,
			RelativeL2:    rel,
			EnergyErr:     energy,
			PeakRetention: retention,
		})
	}
	if errData != nil {
		v.ReferenceError = ReferenceRecord{
			Level:             errData.Level,
			Width:             errData.Width,
			Height:            errData.Height,
			Roughness:         errData.Roughness,
			Alpha:             errData.Alpha,
			ProductionMethod:  errData.ProductionMethod,
			ReferenceMethod:   errData.ReferenceMethod,
			RelativeL2:        errData.RelativeL2,
			MeanRelativeError: errData.MeanRelative,
			MaxRelativeError:  errData.MaxRelative,
			P99RelativeError:  errData.P99Relative,
			ProductionMean:    errData.Production.MeanLuminance(),
			ReferenceMean:     errData.Reference.MeanLuminance(),
		}
	}
	return v
}

func writeValidationJSON(path string, v *Validation) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func writeValidationText(path string, v *Validation) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	fmt.Fprintln(f, "Environment prefilter validation")
	fmt.Fprintf(f, "source %dx%d, %d mips, %d GGX normal samples\n", v.Width, v.Height, v.MipCount, v.Samples)
	fmt.Fprintf(f, "%s; %s\n\n", v.RoughnessMapping, v.EnergyMethod)
	fmt.Fprintf(f, "max mip average error: %.8f%%\n", 100*v.MaxMipAverageError)
	fmt.Fprintf(f, "source average luminance: %.6f\n", v.SourceAverageLuminance)
	fmt.Fprintf(f, "level-1 peak / mean: %.3f\n\n", v.LowRoughnessPeakToMean)
	fmt.Fprintln(f, "level  size     rough  avg_lum   peak/mean  energy_err")
	for _, m := range v.Levels {
		fmt.Fprintf(f, "%-6d %-8s %-6.2f %-9.6f %-10.3f %.8f%%\n",
			m.Level, fmt.Sprintf("%dx%d", m.Width, m.Height), m.Roughness,
			m.AverageLum, m.PeakToMean, 100*m.EnergyErr)
	}
	fmt.Fprintln(f, "\nnaive solid-angle box blur vs GGX prefilter")
	fmt.Fprintln(f, "level  rough  rel_L2   energy_err  naive_peak_retention")
	for _, c := range v.NaiveComparisons {
		fmt.Fprintf(f, "%-6d %-6.2f %-8.4f %-11.6f %.3f\n",
			c.Level, c.Roughness, c.RelativeL2, 100*c.EnergyErr, c.PeakRetention)
	}
	r := v.ReferenceError
	fmt.Fprintf(f, "\ndeterministic quadrature reference at level %d, roughness %.3f (%dx%d)\n", r.Level, r.Roughness, r.Width, r.Height)
	fmt.Fprintf(f, "production / reference: %s / %s\n", r.ProductionMethod, r.ReferenceMethod)
	fmt.Fprintf(f, "relative L2: %.6f\n", r.RelativeL2)
	fmt.Fprintf(f, "mean / p99 / max relative error: %.6f / %.6f / %.6f\n",
		r.MeanRelativeError, r.P99RelativeError, r.MaxRelativeError)
	fmt.Fprintf(f, "production / reference average luminance: %.6f / %.6f\n",
		r.ProductionMean, r.ReferenceMean)
	return nil
}
