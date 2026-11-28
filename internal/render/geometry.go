package render

// BuildSlab 构建一块水平抛光板（位于 xz 平面），细分网格让凹凸法线
// 与逐像素 UV 都能平滑变化。uvScale 把表面参数坐标映射到材料空间。
func BuildSlab(width, depth float64, nx, nz int, uvScale float64) *Mesh {
	m := &Mesh{}
	for iz := 0; iz <= nz; iz++ {
		fz := float64(iz) / float64(nz)
		for ix := 0; ix <= nx; ix++ {
			fx := float64(ix) / float64(nx)
			x := (fx - 0.5) * width
			z := (fz - 0.5) * depth
			m.Pos = append(m.Pos, Vec3{x, 0, z})
			// 上表面外法线 +Y；切线 +X、副切线 +Z。
			m.Normal = append(m.Normal, Vec3{0, 1, 0})
			m.Tangent = append(m.Tangent, Vec3{1, 0, 0})
			m.Bitangent = append(m.Bitangent, Vec3{0, 0, 1})
			m.U = append(m.U, x*uvScale)
			m.V = append(m.V, z*uvScale)
		}
	}
	row := nx + 1
	for iz := 0; iz < nz; iz++ {
		for ix := 0; ix < nx; ix++ {
			a := iz*row + ix
			b := a + 1
			c := a + row
			d := c + 1
			m.Index = append(m.Index, a, c, b, b, c, d)
		}
	}
	return m
}

// BuildStairs 构建带踢面的台阶。关键在于把每一级的“踏面 + 踢面”
// 展开到同一条连续的材料参数轴上：折边两侧的顶点共享 UV，因此材料场
// 在折缝处取到同一个值，脉络跨折边连续、绝不突然终止。
//
// 台阶沿 +z 方向逐级升高。steps 为级数；run 为踏面进深，rise 为踢面高度。
func BuildStairs(width, run, rise float64, steps int, uvScale float64) *Mesh {
	m := &Mesh{}

	// addQuad 加入一个四边形，u0/u1/v0/v1 直接指定其在材料空间的范围。
	// 水平踏面 normal=+Y，竖直踢面 normal=-Z（朝观察者）。
	addQuad := func(p0, p1, p2, p3 Vec3, n, t, b Vec3, u0, u1, v0, v1 float64) {
		base := len(m.Pos)
		m.Pos = append(m.Pos, p0, p1, p2, p3)
		for i := 0; i < 4; i++ {
			m.Normal = append(m.Normal, n)
			m.Tangent = append(m.Tangent, t)
			m.Bitangent = append(m.Bitangent, b)
		}
		m.U = append(m.U, u0, u1, u0, u1)
		m.V = append(m.V, v0, v0, v1, v1)
		m.Index = append(m.Index, base, base+2, base+1, base+1, base+2, base+3)
	}

	halfW := width * 0.5
	// depthAxis 是沿台阶剖面累计的“展开长度”，作为 v 材料坐标。
	depthAxis := 0.0
	for s := 0; s < steps; s++ {
		z0 := float64(s) * run
		z1 := z0 + run
		yTop := float64(s+1) * rise

		// 踏面（水平）：v 沿展开长度增长。
		v0 := depthAxis * uvScale
		v1 := (depthAxis + run) * uvScale
		addQuad(
			Vec3{-halfW, yTop, z0}, Vec3{halfW, yTop, z0},
			Vec3{-halfW, yTop, z1}, Vec3{halfW, yTop, z1},
			Vec3{0, 1, 0}, Vec3{1, 0, 0}, Vec3{0, 0, 1},
			-halfW*uvScale, halfW*uvScale, v0, v1,
		)
		depthAxis += run

		// 踢面（竖直）：紧接踏面的展开长度，折边处 v 完全相等。
		vr0 := depthAxis * uvScale
		vr1 := (depthAxis + rise) * uvScale
		addQuad(
			Vec3{-halfW, yTop, z1}, Vec3{halfW, yTop, z1},
			Vec3{-halfW, yTop - rise, z1}, Vec3{halfW, yTop - rise, z1},
			Vec3{0, 0, -1}, Vec3{1, 0, 0}, Vec3{0, -1, 0},
			-halfW*uvScale, halfW*uvScale, vr0, vr1,
		)
		depthAxis += rise
	}

	// 粗网格配合逐像素 shader：凹凸完全在像素阶段由高度场差分产生，
	// 不依赖顶点密度。
	return m
}
