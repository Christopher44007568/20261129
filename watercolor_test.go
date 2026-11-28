package main

import "testing"

func TestSkyRange(t *testing.T) {
	cam := cameraPath(0)
	buf := Render(cam, imgW, imgH)
	wc := Watercolor(buf)
	minV, maxV := 1.0, 0.0
	for y := 10; y < 40; y++ {
		for x := 100; x < 380; x++ {
			v := wc[y*imgW+x].R
			if v < minV {
				minV = v
			}
			if v > maxV {
				maxV = v
			}
		}
	}
	t.Logf("sky R range: %.3f .. %.3f", minV, maxV)
}
