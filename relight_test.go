package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testTol = 1e-6

func TestSRGBRoundTrip(t *testing.T) {
	for _, c := range []float32{0, 0.03, 0.25, 0.5, 0.8, 1} {
		back := linearToSRGB(srgbToLinear(c))
		if d := float32(math.Abs(float64(back - c))); d > 1e-5 {
			t.Fatalf("sRGB 往返不一致: %v -> %v (差 %v)", c, back, d)
		}
	}
}

func TestNormalUnitLength(t *testing.T) {
	_, height := GenerateScene()
	normals := Normals(height, sceneW, sceneH, normalStrength)
	for p, n := range normals {
		l := float32(math.Sqrt(float64(n.X*n.X + n.Y*n.Y + n.Z*n.Z)))
		if float32(math.Abs(float64(l-1))) > 1e-4 {
			t.Fatalf("像素 %d 法线未归一化, 长度 %v", p, l)
		}
	}
}

// 共享的测试夹具：分解场景并构建光照基图。
func setupPipeline(t *testing.T) (*Image, *Image, []float32, *BasisLibrary) {
	t.Helper()
	photo, _ := GenerateScene()
	albedo, shading := Decompose(photo)
	height := HeightField(shading, photo.W, photo.H, 24, zScale)
	normals := Normals(height, photo.W, photo.H, normalStrength)
	basis := BuildBasis(normals, height, photo.W, photo.H, elevLight, occlusionSoftness)
	return photo, albedo, shading, basis
}

// 纹理不位移：左右灯输出共享同一反照率，只允许明暗因子逐像素变化，
// 颜色通道之间不允许出现任何空间搬移。这里验证两张图的"色度方向"
// （RGB 归一化方向）在每个像素完全一致。
func TestTextureDoesNotShift(t *testing.T) {
	_, albedo, shading, basis := setupPipeline(t)
	rightIrr := basis.Irradiance(rightLight)
	leftIrr := basis.Irradiance(leftLight)
	expR := MatchExposure(shading, rightIrr, ambient)
	expL := MatchExposure(shading, leftIrr, ambient)
	right := Relight(albedo, rightIrr, ambient, expR)
	left := Relight(albedo, leftIrr, ambient, expL)

	// 两张图必须来自完全相同的反照率缓冲，纹理像素逐点对应、零位移。
	if &right.Pix == &left.Pix {
		t.Fatal("意外共享输出缓冲")
	}
	for p := 0; p < right.W*right.H; p++ {
		i := p * 3
		// 发生过曝裁剪的像素跳过色度比较（裁剪只影响亮度上限）。
		clipped := false
		for k := 0; k < 3; k++ {
			if right.Pix[i+k] >= 0.999 || left.Pix[i+k] >= 0.999 {
				clipped = true
			}
		}
		if clipped {
			continue
		}
		ra := normalize3(right.Pix[i], right.Pix[i+1], right.Pix[i+2])
		la := normalize3(left.Pix[i], left.Pix[i+1], left.Pix[i+2])
		for k := 0; k < 3; k++ {
			if d := float32(math.Abs(float64(ra[k] - la[k]))); d > 1e-5 {
				t.Fatalf("像素 %d 通道 %d 色度发生变化，纹理疑似位移: %v vs %v",
					p, k, ra, la)
			}
		}
	}
}

func normalize3(r, g, b float32) [3]float32 {
	l := float32(math.Sqrt(float64(r*r + g*g + b*b)))
	if l < 1e-8 {
		return [3]float32{0, 0, 0}
	}
	return [3]float32{r / l, g / l, b / l}
}

// 强约束：重光照输出必须等于"同一反照率像素 × 单通道明暗因子"，
// 逐像素对应，不读取任何邻域像素，从数学上排除纹理位移。
func TestRelightIsPerPixelMultiplication(t *testing.T) {
	_, albedo, _, basis := setupPipeline(t)
	irr := basis.Irradiance(rightLight)
	out := Relight(albedo, irr, ambient, 1.3)

	for p := 0; p < albedo.W*albedo.H; p++ {
		shade := float32(1.3) * (ambient + irr[p])
		expected := clampf(albedo.Pix[3*p]*shade, 0, 1)
		if d := float32(math.Abs(float64(out.Pix[3*p] - expected))); d > testTol {
			t.Fatalf("像素 %d 不是逐像素乘法结果: got=%v want=%v", p, out.Pix[3*p], expected)
		}
	}
}

