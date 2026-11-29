package inkwash

func rocksScene(w, h int) scene {
	x := func(v float64) float64 { return v * float64(w) / 1600 }
	y := func(v float64) float64 { return v * float64(h) / 1000 }
	xw := func(v float64) float64 { return v * float64(w) / 1600 }
	yh := func(v float64) float64 { return v * float64(h) / 1000 }

	layers := make([]*layer, 0, 10)
	layers = append(layers, makeAtmosphere(w, h, 0x8111, 0.02, 0.035))
	layers = append(layers, makeRocks(w, h, 0x8201, 0.30, 0.36, []rock{
		{x(1180), y(610), xw(390), yh(175), 0.10, 0.18, 0x81},
		{x(930), y(675), xw(280), yh(145), -0.08, 0.20, 0x82},
		{x(1420), y(690), xw(250), yh(150), 0.16, 0.19, 0x83},
	}))
	layers = append(layers, makeFogBand(w, h, 0x8301, 0.38, y(435), y(590), 0.52))
	layers = append(layers, makeRocks(w, h, 0x8202, 0.51, 0.50, []rock{
		{x(390), y(900), xw(250), yh(190), 0.19, 0.22, 0x86},
	}))
	layers = append(layers, makeRocks(w, h, 0x8203, 0.54, 0.53, []rock{
		{x(585), y(750), xw(395), yh(255), -0.14, 0.21, 0x84},
	}))
	layers = append(layers, makeRocks(w, h, 0x8204, 0.57, 0.55, []rock{
		{x(825), y(865), xw(300), yh(220), 0.08, 0.23, 0x85},
	}))
	layers = append(layers, makeRocks(w, h, 0x8205, 0.70, 0.66, []rock{
		{x(1240), y(935), xw(260), yh(195), -0.10, 0.20, 0x88},
	}))
	layers = append(layers, makeRocks(w, h, 0x8206, 0.74, 0.69, []rock{
		{x(1460), y(850), xw(430), yh(285), 0.12, 0.17, 0x87},
	}))
	layers = append(layers, makeRocks(w, h, 0x8207, 0.86, 0.74, []rock{
		{x(235), y(990), xw(340), yh(180), -0.08, 0.20, 0x89},
	}))
	layers = append(layers, makeRocks(w, h, 0x8208, 0.88, 0.76, []rock{
		{x(555), y(1045), xw(300), yh(130), 0.06, 0.22, 0x8a},
	}))
	layers = append(layers, makeRocks(w, h, 0x8209, 0.90, 0.73, []rock{
		{x(1030), y(1045), xw(260), yh(130), -0.14, 0.21, 0x8b},
	}))
	layers = append(layers, rockCracks(w, h, x, y, scaleFn(w, h)))
	layers = append(layers, rockBamboo(w, h, x, y, scaleFn(w, h)))
	layers = append(layers, foregroundGrass(w, h, x, y, scaleFn(w, h)))
	return scene{name: "rocks", seed: 0x8a8b8c, layers: layers}
}

func scaleFn(w, h int) func(float64) float64 {
	return func(v float64) float64 {
		return v * (float64(w)/1600 + float64(h)/1000) * 0.5
	}
}
