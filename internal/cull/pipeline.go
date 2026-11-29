package cull

// Camera captures the exact benchmark camera parameters.
type Camera struct {
	Position Vec3
	Target   Vec3
	Up       Vec3
	FovY     float64
	Aspect   float64
	Near     float64
	Far      float64
}

func DefaultCamera() Camera {
	return Camera{
		Position: Vec3{X: 88, Y: 96, Z: 76},
		Target:   Vec3{X: 0, Y: 4, Z: 0},
		Up:       Vec3{Y: 1},
		FovY:     1.0471975511965979,
		Aspect:   1.6,
		Near:     1,
		Far:      420,
	}
}

// ViewProjection returns the combined matrix and its extracted world frustum.
func (c Camera) ViewProjection() (Mat4, Frustum) {
	view := LookAt(c.Position, c.Target, c.Up)
	projection := Perspective(c.FovY, c.Aspect, c.Near, c.Far)
	viewProjection := Mul(projection, view)
	return viewProjection, FrustumFromMatrix(viewProjection)
}

// Stats mirrors the JSON report's aggregate counters.
type Stats struct {
	ClustersTotal             int `json:"clusters_total"`
	ClustersFrustumSkipped    int `json:"clusters_frustum_skipped"`
	ClustersConeSkipped       int `json:"clusters_cone_skipped"`
	ClustersRechecked         int `json:"clusters_rechecked"`
	EdgeClustersRechecked     int `json:"edge_clusters_rechecked"`
	InsideClustersRechecked   int `json:"inside_clusters_rechecked"`
	InstancesTotal            int `json:"instances_total"`
	InstancesRechecked        int `json:"instances_rechecked"`
	InstanceBoundsTests       int `json:"instance_bounds_tests"`
	InstanceConeTests         int `json:"instance_cone_tests"`
	VisibleInstances          int `json:"visible_instances"`
	ReferenceVisibleInstances int `json:"reference_visible_instances"`
	InstanceFrustumCulls      int `json:"instance_frustum_culls"`
	InstanceConeCulls         int `json:"instance_cone_culls"`
	FalseCulled               int `json:"false_culled"`
	FalseKept                 int `json:"false_kept"`
}

// ClusterStats is the per-cluster section written to report.json.
type ClusterStats struct {
	ID                 int        `json:"id"`
	Members            int        `json:"members"`
	FrustumClass       string     `json:"frustum_class"`
	ConeCulled         bool       `json:"cone_culled"`
	Skipped            bool       `json:"skipped"`
	Reason             string     `json:"reason"`
	Edge               bool       `json:"edge"`
	InstanceBoundsTest int        `json:"instance_bounds_tests"`
	InstanceConeTests  int        `json:"instance_cone_tests"`
	Center             [3]float64 `json:"center"`
	Radius             float64    `json:"radius"`
}

// Result contains all decisions and counters from one pipeline run.
type Result struct {
	Stats          Stats
	ClusterStats   []ClusterStats
	Visible        []bool
	Reference      []bool
	Rechecked      []bool
	CullReason     []string
	FalseCulledIDs []int
	FalseKeptIDs   []int
}

// Run executes cluster culling followed by independent per-instance checks.
func Run(instances []Instance, clusters []*Cluster, camera Camera, patchHalfAngle float64) *Result {
	_, frustum := camera.ViewProjection()
	result := &Result{
		Visible:    make([]bool, len(instances)),
		Reference:  make([]bool, len(instances)),
		Rechecked:  make([]bool, len(instances)),
		CullReason: make([]string, len(instances)),
	}

	referenceVisible := 0
	for i, instance := range instances {
		visible := referenceVisibleInstance(instance, frustum, camera.Position, patchHalfAngle)
		result.Reference[i] = visible
		if visible {
			referenceVisible++
		}
	}

	for _, cluster := range clusters {
		processCluster(cluster, instances, camera, frustum, patchHalfAngle, result)
	}

	finalizeStats(result, len(instances), len(clusters), referenceVisible)
	return result
}

func processCluster(cluster *Cluster, instances []Instance, camera Camera, frustum Frustum, patchHalfAngle float64, result *Result) {
	cluster.Class = ClassifyAABB(paddedBox(cluster, instances), frustum)
	cluster.Edge = cluster.Class == FrustumIntersecting
	statsEntry := ClusterStats{
		ID:           cluster.ID,
		Members:      len(cluster.Members),
		FrustumClass: cluster.Class.String(),
		Edge:         cluster.Edge,
		Center: [3]float64{
			cluster.Center.X, cluster.Center.Y, cluster.Center.Z,
		},
		Radius: cluster.Radius,
	}

	if cluster.Class == FrustumOutside {
		cluster.Skipped = true
		cluster.Reason = "cluster_frustum"
		statsEntry.Skipped = true
		statsEntry.Reason = cluster.Reason
		for _, id := range cluster.Members {
			result.CullReason[id] = "cluster_frustum"
		}
		result.ClusterStats = append(result.ClusterStats, statsEntry)
		return
	}

	// Only fully-inside clusters may trust the aggregate cone. Grazing
	// clusters must conservatively enter per-instance rechecking.
	if cluster.Class == FrustumInside {
		coneCulled := ClusterBackfacing(cluster.Cone, cluster.Center, camera.Position, cluster.Radius, patchHalfAngle)
		cluster.ConeCull = coneCulled
		statsEntry.ConeCulled = coneCulled
		if coneCulled {
			cluster.Skipped = true
			cluster.Reason = "cluster_cone"
			statsEntry.Skipped = true
			statsEntry.Reason = cluster.Reason
			for _, id := range cluster.Members {
				result.CullReason[id] = "cluster_cone"
			}
			result.ClusterStats = append(result.ClusterStats, statsEntry)
			return
		}
	}

	recheckCluster(cluster, instances, camera, frustum, patchHalfAngle, result, &statsEntry)
}

func recheckCluster(cluster *Cluster, instances []Instance, camera Camera, frustum Frustum, patchHalfAngle float64, result *Result, statsEntry *ClusterStats) {
	for _, id := range cluster.Members {
		instance := instances[id]
		result.Rechecked[id] = true
		if cluster.Edge {
			statsEntry.InstanceBoundsTest++
			if !SphereInside(instance.Pos, instance.Radius, frustum) {
				result.CullReason[id] = "instance_frustum"
				continue
			}
		}
		statsEntry.InstanceConeTests++
		viewDir := camera.Position.Sub(instance.Pos).Normalized()
		if InstanceBackfacing(instance.Normal, viewDir, patchHalfAngle) {
			result.CullReason[id] = "instance_cone"
			continue
		}
		result.Visible[id] = true
		result.CullReason[id] = "visible"
	}
	statsEntry.Reason = "visible"
	result.ClusterStats = append(result.ClusterStats, *statsEntry)
}

func referenceVisibleInstance(instance Instance, frustum Frustum, eye Vec3, patchHalfAngle float64) bool {
	if !SphereInside(instance.Pos, instance.Radius, frustum) {
		return false
	}
	viewDir := eye.Sub(instance.Pos).Normalized()
	return !InstanceBackfacing(instance.Normal, viewDir, patchHalfAngle)
}

func paddedBox(cluster *Cluster, instances []Instance) BBox {
	radius := 0.0
	for _, id := range cluster.Members {
		if instances[id].Radius > radius {
			radius = instances[id].Radius
		}
	}
	return BBox{
		Min: cluster.Box.Min.Sub(Vec3{X: radius, Y: radius, Z: radius}),
		Max: cluster.Box.Max.Add(Vec3{X: radius, Y: radius, Z: radius}),
	}
}
