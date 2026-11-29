package cull

import (
	"math"
	"testing"
)

func TestBalancedClustering(t *testing.T) {
	config := DefaultSceneConfig()
	instances := GenerateScene(config)
	clusters := BuildClusters(instances, config.TargetClusters)

	if len(clusters) != config.TargetClusters {
		t.Fatalf("cluster count = %d, want %d", len(clusters), config.TargetClusters)
	}
	seen := make(map[int]bool)
	total := 0
	for _, cluster := range clusters {
		if len(cluster.Members) != config.Count/config.TargetClusters {
			t.Fatalf("cluster %d has %d members", cluster.ID, len(cluster.Members))
		}
		for _, id := range cluster.Members {
			if seen[id] {
				t.Fatalf("instance %d assigned to multiple clusters", id)
			}
			seen[id] = true
		}
		total += len(cluster.Members)
	}
	if total != config.Count || len(seen) != config.Count {
		t.Fatalf("clustering covers %d/%d instances", len(seen), config.Count)
	}
}

func TestFrustumClassificationConservative(t *testing.T) {
	camera := DefaultCamera()
	_, frustum := camera.ViewProjection()

	// A box centered on the camera target must be inside or intersecting,
	// never reported as outside.
	center := camera.Target
	box := BBox{
		Min: center.Add(Vec3{X: -5, Y: -5, Z: -5}),
		Max: center.Add(Vec3{X: 5, Y: 5, Z: 5}),
	}
	if ClassifyAABB(box, frustum) == FrustumOutside {
		t.Fatal("central box incorrectly classified as outside")
	}

	// A box far behind the camera is fully outside.
	behind := camera.Position.Add(camera.Position.Sub(camera.Target).Scale(400))
	farBox := BBox{
		Min: behind.Add(Vec3{X: -1, Y: -1, Z: -1}),
		Max: behind.Add(Vec3{X: 1, Y: 1, Z: 1}),
	}
	if ClassifyAABB(farBox, frustum) != FrustumOutside {
		t.Fatal("box behind camera not classified as outside")
	}
}

func TestGrazingBoxIsIntersecting(t *testing.T) {
	camera := DefaultCamera()
	_, frustum := camera.ViewProjection()

	// Move a small box toward the left frustum plane until it straddles it.
	center := camera.Target
	sawInside := false
	for offset := 0.0; offset < 400; offset += 0.5 {
		candidate := center.Add(Vec3{X: offset})
		box := BBox{
			Min: candidate.Add(Vec3{X: -20, Y: -20, Z: -20}),
			Max: candidate.Add(Vec3{X: 20, Y: 20, Z: 20}),
		}
		class := ClassifyAABB(box, frustum)
		if class == FrustumInside {
			sawInside = true
		}
		if class == FrustumIntersecting {
			if !sawInside {
				t.Fatal("intersecting box observed before any fully inside box")
			}
			return
		}
		if class == FrustumOutside {
			break
		}
	}
	t.Fatal("never observed a grazing intersecting box")
}

func TestNormalConeBoundsMembers(t *testing.T) {
	config := DefaultSceneConfig()
	instances := GenerateScene(config)
	clusters := BuildClusters(instances, config.TargetClusters)

	for _, cluster := range clusters {
		for _, id := range cluster.Members {
			cosAngle := cluster.Cone.Axis.Dot(instances[id].Normal)
			angle := math.Acos(math.Max(-1, math.Min(1, cosAngle)))
			if angle > cluster.Cone.HalfAngle+1e-9 {
				t.Fatalf("cluster %d cone does not contain instance %d", cluster.ID, id)
			}
		}
	}
}

func TestPipelineMatchesReference(t *testing.T) {
	config := DefaultSceneConfig()
	instances := GenerateScene(config)
	clusters := BuildClusters(instances, config.TargetClusters)
	result := Run(instances, clusters, DefaultCamera(), config.PatchHalfAngle)

	if result.Stats.FalseCulled != 0 || result.Stats.FalseKept != 0 {
		t.Fatalf("pipeline disagrees with reference: %+v", result.Stats)
	}

	stats := result.Stats
	if stats.InstancesRechecked+stats.ClustersConeSkipped*32+stats.ClustersFrustumSkipped*32 != config.Count {
		t.Fatal("instance accounting does not close over cluster decisions")
	}
	if stats.EdgeClustersRechecked+stats.InsideClustersRechecked != stats.ClustersRechecked {
		t.Fatal("rechecked cluster accounting does not close")
	}
	if stats.InstanceBoundsTests != stats.EdgeClustersRechecked*32 {
		t.Fatalf("edge bounds tests = %d, want %d",
			stats.InstanceBoundsTests, stats.EdgeClustersRechecked*32)
	}

	for _, cluster := range clusters {
		if cluster.Edge && cluster.Skipped {
			t.Fatalf("grazing cluster %d was skipped instead of rechecked", cluster.ID)
		}
		if cluster.Class == FrustumOutside && cluster.Reason != "cluster_frustum" {
			t.Fatalf("outside cluster %d reason = %q", cluster.ID, cluster.Reason)
		}
	}
}
