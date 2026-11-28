package main

// Material is a deliberately small, fully comparable material description.
// Because every field is comparable, a Material can be used directly as a map
// key, which is what the batcher relies on when grouping draw calls.
type Material struct {
	// RGBA holds straight (non-premultiplied) color components in 0..1.
	R, G, B, A float64
	// Kind lets two otherwise identical colors belong to different shaders.
	Kind uint8
}

// Key returns the grouping key used by the batch renderer.
func (m Material) Key() Material { return m }

// Transparent reports whether the material needs order-preserving blending.
func (m Material) Transparent() bool { return m.A < 1.0 }

// Opaque reports whether the material writes depth without blending.
func (m Material) Opaque() bool { return m.A >= 1.0 }

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
