package server

import (
	"fmt"
	"math"
	"strings"
)

// demoOBJ builds a low-poly torus with deliberate but localized defects:
// reversed triangles, a reversed normal group, and mixed UV triangles. The
// final UV patch is entirely mirrored and must remain mirrored after repair.
func demoOBJ() []byte {
	const (
		major      = 32
		minor      = 12
		patchSize  = 8
		patchCount = major / patchSize
		majorR     = 1.25
		minorR     = 0.46
	)
	var b strings.Builder
	b.WriteString("# objcheck demo: low-poly torus with localized defects\n")
	b.WriteString("# mirrored final UV patch is intentional and valid\n")
	b.WriteString("o Demo_Torus\n")

	posRows := minor
	for u := 0; u < major; u++ {
		cu, su := math.Cos(2*math.Pi*float64(u)/major), math.Sin(2*math.Pi*float64(u)/major)
		for v := 0; v < minor; v++ {
			cv, sv := math.Cos(2*math.Pi*float64(v)/minor), math.Sin(2*math.Pi*float64(v)/minor)
			p := [3]float64{(majorR + minorR*cv) * cu, minorR * sv, (majorR + minorR*cv) * su}
			n := [3]float64{cv * cu, sv, cv * su}
			fmt.Fprintf(&b, "v %.6f %.6f %.6f\n", p[0], p[1], p[2])
			fmt.Fprintf(&b, "vn %.6f %.6f %.6f\n", n[0], n[1], n[2])
		}
	}

	uvRows := minor + 1
	for patch := 0; patch < patchCount; patch++ {
		for lu := 0; lu <= patchSize; lu++ {
			for v := 0; v <= minor; v++ {
				uCoord := float64(lu) / patchSize
				if patch == patchCount-1 {
					uCoord = 1 - uCoord
				}
				fmt.Fprintf(&b, "vt %.6f %.6f\n", uCoord, 1-float64(v)/minor)
			}
		}
	}
	for u := 0; u < major; u++ {
		for v := 0; v < minor; v++ {
			cu, su := math.Cos(2*math.Pi*float64(u)/major), math.Sin(2*math.Pi*float64(u)/major)
			cv, sv := math.Cos(2*math.Pi*float64(v)/minor), math.Sin(2*math.Pi*float64(v)/minor)
			fmt.Fprintf(&b, "vn %.6f %.6f %.6f\n", -cv*cu, -sv, -cv*su)
		}
	}

	position := func(u, v int) int { return (u%major)*posRows + (v % minor) }
	uvIndex := func(patch, local, v int) int {
		return patch*(patchSize+1)*uvRows + local*uvRows + v
	}
	normalCount := major * posRows

	serial := 0
	for u := 0; u < major; u++ {
		patch := u / patchSize
		localU := u - patch*patchSize
		for v := 0; v < minor; v++ {
			u1 := u + 1
			v1 := v + 1
			corners := [4][3]int{
				{position(u, v), uvIndex(patch, localU, v), position(u, v) + 1},
				{position(u, v1), uvIndex(patch, localU, v1), position(u, v1) + 1},
				{position(u1, v1), uvIndex(patch, localU+1, v1), position(u1, v1) + 1},
				{position(u1, v), uvIndex(patch, localU+1, v), position(u1, v) + 1},
			}
			for _, tri := range [][3][3]int{
				{corners[0], corners[1], corners[2]},
				{corners[0], corners[2], corners[3]},
			} {
				writeDemoFace(&b, tri, serial, normalCount)
				serial++
			}
		}
	}
	return []byte(b.String())
}

func writeDemoFace(b *strings.Builder, tri [3][3]int, serial, normalCount int) {
	if serial%43 == 5 {
		tri[1], tri[2] = tri[2], tri[1]
	}
	if serial%71 == 31 {
		tri[1][1], tri[2][1] = tri[2][1], tri[1][1]
	}
	if serial%59 == 17 {
		for i := range tri {
			tri[i][2] += normalCount
		}
	}
	fmt.Fprintf(b, "f %d/%d/%d %d/%d/%d %d/%d/%d\n",
		tri[0][0]+1, tri[0][1]+1, tri[0][2]+1,
		tri[1][0]+1, tri[1][1]+1, tri[1][2]+1,
		tri[2][0]+1, tri[2][1]+1, tri[2][2]+1,
	)
}
