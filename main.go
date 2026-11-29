package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
)

const outDir = "artifacts"

var sourceCameras = []float64{-1, -0.58, 0.58, 1}

const targetCamera = 0.0

// heatRamp maps 0..1 to an inferno-like heat color.
func heatRamp(v float64) (float64, float64, float64) {
	v = clamp01(v)
	stops := [][3]float64{
		{0.05, 0.03, 0.10},
		{0.35, 0.09, 0.35},
		{0.75, 0.20, 0.45},
		{0.95, 0.45, 0.25},
		{1.00, 0.85, 0.30},
	}
	f := v * float64(len(stops)-1)
	i := int(f)
	if i >= len(stops)-1 {
		i = len(stops) - 2
	}
	t := f - float64(i)
	a, b := stops[i], stops[i+1]
	return a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t
}

// confRamp maps confidence 0..1 to red -> yellow -> teal.
func confRamp(v float64) (float64, float64, float64) {
	v = clamp01(v)
	if v < 0.5 {
		t := v / 0.5
		return 0.85 - 0.45*t, 0.25 + 0.45*t, 0.20 + 0.25*t
	}
	t := (v - 0.5) / 0.5
	return 0.40 - 0.28*t, 0.70 + 0.15*t, 0.45 + 0.35*t
}

type layerMetric struct {
	Name              string  `json:"name"`
	Parallax          float64 `json:"parallax"`
	DepthMin          float64 `json:"depth_min"`
	DepthMax          float64 `json:"depth_max"`
	DepthTilt         float64 `json:"depth_tilt"`
	EndpointDisparity float64 `json:"endpoint_disparity_pixels"`
}

type metrics struct {
	TargetCamera    float64       `json:"target_camera"`
	SourceCameras   []float64     `json:"source_cameras"`
	ImageWidth      int           `json:"image_width"`
	ImageHeight     int           `json:"image_height"`
	Layers          []layerMetric `json:"layers"`
	PSNR            float64       `json:"psnr_db"`
	MSE             float64       `json:"mse"`
	MAE             float64       `json:"mae"`
	MaxError        float64       `json:"max_error"`
	P95Error        float64       `json:"p95_error"`
	HeatmapPeak     float64       `json:"error_heatmap_peak"`
	MeanConfidence  float64       `json:"mean_confidence"`
	LowConfFraction float64       `json:"low_confidence_fraction"`
	SpecChromaDrift float64       `json:"specular_chroma_drift"`
}

func rgbAt(im *FImage, x, y int) (float64, float64, float64) {
	i := (y*im.W + x) * 4
	a := im.P[i+3]
	if a < 1e-9 {
		return 0, 0, 0
	}
	return clamp01(im.P[i] / a), clamp01(im.P[i+1] / a), clamp01(im.P[i+2] / a)
}