// 阴影随灯移动：取圆顶物体所在行，左右灯的最暗像素必须分居物体两侧，
// 且左右灯的辐照图不能完全相同。
func TestShadowsFollowLight(t *testing.T) {
	_, _, _, basis := setupPipeline(t)
	rightIrr := basis.Irradiance(rightLight)
	leftIrr := basis.Irradiance(leftLight)

	identical := true
	for p := range rightIrr {
		if float32(math.Abs(float64(rightIrr[p]-leftIrr[p]))) > 1e-4 {
			identical = false
			break
		}
	}
	if identical {
		t.Fatal("左右灯辐照图完全相同，灯光方向没有产生任何变化")
	}

	row := 150
	// 只在物体外的地面带内寻找阴影，避免物体自身法线高光干扰判断。
	argMin := func(irr []float32, x0, x1 int) int {
		bestX, bestV := 0, float32(math.MaxFloat32)
		for x := x0; x <= x1; x++ {
			if v := irr[row*sceneW+x]; v < bestV {
				bestV, bestX = v, x
			}
		}
		return bestX
	}
	rightDark := argMin(rightIrr, 20, 50) // 右灯：阴影应落在物体左侧
	leftDark := argMin(leftIrr, 160, 200) // 左灯：阴影应落在物体右侧
	if !(rightDark < 105 && leftDark > 105) {
		t.Fatalf("阴影未分居物体两侧: 右灯暗点 x=%d, 左灯暗点 x=%d (物体中心 x=105)",
			rightDark, leftDark)
	}
}

// 遮挡范围合法且低仰角光比高仰角光产生更长（更强）的阴影。
func TestOcclusionRangeAndStrength(t *testing.T) {
	_, height := GenerateScene()
	high := DirectionalOcclusion(height, sceneW, sceneH, rightLight.Dir, 1.2, occlusionSoftness)
	low := DirectionalOcclusion(height, sceneW, sceneH, rightLight.Dir, 0.35, occlusionSoftness)
	var sumHigh, sumLow float32
	for p := range high {
		if high[p] < 0 || high[p] > 1 || low[p] < 0 || low[p] > 1 {
			t.Fatalf("遮挡值越界: high=%v low=%v", high[p], low[p])
		}
		sumHigh += high[p]
		sumLow += low[p]
	}
	if sumLow >= sumHigh {
		t.Fatalf("低仰角光应产生更强遮挡: low=%.2f high=%.2f", sumLow, sumHigh)
	}
}

// 端到端：三张 PNG 必须全部生成且可被标准库重新解码。
func TestEndToEndOutputs(t *testing.T) {
	dir := t.TempDir()
	photo, albedo, shading, basis := setupPipeline(t)
	rightIrr := basis.Irradiance(rightLight)
	leftIrr := basis.Irradiance(leftLight)
	expR := MatchExposure(shading, rightIrr, ambient)
	right := Relight(albedo, rightIrr, ambient, expR)
	left := Relight(albedo, leftIrr, ambient, expR)

	files := map[string]*Image{
		"original.png":    photo,
		"right_light.png": right,
		"left_light.png":  left,
	}
	for name, img := range files {
		path := filepath.Join(dir, name)
		if err := img.SavePNG(path); err != nil {
			t.Fatalf("保存 %s 失败: %v", name, err)
		}
		reloaded, err := Load(path)
		if err != nil {
			t.Fatalf("重新解码 %s 失败: %v", name, err)
		}
		if reloaded.W != img.W || reloaded.H != img.H {
			t.Fatalf("%s 尺寸不一致", name)
		}
	}
}

// 零外部依赖：go.mod 不得 require 任何第三方模块。
func TestZeroExternalDependencies(t *testing.T) {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "require") {
		t.Fatalf("go.mod 出现 require，违反零外部依赖约束:\n%s", data)
	}
}
