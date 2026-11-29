package cull

import (
	"math"
	"math/rand"
	"sort"
)

// Instance is a small oriented patch represented by a center, a bounding
// sphere radius and an outward normal.
type Instance struct {
	ID     int
	Pos    Vec3
	Normal Vec3
	Radius float64
}

// SceneConfig fixes the deterministic benchmark used by the demo and tests.
type SceneConfig struct {
	Count          int
	TargetClusters int
	Seed           int64
	Extent         float64
	InstanceRadius float64
	PatchHalfAngle float64
}

func DefaultSceneConfig() SceneConfig {
	return SceneConfig{
		Count:          4096,
		TargetClusters: 128,
		Seed:           20261129,
		Extent:         180,
		InstanceRadius: 2.2,
		PatchHalfAngle: 0.35,
	}
}

// GenerateScene places jittered patches on a ground plane and derives smooth
// coherent normals so cluster normal cones remain tight.
func GenerateScene(config SceneConfig) []Instance {
	rng := rand.New(rand.NewSource(config.Seed))
	instances := make([]Instance, config.Count)
	half := config.Extent / 2
	for i := range instances {
		x := rng.Float64()*config.Extent - half
		z := rng.Float64()*config.Extent - half
		y := 4 + rng.Float64()*0.9
		pos := Vec3{X: x, Y: y, Z: z}
		instances[i] = Instance{
			ID:     i,
			Pos:    pos,
			Normal: fieldNormal(pos, rng),
			Radius: config.InstanceRadius,
		}
	}
	return instances
}

// fieldNormal is a mostly horizontal, smoothly varying normal field with a
// small upward component. Coherent nearby normals make cone culling useful.
func fieldNormal(pos Vec3, rng *rand.Rand) Vec3 {
	azimuth := 0.9*math.Sin(pos.X*0.03) +
		0.8*math.Cos(pos.Z*0.027) +
		2.1*math.Sin((pos.X-pos.Z)*0.019)
	azimuth += (rng.Float64() - 0.5) * 0.07
	elevation := 0.05 + (rng.Float64()-0.5)*0.05
	cosElevation := math.Cos(elevation)
	return Vec3{
		X: math.Cos(azimuth) * cosElevation,
		Y: math.Sin(elevation),
		Z: math.Sin(azimuth) * cosElevation,
	}.Normalized()
}

// Cluster stores its members, world-space AABB, bounding sphere and cone.
type Cluster struct {
	ID       int
	Members  []int
	Box      BBox
	Center   Vec3
	Radius   float64
	Cone     NormalCone
	Class    FrustumClass
	Edge     bool
	Skipped  bool
	Reason   string
	ConeCull bool
}

// BuildClusters recursively splits instances along the widest AABB axis. The
// recursion stops when every cluster has exactly Count/TargetClusters members.
func BuildClusters(instances []Instance, targetClusters int) []*Cluster {
	ids := make([]int, len(instances))
	for i := range ids {
		ids[i] = i
	}
	groups := splitBalanced(ids, instances, targetClusters)
	clusters := make([]*Cluster, len(groups))
	for id, members := range groups {
		clusters[id] = buildCluster(id, members, instances)
	}
	return clusters
}

func splitBalanced(ids []int, instances []Instance, leaves int) [][]int {
	if leaves == 1 || len(ids) <= 1 {
		return [][]int{append([]int(nil), ids...)}
	}
	leftLeaves := leaves / 2
	rightLeaves := leaves - leftLeaves
	box := boundsOf(ids, instances)
	extents := box.Extents()
	axis := 0
	if extents.Y >= extents.X && extents.Y >= extents.Z {
		axis = 1
	} else if extents.Z >= extents.X && extents.Z >= extents.Y {
		axis = 2
	}
	sort.Slice(ids, func(i, j int) bool {
		return coordinate(instances[ids[i]].Pos, axis) < coordinate(instances[ids[j]].Pos, axis)
	})
	split := len(ids) * leftLeaves / leaves
	return append(
		splitBalanced(ids[:split], instances, leftLeaves),
		splitBalanced(ids[split:], instances, rightLeaves)...,
	)
}

func buildCluster(id int, members []int, instances []Instance) *Cluster {
	box := boundsOf(members, instances)
	normals := make([]Vec3, len(members))
	for i, instanceID := range members {
		normals[i] = instances[instanceID].Normal
	}
	center := box.Center()
	radius := 0.0
	for _, instanceID := range members {
		if distance := instances[instanceID].Pos.Sub(center).Length() + instances[instanceID].Radius; distance > radius {
			radius = distance
		}
	}
	return &Cluster{
		ID:      id,
		Members: members,
		Box:     box,
		Center:  center,
		Radius:  radius,
		Cone:    BuildNormalCone(normals),
		Reason:  "visible",
	}
}

func boundsOf(ids []int, instances []Instance) BBox {
	first := instances[ids[0]].Pos
	box := BBox{Min: first, Max: first}
	for _, id := range ids[1:] {
		pos := instances[id].Pos
		box.Min = Vec3{
			X: math.Min(box.Min.X, pos.X),
			Y: math.Min(box.Min.Y, pos.Y),
			Z: math.Min(box.Min.Z, pos.Z),
		}
		box.Max = Vec3{
			X: math.Max(box.Max.X, pos.X),
			Y: math.Max(box.Max.Y, pos.Y),
			Z: math.Max(box.Max.Z, pos.Z),
		}
	}
	return box
}

func coordinate(v Vec3, axis int) float64 {
	switch axis {
	case 1:
		return v.Y
	case 2:
		return v.Z
	default:
		return v.X
	}
}
