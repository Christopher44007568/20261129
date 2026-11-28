package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

const (
	elevLight         = 0.9
	ambient           = 0.25
	zScale            = 30.0
	occlusionSoftness = 0.6
	normalStrength    = 4.5
)

// 左灯 / 右灯的方位角：x 正方向为右，因此右灯 azimuth=0，左灯 azimuth=pi。
var (
	rightLight = MakeLight(0, elevLight, 1.0)
	leftLight  = MakeLight(math.Pi, elevLight, 1.0)
)

func main() {
	in := flag.String("in", "", "输入照片路径（留空则生成内置合成场景）")
	outDir := flag.String("outdir", "output", "输出目录")
	saveDebug := flag.Bool("debug", false, "额外输出反照率/法线/高度调试图")
	flag.Parse()

	var photo *Image
	switch {
	case *in != "":
		im, err := Load(*in)
		if err != nil {
			fmt.Fprintf(os.Stderr, "读取输入失败: %v\n", err)
			os.Exit(1)
		}
		photo = im
	default:
		fmt.Println("未提供输入，使用内置合成场景")
		photo, _ = GenerateScene()
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "创建输出目录失败: %v\n", err)
		os.Exit(1)
	}

	// 1) 本征分解：颜色纹理与明暗分离。
	albedo, shading := Decompose(photo)

	// 2) 几何重建：高度场 -> 表面法线。
	height := HeightField(shading, photo.W, photo.H, 24, zScale)
	normals := Normals(height, photo.W, photo.H, normalStrength)

	// 3) 预计算 8 张光照基图（法线方向权重 + 方向遮挡）。
	basis := BuildBasis(normals, height, photo.W, photo.H, elevLight, occlusionSoftness)

	// 4) 基图按目标灯向混合，曝光与原始照片对齐。
	rightIrr := basis.Irradiance(rightLight)
	leftIrr := basis.Irradiance(leftLight)
	exposure := MatchExposure(shading, rightIrr, ambient)

	right := Relight(albedo, rightIrr, ambient, exposure)
	left := Relight(albedo, leftIrr, ambient, exposure)

	outputs := []struct {
		name string
		img  *Image
	}{
		{"original.png", photo},
		{"left_light.png", left},
		{"right_light.png", right},
	}
	for _, o := range outputs {
		path := filepath.Join(*outDir, o.name)
		if err := o.img.SavePNG(path); err != nil {
			fmt.Fprintf(os.Stderr, "保存 %s 失败: %v\n", path, err)
			os.Exit(1)
		}
		fmt.Printf("已写出 %s\n", path)
	}

	if *saveDebug {
		writeDebugMaps(*outDir, albedo, height, normals)
	}
}
