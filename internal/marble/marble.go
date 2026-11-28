// Package marble 实现大理石材料场：多尺度扭曲、方向性主脉、带门控的
// 裂纹分支以及共享同一条采样路径的颜色与高度。
//
// 设计要点：
//   - 所有脉络都由“全局连续的标量场”表示，不存在被截断的线段，因此
//     脉络绝不会在台阶折边或图块边界处突然停止。
//   - 分支用平滑门控 (gate) 调节连续场的振幅，分支尖端自然渐隐，而不是
//     被硬开关切断。
//   - 颜色 Mask 与凹凸高度 Height 由同一组场量导出，二者沿同一路径变化。
package marble

import (
	"math"

	"marble/internal/noise"
)

// Sample 是材料场在一个表面参数坐标上的采样结果。
type Sample struct {
	Color  [3]float64 // 线性 RGB，各通道约 [0,1]
	Mask   float64    // 脉络强度 0..1，颜色与高度共用
	Height float64    // 凹凸高度，抛光面起伏很小
}

// Field 保存固定的生成参数，同一 Field 的采样完全确定且可重复。
type Field struct {
	seed uint32
}

func New(seed uint32) *Field { return &Field{seed: seed} }

const tau = math.Pi * 2

// warp 执行两级多尺度域扭曲。低频扭曲决定大脉络走向，高频扭曲给局部
// 边缘增加抖动；两级频率不同，单频噪声造成的“规则栅栏”因此被打散。
func (f *Field) warp(u, v float64) (float64, float64) {
	// 大尺度：缓慢起伏，负责把直脉弯成自然曲线。
	wx1 := noise.FBM(u*0.75+11.3, v*0.75-4.7, 4, f.seed+11) - 0.5
	wy1 := noise.FBM(u*0.75-9.1, v*0.75+7.9, 4, f.seed+23) - 0.5
	u1, v1 := u+wx1*1.7, v+wy1*1.7

	// 小尺度：更密、更弱，负责边缘毛糙与小弯曲。
	wx2 := noise.FBM(u1*3.1+3.0, v1*3.1, 3, f.seed+47) - 0.5
	wy2 := noise.FBM(u1*3.1-6.0, v1*3.1+2.0, 3, f.seed+59) - 0.5
	return u1 + wx2*0.38, v1 + wy2*0.38
}

// veinBand 是一条全局连续的方向性脉络场。
// dirX/dirY 为走向法向（决定脉络垂直方向）；freq 控制基础密度，
// perturb 为沿走向的相位扰动；width 控制软宽度；amp 为振幅。
func veinBand(wu, wv, dirX, dirY, freq, perturb, width, amp float64, seed uint32) float64 {
	d := wu*dirX + wv*dirY
	s := -wu*dirY + wv*dirX // 沿脉络走向的坐标
	// 频率本身被缓慢调制，避免等距条纹。
	fMod := 0.75 + 0.5*noise.FBM(s*0.35+5.0, d*0.35, 3, seed)
	phase := d*freq*fMod + perturb*noise.FBM(s*0.55, d*0.22+9.0, 4, seed+7)
	band := 0.5 + 0.5*math.Sin(tau*phase)
	// 紧支撑细核：q=0 时为 1，到达 width 处平滑归零，外围恒为 0。
	// 这样脉络是细线加一圈很窄的软晕，而不是大面积发灰的宽带；
	// 整个函数处处连续，脉络不会出现硬边或断头。
	q := (1.0 - band) / width
	var g float64
	if q < 1.0 {
		k := 1.0 - q*q
		g = k * k
	}
	// 脊状细节让脉络内部出现尖锐裂纹质感。
	ridge := noise.Ridged(s*2.3+3.0, d*2.3-1.0, 3, seed+13)
	return amp * g * (0.72 + 0.28*ridge)
}

