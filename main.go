package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"cullingdemo/internal/cull"
	"cullingdemo/internal/render"
)

func main() {
	config := cull.DefaultSceneConfig()
	camera := cull.DefaultCamera()
	width := flag.Int("width", 1600, "image width in pixels")
	height := flag.Int("height", 1000, "image height in pixels")
	outDir := flag.String("out", "artifacts", "output directory")
	flag.Parse()

	instances := cull.GenerateScene(config)
	clusters := cull.BuildClusters(instances, config.TargetClusters)
	result := cull.Run(instances, clusters, camera, config.PatchHalfAngle)

	owner := make([]int, len(instances))
	for _, cluster := range clusters {
		for _, id := range cluster.Members {
			owner[id] = cluster.ID
		}
	}

	viewProjection, frustum := camera.ViewProjection()
	projector := render.NewProjector(viewProjection, *width, *height, camera.Position)
	projector.SetFrustumPlanes(frustum)

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatal(err)
	}
	clusterImage := render.ClusterIDImage(*width, *height, projector, instances, clusters)
	visibleImage := render.VisibleImage(*width, *height, projector, instances, clusters, owner, result.Visible)
	falseImage := render.FalseCullingImage(*width, *height, projector, instances, result)

	outputs := map[string]*render.Canvas{
		filepath.Join(*outDir, "cluster_ids.png"):       clusterImage,
		filepath.Join(*outDir, "visible_instances.png"): visibleImage,
		filepath.Join(*outDir, "false_culling.png"):     falseImage,
	}
	for path, canvas := range outputs {
		if err := canvas.Save(path); err != nil {
			fatal(err)
		}
	}

	report := cull.BuildReport(config, camera, *width, *height, result)
	reportData, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fatal(err)
	}
	reportPath := filepath.Join(*outDir, "report.json")
	if err := os.WriteFile(reportPath, append(reportData, '\n'), 0o644); err != nil {
		fatal(err)
	}

	fmt.Printf("clusters=%d frustum_skip=%d cone_skip=%d rechecked=%d visible=%d false_cull=%d false_keep=%d\n",
		result.Stats.ClustersTotal,
		result.Stats.ClustersFrustumSkipped,
		result.Stats.ClustersConeSkipped,
		result.Stats.ClustersRechecked,
		result.Stats.VisibleInstances,
		result.Stats.FalseCulled,
		result.Stats.FalseKept,
	)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "cullingdemo:", err)
	os.Exit(1)
}
