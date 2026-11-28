package impostor

import (
	"math"
	"testing"
)

func TestOctahedralNormalRoundTrip(t *testing.T) {
	maxError := 0.0
	for lat := -80; lat <= 80; lat += 10 {
		for lon := -180; lon < 180; lon += 10 {
			lr := float64(lat) * math.Pi / 180
			or := float64(lon) * math.Pi / 180
			n := V3(math.Cos(lr)*math.Cos(or), math.Sin(lr), math.Cos(lr)*math.Sin(or))
			u, v := encodeNormalByte(n)
			d := decodeNormalByte(u, v)
			err := math.Acos(clamp(n.Dot(d), -1, 1)) * 180 / math.Pi
			maxError = math.Max(maxError, err)
		}
	}
	if maxError > 1.2 {
		t.Fatalf("normal compression error too high: %.3f degrees", maxError)
	}
}

func TestIndustrialMeshBuilds(t *testing.T) {
	mesh := BuildIndustrialPump()
	if len(mesh.Tris) < 2000 {
		t.Fatalf("expected a detailed mesh, got %d triangles", len(mesh.Tris))
	}
	if mesh.Max.X-mesh.Min.X < 7 || mesh.Max.Y-mesh.Min.Y < 3 {
		t.Fatalf("unexpected bounds: min=%v max=%v", mesh.Min, mesh.Max)
	}
}

func testBoxMesh() *Mesh {
	m := NewMesh()
	mat := Material{Base: C(0.2, 0.5, 0.6), Roughness: 0.3, Specular: 0.7, MaterialID: 1}
	m.AddBox(V3(0, 0, 0), V3(1.5, 0.8, 0.5), mat)
	return m
}

func countRuns(row []float32, threshold float32, width int) int {
	runs, inside := 0, false
	for x := 0; x < width; x++ {
		now := row[x] >= threshold
		if now && !inside {
			runs++
		}
		inside = now
	}
	return runs
}

func countComponents(alpha []float32, w, h int, threshold float32) int {
	seen := make([]bool, len(alpha))
	queue := make([]int, 0, len(alpha))
	components := 0
	for start := range alpha {
		if seen[start] || alpha[start] < threshold {
			continue
		}
		components++
		seen[start] = true
		queue = append(queue[:0], start)
		for len(queue) > 0 {
			i := queue[0]
			queue = queue[1:]
			x, y := i%w, i/w
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					nx, ny := x+dx, y+dy
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						continue
					}
					ni := ny*w + nx
					if !seen[ni] && alpha[ni] >= threshold {
						seen[ni] = true
						queue = append(queue, ni)
					}
				}
			}
		}
	}
	return components
}

func TestIntermediateViewHasOneSilhouetteAndSoftEdges(t *testing.T) {
	mesh := testBoxMesh()
	atlas := CaptureAtlas(mesh, AtlasSpec{
		Width: 240, Height: 180, YawCount: 8, Pitches: []float64{0},
		Distance: 6, Supersample: 2, Workers: 2,
	})
	cam := OrbitCamera(22.5, 0, 6, 240, 180)
	far := atlas.RenderProxy(cam, 22.5, 0, DefaultLighting())
	if got := countComponents(far.Coverage, far.Width, far.Height, 0.5); got != 1 {
		t.Fatalf("expected one silhouette component, got %d", got)
	}
	if got := countRuns(far.Coverage[(far.Height/2)*far.Width:(far.Height/2+1)*far.Width], 0.5, far.Width); got != 1 {
		t.Fatalf("expected one silhouette crossing at mid row, got %d", got)
	}
	partial := 0
	for _, a := range far.Coverage {
		if a > 0 && a < 1 {
			partial++
		}
	}
	if partial < 20 {
		t.Fatalf("transparent edge coverage was lost, only %d partial pixels", partial)
	}
}

func TestCapturedImpostorKeepsCoverage(t *testing.T) {
	mesh := testBoxMesh()
	cam := OrbitCamera(20, 5, 6, 160, 120)
	gb := RenderGBuffer(mesh, cam, 2)
	imp := CaptureImpostor(gb, 20, 5)
	partial := 0
	for i, cov := range gb.Coverage {
		if cov > 0 && cov < 1 {
			partial++
		}
		if diff := math.Abs(float64(cov) - float64(imp.Coverage[i])/255); diff > 1.0/255 {
			t.Fatalf("coverage quantization error %.5f at %d", diff, i)
		}
	}
	if partial < 20 {
		t.Fatalf("test render had too few antialiased edge pixels: %d", partial)
	}
}
