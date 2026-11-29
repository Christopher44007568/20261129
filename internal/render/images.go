package render

import (
	"fmt"
	"sort"

	"cullingdemo/internal/cull"
)

// ClusterIDImage draws translucent cluster blocks, outlines, IDs and members.
func ClusterIDImage(width, height int, projector *Projector, instances []cull.Instance, clusters []*cull.Cluster) *Canvas {
	canvas := New(width, height)
	canvas.DrawGrid(projector)

	type projectedBox struct {
		cluster *cull.Cluster
		x, y    int
		w, h    int
		depth   float64
	}
	boxes := make([]projectedBox, 0, len(clusters))
	for _, cluster := range clusters {
		corners := cluster.Box.Corners()
		minX, minY, maxX, maxY := float64(width), float64(height), 0.0, 0.0
		depth := 0.0
		valid := 0
		for _, corner := range corners {
			x, y, z, ok := projector.Project(corner)
			if !ok {
				continue
			}
			valid++
			depth += z
			minX = minFloat(minX, x)
			maxX = maxFloat(maxX, x)
			minY = minFloat(minY, y)
			maxY = maxFloat(maxY, y)
		}
		if valid < 4 {
			continue
		}
		boxes = append(boxes, projectedBox{
			cluster: cluster,
			x:       int(minX) - 2,
			y:       int(minY) - 2,
			w:       int(maxX-minX) + 4,
			h:       int(maxY-minY) + 4,
			depth:   depth / float64(valid),
		})
	}
	sort.Slice(boxes, func(i, j int) bool { return boxes[i].depth > boxes[j].depth })

	for _, item := range boxes {
		fill := ClusterColor(item.cluster.ID)
		fill.A = 92
		canvas.FillRect(item.x, item.y, item.w, item.h, fill)
		canvas.DrawRect(item.x, item.y, item.w, item.h, ClusterColor(item.cluster.ID))
		label := fmt.Sprintf("%d", item.cluster.ID)
		canvas.DrawText(item.x+item.w/2-3*len(label), item.y+item.h/2-3, 1, label, unpack(TextWhite))
	}

	for _, cluster := range clusters {
		memberColor := ClusterColor(cluster.ID)
		for _, id := range cluster.Members {
			x, y, _, ok := projector.Project(instances[id].Pos)
			if ok {
				canvas.DrawDiamond(int(x), int(y), 2, memberColor)
			}
		}
	}
	canvas.DrawText(12, 10, 2, fmt.Sprintf("CLUSTER IDS - %d", len(clusters)), unpack(TextWhite))
	return canvas
}

// VisibleImage draws only instances that survive the two-level pipeline.
func VisibleImage(width, height int, projector *Projector, instances []cull.Instance, clusters []*cull.Cluster, owner []int, visible []bool) *Canvas {
	canvas := New(width, height)
	canvas.DrawGrid(projector)
	for _, cluster := range clusters {
		canvas.DrawBox(projector, cluster.Box, ClusterColor(cluster.ID))
	}

	type marker struct {
		x, y, depth float64
		fill        uint32
	}
	markers := make([]marker, 0, len(instances))
	count := 0
	for id, instance := range instances {
		if !visible[id] {
			continue
		}
		x, y, depth, ok := projector.Project(instance.Pos)
		if !ok {
			continue
		}
		count++
		clusterID := owner[id]
		fill := ClusterColor(clusterID)
		markers = append(markers, marker{x: x, y: y, depth: depth, fill: uint32(fill.R)<<24 | uint32(fill.G)<<16 | uint32(fill.B)<<8 | 255})
	}
	sort.Slice(markers, func(i, j int) bool { return markers[i].depth > markers[j].depth })
	for _, item := range markers {
		canvas.DrawCircle(int(item.x), int(item.y), markerRadius(item.depth), unpack(item.fill))
	}

	canvas.DrawFrustumOutline(projector)
	canvas.DrawText(12, 10, 2, fmt.Sprintf("VISIBLE %d   %d", count, len(instances)), unpack(TextWhite))
	return canvas
}

// FalseCullingImage compares pipeline decisions against independent results.
func FalseCullingImage(width, height int, projector *Projector, instances []cull.Instance, result *cull.Result) *Canvas {
	canvas := New(width, height)
	canvas.DrawGrid(projector)

	type marker struct {
		x, y, depth float64
		fill        uint32
		shape       int
	}
	markers := make([]marker, 0, len(instances))
	for id, instance := range instances {
		x, y, depth, ok := projector.Project(instance.Pos)
		if !ok {
			continue
		}
		fill := uint32(CulledDot)
		shape := 0
		if result.Visible[id] {
			fill = VisibleDot
			shape = 1
		}
		if result.Reference[id] && !result.Visible[id] {
			fill = FalseCull
			shape = 2
		}
		if !result.Reference[id] && result.Visible[id] {
			fill = FalseKeep
			shape = 2
		}
		markers = append(markers, marker{x: x, y: y, depth: depth, fill: fill, shape: shape})
	}
	sort.Slice(markers, func(i, j int) bool { return markers[i].depth > markers[j].depth })
	for _, item := range markers {
		if item.shape == 0 {
			canvas.DrawDiamond(int(item.x), int(item.y), 2, unpack(item.fill))
		} else {
			canvas.DrawCircle(int(item.x), int(item.y), markerRadius(item.depth), unpack(item.fill))
		}
	}

	canvas.DrawText(12, 10, 2, fmt.Sprintf("FALSE CULLS %d", result.Stats.FalseCulled), unpack(TextWhite))
	legend := []struct {
		text string
		fill uint32
	}{
		{"VISIBLE", VisibleDot},
		{"CULLED", CulledDot},
		{"FALSE CULL", FalseCull},
		{"FALSE KEEP", FalseKeep},
	}
	x := 14
	for _, entry := range legend {
		canvas.DrawCircle(x+4, height-18, 4, unpack(entry.fill))
		canvas.DrawText(x+14, height-22, 1, entry.text, unpack(TextWhite))
		x += 14 + 8*len(entry.text) + 28
	}
	return canvas
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
