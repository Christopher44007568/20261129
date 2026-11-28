package main

import "math"

type CasterBatch struct {
	Name   string
	Anchor Vec3
	Tris   []Triangle
	LOD    int
}

func frameThresholds() LODThresholds {
	return LODThresholds{
		View:   [3]float64{24, 43, 67},
		Shadow: [3]float64{7, 13, 35},
	}
}

func planFrame(objects []*SceneObject, cam Camera, th LODThresholds, separateShadow bool) {
	for _, obj := range objects {
		dx := obj.Anchor.X - cam.Pos.X
		dy := obj.Anchor.Y - cam.Pos.Y
		dz := obj.Anchor.Z - cam.Pos.Z
		d2 := dx*dx + dy*dy + dz*dz
		dist := math.Sqrt(d2)
		obj.ViewLOD = selectLOD(dist, th.View)
		obj.ShadowLOD = obj.ViewLOD
		if separateShadow {
			obj.ShadowLOD = selectLOD(dist, th.Shadow)
		}
	}
}

func collectShadowCasters(objects []*SceneObject, separateShadow bool) []CasterBatch {
	batches := make([]CasterBatch, 0, len(objects))
	for _, obj := range objects {
		mesh := obj.ViewLODs[obj.ViewLOD]
		if separateShadow {
			mesh = obj.ShadowLODs[obj.ShadowLOD]
		}
		if mesh == nil || len(mesh.Tris) == 0 {
			continue
		}
		tris := pinCasterToGround(mesh.Tris, obj.Anchor)
		lod := obj.ViewLOD
		if separateShadow {
			lod = obj.ShadowLOD
		}
		batches = append(batches, CasterBatch{Name: obj.Name, Anchor: obj.Anchor, Tris: tris, LOD: lod})
	}
	return batches
}

func pinCasterToGround(src []Triangle, anchor Vec3) []Triangle {
	if len(src) == 0 {
		return nil
	}
	minY := src[0].V[0].Pos.Y
	for _, tri := range src {
		for _, v := range tri.V {
			if v.Pos.Y < minY {
				minY = v.Pos.Y
			}
		}
	}
	delta := anchor.Y - minY
	out := make([]Triangle, len(src), len(src))
	copy(out, src)
	if absFloat(delta) < 1e-9 {
		return out
	}
	for ti := range out {
		for vi := range out[ti].V {
			out[ti].V[vi].Pos.Y += delta
		}
	}
	return out
}

func casterRootGap(batch CasterBatch) float64 {
	minY := 1e30
	for _, tri := range batch.Tris {
		for _, v := range tri.V {
			if v.Pos.Y < minY {
				minY = v.Pos.Y
			}
		}
	}
	return minY - TerrainHeight(batch.Anchor.X, batch.Anchor.Z)
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
