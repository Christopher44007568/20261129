package main

import "math"

// dirFromEquirect converts equirectangular UV to a unit direction.
// u=0.5,v=0.5 looks along +Z; +Y is up.
func dirFromEquirect(u, v float64) (x, y, z float64) {
	lon := (u - 0.5) * 2 * math.Pi
	lat := (0.5 - v) * math.Pi
	cl := math.Cos(lat)
	return math.Sin(lon) * cl, math.Sin(lat), math.Cos(lon) * cl
}

func normalize3(x, y, z float64) (float64, float64, float64) {
	l := math.Sqrt(x*x + y*y + z*z)
	return x / l, y / l, z / l
}

// shade evaluates the procedural city scene for a unit direction.
// Camera sits at height camH above a ground plane; buildings rise
// from the horizon with per-block heights and lit windows.
func shade(dx, dy, dz float64) (r, g, b float64) {
	const camH = 1.6
	if dy < -1e-6 {
		// Ground plane: straight world-space grid lines.
		t := camH / -dy
		px, pz := dx*t, dz*t
		gx := math.Abs(px - math.Round(px))
		gz := math.Abs(pz - math.Round(pz))
		line := math.Min(gx, gz) * t // line width constant in world units
		base := 0.10 + 0.05*hash(int(math.Floor(px)), int(math.Floor(pz)))
		gr, gg, gb := base, base, base*1.1
		if line < 0.03 {
			gr, gg, gb = 0.55, 0.55, 0.5
		}
		fog := 1 - math.Exp(-t*0.045)
		return mix3(gr, gg, gb, 0.36, 0.33, 0.3, fog)
	}

	lat := math.Asin(clamp(dy, -1, 1))
	lon := math.Atan2(dx, dz)

	// Sky gradient with a warm horizon band.
	sr := 0.10 + 0.25*math.Exp(-lat*6)
	sg := 0.16 + 0.22*math.Exp(-lat*7)
	sb := 0.34 + 0.10*math.Exp(-lat*9)
	// HDR sun disk plus halo.
	dot := dx*sunDirVec[0] + dy*sunDirVec[1] + dz*sunDirVec[2]
	if dot > 0.9995 {
		sr, sg, sb = 60, 55, 45
	} else if dot > 0.98 {
		h := (dot - 0.98) / 0.0215
		sr += 2.5 * h
		sg += 2.0 * h
		sb += 1.2 * h
	}

	// Skyline: building cells along longitude, height in latitude angle.
	const cellW = 2 * math.Pi / 48
	cell := int(math.Floor(lon / cellW))
	top := 0.06 + 0.34*hash(cell, 7)
	if lat > 0 && lat < top {
		fr, fg, fb := facade(cell, lon, lat, cellW)
		return fr, fg, fb
	}
	return sr, sg, sb
}

func facade(cell int, lon, lat, cellW float64) (r, g, b float64) {
	tint := hash(cell, 3)
	br := 0.16 + 0.10*tint
	bg := 0.15 + 0.08*hash(cell, 5)
	bb := 0.17 + 0.09*hash(cell, 9)
	// Window grid: rows by latitude, columns by longitude.
	const rowH = 0.022
	colW := cellW / 6
	row := int(math.Floor(lat / rowH))
	col := int(math.Floor((lon - float64(cell)*cellW) / colW))
	fx := (lon - float64(cell)*cellW) / colW
	fx -= math.Floor(fx)
	fy := lat/rowH - math.Floor(lat/rowH)
	if fx > 0.25 && fx < 0.75 && fy > 0.3 && fy < 0.8 {
		if hash(cell*131+col, row) < 0.45 {
			warm := 0.6 + 0.6*hash(row, cell*17+col)
			return 1.4 * warm, 1.1 * warm, 0.55 * warm
		}
		return 0.05, 0.06, 0.09
	}
	return br, bg, bb
}

var sunDirVec = func() [3]float64 {
	x, y, z := normalize3(0.55, 0.28, 0.79)
	return [3]float64{x, y, z}
}()

func mix3(r, g, b, r2, g2, b2, t float64) (float64, float64, float64) {
	return r + (r2-r)*t, g + (g2-g)*t, b + (b2-b)*t
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// SynthPanorama renders the procedural scene into an equirectangular HDR image.
func SynthPanorama(w, h int) *HDRImage {
	img := NewHDRImage(w, h)
	for y := 0; y < h; y++ {
		v := (float64(y) + 0.5) / float64(h)
		for x := 0; x < w; x++ {
			u := (float64(x) + 0.5) / float64(w)
			dx, dy, dz := dirFromEquirect(u, v)
			r, g, b := shade(dx, dy, dz)
			img.Set(x, y, r, g, b)
		}
	}
	return img
}