func main() {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}

	// 1. Render endpoint views and the ground-truth center view.
	left := NewView(-1).Composite()
	right := NewView(1).Composite()
	gt := NewView(targetCamera).Composite()
	must(left.SavePNG(outDir + "/left.png"))
	must(right.SavePNG(outDir + "/right.png"))
	must(gt.SavePNG(outDir + "/groundtruth_center.png"))
	fmt.Println("rendered endpoint + ground-truth views")

	// 2. Multi-view interpolation at the target camera.
	ip := NewInterpolator(targetCamera, sourceCameras)
	interp := ip.Render()
	must(interp.SavePNG(outDir + "/interpolated.png"))
	fmt.Println("interpolated target view from", len(sourceCameras), "sources")

	// 3. Error metrics + heatmap.
	m := computeMetrics(interp, gt, ip.Conf)
	errImg := renderErrorMap(interp, gt, m.HeatmapPeak)
	must(errImg.SavePNG(outDir + "/error.png"))

	// 4. Confidence map with low-confidence hatching.
	confImg := renderConfidenceMap(ip.Conf, gt)
	must(confImg.SavePNG(outDir + "/confidence.png"))

	// 5. Summary sheet.
	sheet := RenderSheet(left, interp, right, errImg, confImg, m)
	must(sheet.SavePNG(outDir + "/lightfield_sheet.png"))

	// 6. metrics.json
	buf, _ := json.MarshalIndent(m, "", "  ")
	must(os.WriteFile(outDir+"/metrics.json", append(buf, '\n'), 0o644))
	fmt.Printf("PSNR %.2f dB | mean conf %.3f | low conf %.2f%% | spec drift %.4f\n",
		m.PSNR, m.MeanConfidence, m.LowConfFraction*100, m.SpecChromaDrift)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func computeMetrics(interp, gt, conf *FImage) metrics {
	n := ImgW * ImgH
	var se, ae, maxErr float64
	errs := make([]float64, 0, n)
	var confSum float64
	lowConf := 0
	var driftSum float64
	driftN := 0
	for y := 0; y < ImgH; y++ {
		for x := 0; x < ImgW; x++ {
			ir, ig, ib := rgbAt(interp, x, y)
			gr, gg, gb := rgbAt(gt, x, y)
			dr, dg, db := ir-gr, ig-gg, ib-gb
			se += dr*dr + dg*dg + db*db
			px := math.Max(math.Abs(dr), math.Max(math.Abs(dg), math.Abs(db)))
			ae += px
			if px > maxErr {
				maxErr = px
			}
			errs = append(errs, px)

			c := conf.P[(y*ImgW+x)*4]
			confSum += c
			if c < 0.72 {
				lowConf++
			}
			// specular chroma drift over highlight pixels
			if specMask != nil && specMask[y*ImgW+x] > 0.12 {
				iy := 0.299*ir + 0.587*ig + 0.114*ib
				gy := 0.299*gr + 0.587*gg + 0.114*gb
				dcb := (ib - iy) - (gb - gy)
				dcr := (ir - iy) - (gr - gy)
				driftSum += math.Sqrt(dcb*dcb + dcr*dcr)
				driftN++
			}
		}
	}
	sort.Float64s(errs)
	mse := se / float64(n*3)
	m := metrics{
		TargetCamera:    targetCamera,
		SourceCameras:   sourceCameras,
		ImageWidth:      ImgW,
		ImageHeight:     ImgH,
		MSE:             mse,
		PSNR:            10 * math.Log10(1/mse),
		MAE:             ae / float64(n),
		MaxError:        maxErr,
		P95Error:        errs[int(0.95*float64(len(errs)))],
		HeatmapPeak:     maxErr,
		MeanConfidence:  confSum / float64(n),
		LowConfFraction: float64(lowConf) / float64(n),
	}
	if driftN > 0 {
		m.SpecChromaDrift = driftSum / float64(driftN)
	}
	for _, l := range layers {
		dmin, dmax := l.DepthMinMax()
		m.Layers = append(m.Layers, layerMetric{
			Name:              l.Name,
			Parallax:          l.Parallax,
			DepthMin:          dmin,
			DepthMax:          dmax,
			DepthTilt:         l.DepthTilt,
			EndpointDisparity: 2 * l.Parallax * ImgW,
		})
	}
	return m
}

func renderErrorMap(interp, gt *FImage, peak float64) *FImage {
	out := NewFImage(ImgW, ImgH)
	scale := 1.0
	if peak > 1e-9 {
		scale = 1 / peak
	}
	for y := 0; y < ImgH; y++ {
		for x := 0; x < ImgW; x++ {
			ir, ig, ib := rgbAt(interp, x, y)
			gr, gg, gb := rgbAt(gt, x, y)
			e := math.Max(math.Abs(ir-gr), math.Max(math.Abs(ig-gg), math.Abs(ib-gb)))
			r, g, b := heatRamp(e * scale)
			i := (y*ImgW + x) * 4
			out.P[i], out.P[i+1], out.P[i+2], out.P[i+3] = r, g, b, 1
		}
	}
	return out
}

func renderConfidenceMap(conf, gt *FImage) *FImage {
	out := NewFImage(ImgW, ImgH)
	for y := 0; y < ImgH; y++ {
		for x := 0; x < ImgW; x++ {
			c := conf.P[(y*ImgW+x)*4]
			r, g, b := confRamp(c)
			// faint scene luminance underneath for orientation
			gr, gg, gb := rgbAt(gt, x, y)
			lum := 0.299*gr + 0.587*gg + 0.114*gb
			mix := 0.25
			r = r*(1-mix) + lum*mix
			g = g*(1-mix) + lum*mix
			b = b*(1-mix) + lum*mix
			// diagonal hatch where confidence is low
			if c < 0.72 && (x+y)%8 < 2 {
				r, g, b = 0.95, 0.35, 0.30
			}
			i := (y*ImgW + x) * 4
			out.P[i], out.P[i+1], out.P[i+2], out.P[i+3] = r, g, b, 1
		}
	}
	return out
}
