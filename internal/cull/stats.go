package cull

func finalizeStats(result *Result, instanceCount, clusterCount, referenceVisible int) {
	stats := &result.Stats
	stats.ClustersTotal = clusterCount
	stats.InstancesTotal = instanceCount
	stats.ReferenceVisibleInstances = referenceVisible

	for _, entry := range result.ClusterStats {
		switch {
		case entry.Reason == "cluster_frustum":
			stats.ClustersFrustumSkipped++
		case entry.Reason == "cluster_cone":
			stats.ClustersConeSkipped++
		default:
			stats.ClustersRechecked++
			if entry.Edge {
				stats.EdgeClustersRechecked++
			} else {
				stats.InsideClustersRechecked++
			}
		}
		stats.InstanceBoundsTests += entry.InstanceBoundsTest
		stats.InstanceConeTests += entry.InstanceConeTests
	}

	for id := range result.Visible {
		if result.Rechecked[id] {
			stats.InstancesRechecked++
		}
		if result.Visible[id] {
			stats.VisibleInstances++
		}
		switch result.CullReason[id] {
		case "instance_frustum":
			stats.InstanceFrustumCulls++
		case "instance_cone":
			stats.InstanceConeCulls++
		}
		if result.Visible[id] && !result.Reference[id] {
			stats.FalseKept++
			result.FalseKeptIDs = append(result.FalseKeptIDs, id)
		}
		if !result.Visible[id] && result.Reference[id] {
			stats.FalseCulled++
			result.FalseCulledIDs = append(result.FalseCulledIDs, id)
		}
	}
}
