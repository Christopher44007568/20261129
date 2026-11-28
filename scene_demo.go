package main

// Demo materials. Repeated values are intentional so several instances share
// a batch key and exercise the merge path.
var (
	matBlue   = Material{R: 0.10, G: 0.30, B: 0.85, A: 1, Kind: 1}
	matGreen  = Material{R: 0.15, G: 0.70, B: 0.25, A: 1, Kind: 1}
	matRed    = Material{R: 0.85, G: 0.20, B: 0.20, A: 1, Kind: 1}
	matGlassA = Material{R: 0.10, G: 0.75, B: 0.90, A: 0.45, Kind: 2}
	matGlassB = Material{R: 0.95, G: 0.75, B: 0.15, A: 0.35, Kind: 2}
)

// BuildDemo constructs a scene stressing occlusion, alpha layering and
// multi-instance batching. Smaller Z means closer to the camera.
func BuildDemo() *Scene {
	s := &Scene{}

	// Opaque layers, intentionally submitted out of depth order.
	s.Add(&Object{Material: matGreen, Shape: ShapeRect,
		P: [2]float64{40, 60}, R: [2]float64{170, 170}, Z: 6})
	s.Add(&Object{Material: matRed, Shape: ShapeCircle,
		P: [2]float64{150, 150}, R: [2]float64{78, 0}, Z: 2})
	s.Add(&Object{Material: matBlue, Shape: ShapeRect,
		P: [2]float64{120, 110}, R: [2]float64{150, 120}, Z: 4})
	s.Add(&Object{Material: matGreen, Shape: ShapeRect,
		P: [2]float64{230, 40}, R: [2]float64{130, 90}, Z: 8})

	// Transparent slabs with strong overlap and interleaved materials.
	s.Add(&Object{Material: matGlassB, Shape: ShapeCircle,
		P: [2]float64{250, 200}, R: [2]float64{70, 0}, Z: 5})
	s.Add(&Object{Material: matGlassA, Shape: ShapeRect,
		P: [2]float64{180, 140}, R: [2]float64{150, 110}, Z: 3})
	s.Add(&Object{Material: matGlassA, Shape: ShapeCircle,
		P: [2]float64{110, 220}, R: [2]float64{62, 0}, Z: 1.5})
	s.Add(&Object{Material: matGlassB, Shape: ShapeRect,
		P: [2]float64{60, 30}, R: [2]float64{120, 80}, Z: 7})

	return s
}

// BatchAll indexes every scene object into a fresh batcher.
func BatchAll(s *Scene) *Batcher {
	b := NewBatcher()
	for _, o := range s.Objects() {
		b.Add(o)
	}
	return b
}
