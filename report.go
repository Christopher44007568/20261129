package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type jsonSummary struct {
	Outputs        int  `json:"outputs"`
	ValidOutputs   int  `json:"validOutputs"`
	BlockedOutputs int  `json:"blockedOutputs"`
	CycleGroups    int  `json:"cycleGroups"`
	CycleNodes     int  `json:"cycleNodes"`
	TypeErrors     int  `json:"typeErrors"`
	DeadNodes      int  `json:"deadNodes"`
	PruneIdentical bool `json:"pruneIdentical"`
}

type jsonCycle struct {
	Nodes []string `json:"nodes"`
	Path  []string `json:"path"`
}

type jsonTypeError struct {
	From     string `json:"from"`
	To       string `json:"to"`
	FromType string `json:"fromType"`
	ToType   string `json:"toType"`
	Blocking bool   `json:"blocking"`
}

type jsonOutput struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Valid        bool     `json:"valid"`
	PreviewMode  string   `json:"previewMode"`
	ActiveNodes  []string `json:"activeNodes"`
	CycleNodes   []string `json:"cycleNodes,omitempty"`
	TypeErrors   []string `json:"typeErrors,omitempty"`
	MissingInput []string `json:"missingInputs,omitempty"`
}

type jsonPrune struct {
	Removed       []string `json:"removed"`
	BeforeHash    string   `json:"beforeHash"`
	AfterHash     string   `json:"afterHash"`
	PixelDelta    int      `json:"pixelDelta"`
	Identical     bool     `json:"identical"`
	OutputChecked string   `json:"outputChecked"`
}

type jsonPreview struct {
	File          string `json:"file"`
	Mode          string `json:"mode"`
	NonBackground int    `json:"nonBackgroundPixels"`
	Distinct      int    `json:"distinctColors"`
	AccentPixels  int    `json:"accentPixels"`
}

type jsonChecks struct {
	AllCycleNodesMarked bool `json:"allCycleNodesMarked"`
	ErrorPreviewsFilled bool `json:"errorPreviewsFilled"`
	PrunePreservesValid bool `json:"prunePreservesValid"`
	StrictPortTypes     bool `json:"strictPortTypes"`
}

type jsonReport struct {
	Summary   jsonSummary     `json:"summary"`
	Cycles    []jsonCycle     `json:"cycles"`
	TypeErrs  []jsonTypeError `json:"typeErrors"`
	DeadNodes []string        `json:"deadNodes"`
	Outputs   []jsonOutput    `json:"outputs"`
	Prune     jsonPrune       `json:"prune"`
	Previews  []jsonPreview   `json:"previews"`
	Checks    jsonChecks      `json:"checks"`
}

func makeJSONReport(g *Graph, a *Analysis, proof PruneProof, previews []jsonPreview) jsonReport {
	report := jsonReport{}
	report.Summary.Outputs = len(a.Outputs)
	for _, out := range a.Outputs {
		if out.Valid {
			report.Summary.ValidOutputs++
		} else {
			report.Summary.BlockedOutputs++
		}
	}
	report.Summary.CycleGroups = len(a.CycleGroups)
	allCycleMarked := true
	for _, c := range a.CycleGroups {
		report.Summary.CycleNodes += len(c.Nodes)
		report.Cycles = append(report.Cycles, jsonCycle{Nodes: c.Nodes, Path: c.Path})
		for _, id := range c.Nodes {
			if !a.Flags[id].Cycle {
				allCycleMarked = false
			}
		}
	}
	for _, e := range a.TypeErrors {
		report.Summary.TypeErrors++
		report.TypeErrs = append(report.TypeErrs, jsonTypeError{
			From:     e.Edge.FromNode + "." + e.Edge.FromPort,
			To:       e.Edge.ToNode + "." + e.Edge.ToPort,
			FromType: e.FromType.String(), ToType: e.ToType.String(),
			Blocking: e.Blocking,
		})
	}
	report.DeadNodes = append([]string(nil), a.Dead...)
	report.Summary.DeadNodes = len(a.Dead)
	for _, out := range a.Outputs {
		jo := jsonOutput{
			ID: out.NodeID, Name: out.Name, Valid: out.Valid,
			PreviewMode: out.PreviewMode, ActiveNodes: out.Active,
		}
		for _, c := range out.Cycles {
			jo.CycleNodes = append(jo.CycleNodes, c.Nodes...)
		}
		for _, e := range out.TypeErrors {
			jo.TypeErrors = append(jo.TypeErrors, e.Message)
		}
		for _, miss := range out.Missing {
			jo.MissingInput = append(jo.MissingInput, miss.Message)
		}
		report.Outputs = append(report.Outputs, jo)
	}
	report.Prune = jsonPrune{
		Removed: proof.Removed, BeforeHash: proof.BeforeHash,
		AfterHash: proof.AfterHash, PixelDelta: proof.PixelDelta,
		Identical:     proof.PixelDelta == 0 && proof.BeforeHash == proof.AfterHash,
		OutputChecked: "outA",
	}
	report.Summary.PruneIdentical = report.Prune.Identical
	report.Previews = previews
	errorFilled := true
	for _, p := range previews {
		if p.Mode != "valid" && p.NonBackground < 100 {
			errorFilled = false
		}
	}
	report.Checks = jsonChecks{
		AllCycleNodesMarked: allCycleMarked,
		ErrorPreviewsFilled: errorFilled,
		PrunePreservesValid: report.Prune.Identical,
		StrictPortTypes:     len(a.TypeErrors) > 0,
	}
	return report
}

func writeJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
