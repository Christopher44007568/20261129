package cull

// Report is the on-disk JSON contract matching artifacts/report.json.
type Report struct {
	Parameters             ReportParameters `json:"parameters"`
	Camera                 ReportCamera     `json:"camera"`
	Stats                  Stats            `json:"stats"`
	Clusters               []ClusterStats   `json:"clusters"`
	FalseCulledInstanceIDs []int            `json:"false_culled_instance_ids"`
	FalseKeptInstanceIDs   []int            `json:"false_kept_instance_ids"`
	Outputs                ReportOutputs    `json:"outputs"`
}

type ReportParameters struct {
	Instances          int   `json:"instances"`
	TargetClusters     int   `json:"target_clusters"`
	Seed               int64 `json:"seed"`
	Width              int   `json:"width"`
	Height             int   `json:"height"`
	ClusterConeCulling bool  `json:"cluster_cone_culling"`
}

type ReportCamera struct {
	Position    [3]float64 `json:"position"`
	Target      [3]float64 `json:"target"`
	FovYRadians float64    `json:"fov_y_radians"`
	Aspect      float64    `json:"aspect"`
	Near        float64    `json:"near"`
	Far         float64    `json:"far"`
}

type ReportOutputs struct {
	ClusterIDs       string `json:"cluster_ids"`
	VisibleInstances string `json:"visible_instances"`
	FalseCulling     string `json:"false_culling"`
	JSONReport       string `json:"json_report"`
}

func BuildReport(config SceneConfig, camera Camera, width, height int, result *Result) Report {
	return Report{
		Parameters: ReportParameters{
			Instances:          config.Count,
			TargetClusters:     config.TargetClusters,
			Seed:               config.Seed,
			Width:              width,
			Height:             height,
			ClusterConeCulling: true,
		},
		Camera: ReportCamera{
			Position:    [3]float64{camera.Position.X, camera.Position.Y, camera.Position.Z},
			Target:      [3]float64{camera.Target.X, camera.Target.Y, camera.Target.Z},
			FovYRadians: camera.FovY,
			Aspect:      camera.Aspect,
			Near:        camera.Near,
			Far:         camera.Far,
		},
		Stats:                  result.Stats,
		Clusters:               result.ClusterStats,
		FalseCulledInstanceIDs: nilIfEmpty(result.FalseCulledIDs),
		FalseKeptInstanceIDs:   nilIfEmpty(result.FalseKeptIDs),
		Outputs: ReportOutputs{
			ClusterIDs:       "artifacts/cluster_ids.png",
			VisibleInstances: "artifacts/visible_instances.png",
			FalseCulling:     "artifacts/false_culling.png",
			JSONReport:       "artifacts/report.json",
		},
	}
}

func nilIfEmpty(values []int) []int {
	if len(values) == 0 {
		return nil
	}
	return values
}