// branch 生成一组斜向分支脉。门控 gate 是连续的噪声斑块：斑块内部
// 分支完整，越过斑块边缘振幅平滑归零，所以分支末端渐隐而不会断头。
func (f *Field) branch(wu, wv float64, angle float64, seed uint32) float64 {
	dirX, dirY := math.Cos(angle), math.Sin(angle)
	s := -wu*dirY + wv*dirX
	d := wu*dirX + wv*dirY

	// 门控场：用平滑的 FBM 阈值得到有机斑块，0..1 连续。
	raw := noise.FBM(s*0.22+2.0, d*0.22-8.0, 4, seed)
	gate := smoothstep(0.52, 0.78, raw)
	// 沿分支走向再做一次长度方向的渐隐，形成尖端收束。
	taper := 0.5 + 0.5*math.Sin(noise.FBM(s*0.18, d*0.18, 3, seed+3)*tau)

	band := veinBand(wu, wv, dirX, dirY, 1.35, 1.1, 0.18, 1.0, seed+5)
	return band * gate * (0.45 + 0.55*taper)
}

func smoothstep(edge0, edge1, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-edge0)/(edge1-edge0)))
	return t * t * (3 - 2*t)
}

// Eval 在表面参数坐标 (u,v) 处采样完整材料场。
func (f *Field) Eval(u, v float64) Sample {
	wu, wv := f.warp(u, v)

	// ---- 方向性主脉：约 -62° 走向的粗脉 ----
	mainAngle := -62.0 * math.Pi / 180.0
	mainDirX, mainDirY := math.Cos(mainAngle), math.Sin(mainAngle)
	main := veinBand(wu, wv, mainDirX, mainDirY, 1.15, 1.4, 0.22, 1.0, f.seed+101)

	// ---- 两组斜交分支：与主脉形成 Y 字形分叉网络 ----
	b1 := f.branch(wu, wv, 18.0*math.Pi/180.0, f.seed+201)
	b2 := f.branch(wu, wv, -24.0*math.Pi/180.0, f.seed+301)

	// ---- 细裂纹：连续脊状场，被斑块门控成局部发丝纹 ----
	hair := noise.Ridged(wu*4.5+0.7, wv*4.5-0.3, 4, f.seed+401)
	hairGate := smoothstep(0.55, 0.8, noise.FBM(wu*0.9, wv*0.9, 3, f.seed+407))
	hair = math.Pow(hair, 4.0) * hairGate * 0.32

	// 所有场量连续，取最大值等价于在交汇处平滑并入同一条脉络。
	mask := math.Max(main, math.Max(b1, b2))
	mask = math.Max(mask, hair)
	mask = math.Max(0, math.Min(1, mask))

	// ---- 基色：暖白石材，带缓慢的云絮状明暗 ----
	cloud := noise.FBM(wu*1.4+2.0, wv*1.4, 5, f.seed+501)
	base := [3]float64{
		0.90 + 0.08*cloud,
		0.89 + 0.08*cloud,
		0.86 + 0.08*cloud,
	}
	// 脉络颜色：冷灰带一点青，与暖白基底形成抛光大理石的对比。
	veinCol := [3]float64{
		0.12 + 0.05*cloud,
		0.125 + 0.05*cloud,
		0.135 + 0.05*cloud,
	}

	color := mix3(base, veinCol, 0.92*mask)
	// 抛光石材整体微起伏：云絮 + 脉络处轻微下凹（填缝感）。
	height := 0.06*(cloud-0.5) - 0.045*mask

	return Sample{Color: color, Mask: mask, Height: height}
}

func mix3(a, b [3]float64, t float64) [3]float64 {
	return [3]float64{
		a[0] + (b[0]-a[0])*t,
		a[1] + (b[1]-a[1])*t,
		a[2] + (b[2]-a[2])*t,
	}
}

// Normal 通过对高度场做中心差分得到扰动法线（在表面切空间内）。
// eps 取表面参数空间的小步长；返回的向量已是单位向量。
func (f *Field) Normal(u, v, eps, bumpScale float64) (nx, ny, nz float64) {
	hl := f.Eval(u-eps, v).Height
	hr := f.Eval(u+eps, v).Height
	hd := f.Eval(u, v-eps).Height
	hu := f.Eval(u, v+eps).Height
	dx := (hr - hl) / (2 * eps)
	dy := (hu - hd) / (2 * eps)
	// 切空间：z 为表面外法线，x/y 为参数方向。
	vx, vy, vz := -dx*bumpScale, -dy*bumpScale, 1.0
	inv := 1.0 / math.Sqrt(vx*vx+vy*vy+vz*vz)
	return vx * inv, vy * inv, vz * inv
}
