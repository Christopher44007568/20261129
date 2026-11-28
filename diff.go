package impostor

import (
	"image"
	"math"
)

type DiffStats struct {
	PSNR             float64 `json:"psnr"`
	MeanColorError   float64 `json:"meanColorError"`
	CoverageMismatch float64 `json:"coverageMismatch"`
	NearEdgePixels   int     `json:"nearEdgePixels"`
	FarEdgePixels    int     `json:"farEdgePixels"`
}

func DiffImages(near, far *ShadedImage) (*image.NRGBA, DiffStats) {
	if near.Width != far.Width || near.Height != far.Height {
		panic("diff images must have equal dimensions")
	}
	w, h := near.Width, near.Height
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	var mse, colorErr, mismatch, coverageTotal float64
	var nearEdges, farEdges int
	for i := 0; i < w*h; i++ {
		an := float64(near.Pix[i*4+3]) / 255
		af := float64(far.Pix[i*4+3]) / 255
		if an > 0 && an < 1 {
			nearEdges++
		}
		if af > 0 && af < 1 {
			farEdges++
		}
		dr := (float64(near.Pix[i*4+0])*an - float64(far.Pix[i*4+0])*af) / 255
		dg := (float64(near.Pix[i*4+1])*an - float64(far.Pix[i*4+1])*af) / 255
		db := (float64(near.Pix[i*4+2])*an - float64(far.Pix[i*4+2])*af) / 255
		mse += (dr*dr + dg*dg + db*db) / 3
		d := (math.Abs(dr) + math.Abs(dg) + math.Abs(db)) / 3
		colorErr += d
		mismatch += math.Abs(an - af)
		coverageTotal += math.Max(an, af)
		score := clamp(d*3.2+math.Abs(an-af)*1.35, 0, 1)
		c := diffHeat(score)
		dst.Pix[i*4+0] = c.R
		dst.Pix[i*4+1] = c.G
		dst.Pix[i*4+2] = c.B
		dst.Pix[i*4+3] = 255
	}
	stats := DiffStats{
		PSNR:           99,
		MeanColorError: colorErr / float64(w*h),
		NearEdgePixels: nearEdges,
		FarEdgePixels:  farEdges,
	}
	if mse > 1e-12 {
		stats.PSNR = 10 * math.Log10(1/mse*float64(w*h))
	}
	if coverageTotal > 0 {
		stats.CoverageMismatch = mismatch / coverageTotal
	}
	return dst, stats
}
