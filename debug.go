package main

import (
	"fmt"
	"path/filepath"
)

// writeDebugMaps 输出管线中间量，便于检查分解与几何重建质量。
func writeDebugMaps(outDir string, albedo *Image, height []float32, normals []Vec3) {
	w, h := albedo.W, albedo.H

	heightImg := newImage(w, h)
	normalImg := newImage(w, h)
	for p := 0; p < w*h; p++ {
		hv := height[p]
		heightImg.Pix[3*p] = hv
		heightImg.Pix[3*p+1] = hv
		heightImg.Pix[3*p+2] = hv

		n := normals[p]
		normalImg.Pix[3*p] = n.X*0.5 + 0.5
		normalImg.Pix[3*p+1] = n.Y*0.5 + 0.5
		normalImg.Pix[3*p+2] = n.Z*0.5 + 0.5
	}

	files := []struct {
		name string
		img  *Image
	}{
		{"debug_albedo.png", albedo},
		{"debug_height.png", heightImg},
		{"debug_normal.png", normalImg},
	}
	for _, f := range files {
		path := filepath.Join(outDir, f.name)
		if err := f.img.SavePNG(path); err != nil {
			fmt.Printf("调试图 %s 写出失败: %v\n", path, err)
			return
		}
		fmt.Printf("已写出 %s\n", path)
	}
}
