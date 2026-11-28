package main

import (
	"image"
	"math"
)

type ViewResult struct {
	Image *image.RGBA
	Stats PassStats
}

func renderMainView(objects []*SceneObject, ground []Triangle, rig *ShadowRig, width, height, ss int) ViewResult {
	w, h := width*ss, height*ss
	cam := newCamera(w, h)
	cf := cam.frame()
	colorBuf := make([]RGB, w*h)
	depthBuf := make([]float64, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ray := cam.rayForSample(x, y, w, h)
			colorBuf[y*w+x] = skyColor(ray)
			depthBuf[y*w+x] = math.Inf(1)
		}
	}
	stats := PassStats{DrawCalls: 1}
	for _, tri := range ground {
		rasterizeViewTriangle(&cf, tri, cam.Pos, rig, colorBuf, depthBuf, w, h, &stats)
	}
	for _, obj := range objects {
		mesh := obj.ViewLODs[obj.ViewLOD]
		if mesh == nil {
			continue
		}
		stats.DrawCalls++
		for _, tri := range mesh.Tris {
			rasterizeViewTriangle(&cf, tri, cam.Pos, rig, colorBuf, depthBuf, w, h, &stats)
		}
	}
	stats.Finish()
	return ViewResult{Image: downsampleImage(colorBuf, w, h, width, height, ss), Stats: stats}
}

func rasterizeViewTriangle(cf *cameraFrame, tri Triangle, eye Vec3, rig *ShadowRig, colorBuf []RGB, depthBuf []float64, w, h int, stats *PassStats) {
	stats.TrianglesIn++
	stats.VertexTransforms += 3
	p0, z0, ok0 := cf.project(tri.V[0].Pos)
	p1, z1, ok1 := cf.project(tri.V[1].Pos)
	p2, z2, ok2 := cf.project(tri.V[2].Pos)
	if !ok0 || !ok1 || !ok2 {
		stats.TrianglesCull++
		return
	}
	minX := int(math.Floor(math.Min(p0.X, math.Min(p1.X, p2.X))))
	maxX := int(math.Ceil(math.Max(p0.X, math.Max(p1.X, p2.X))))
	minY := int(math.Floor(math.Min(p0.Y, math.Min(p1.Y, p2.Y))))
	maxY := int(math.Ceil(math.Max(p0.Y, math.Max(p1.Y, p2.Y))))
	if maxX < 0 || minX >= w || maxY < 0 || minY >= h {
		stats.TrianglesCull++
		return
	}
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= w {
		maxX = w - 1
	}
	if maxY >= h {
		maxY = h - 1
	}
	area := edge2(p0.X, p0.Y, p1.X, p1.Y, p2.X, p2.Y)
	if math.Abs(area) < 1e-9 {
		stats.TrianglesCull++
		return
	}
	for py := minY; py <= maxY; py++ {
		for px := minX; px <= maxX; px++ {
			sx := float64(px) + 0.5
			sy := float64(py) + 0.5
			w0 := edge2(p1.X, p1.Y, p2.X, p2.Y, sx, sy) / area
			w1 := edge2(p2.X, p2.Y, p0.X, p0.Y, sx, sy) / area
			w2 := edge2(p0.X, p0.Y, p1.X, p1.Y, sx, sy) / area
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}
			stats.FragmentsIn++
			invZ := w0/z0 + w1/z1 + w2/z2
			if invZ <= 1e-12 {
				continue
			}
			z := 1 / invZ
			idx := py*w + px
			if z >= depthBuf[idx] {
				stats.DepthFail++
				continue
			}
			b0, b1, b2 := (w0/z0)/invZ, (w1/z1)/invZ, (w2/z2)/invZ
			u := b0*tri.V[0].UV.X + b1*tri.V[1].UV.X + b2*tri.V[2].UV.X
			v := b0*tri.V[0].UV.Y + b1*tri.V[1].UV.Y + b2*tri.V[2].UV.Y
			if tri.Mat == MatFoliage && !DappleMask(tri.Seed, u, v) {
				stats.AlphaDiscard++
				continue
			}
			pos := tri.V[0].Pos.Mul(b0).Add(tri.V[1].Pos.Mul(b1)).Add(tri.V[2].Pos.Mul(b2))
			normal := tri.V[0].Normal.Mul(b0).Add(tri.V[1].Normal.Mul(b1)).Add(tri.V[2].Normal.Mul(b2)).Norm()
			tint := mixColor(tri.V[0].Tint, tri.V[1].Tint, b1)
			tint = mixColor(tint, tri.V[2].Tint, b2)
			uv := Vec2{u, v}
			col := shadeSurface(tri.Mat, pos, normal, uv, tint, eye, rig)
			fog := 1 - math.Exp(-math.Max(0, z-28)/42)
			col = mixColor(col, fogColor, fog*0.78)
			colorBuf[idx] = col
			depthBuf[idx] = z
			stats.FragmentsDraw++
		}
	}
}
