# 20261129

Repository initialized for 20261129.

## Watercolor renderer (Go, stdlib only)

Ray-traced scene + watercolor post-process with temporally stable texture:

- `render.go` — camera path orbit, G-buffer (color/normal/depth/id/world-pos)
- `watercolor.go` — contour-aware pigment diffusion (never crosses occlusion
  contours), layered edge sedimentation (tight rim + broad halo), paper-grain
  granulation, all driven by fixed hash noise fields (`noise.go`)
- World-anchored pigment noise sticks to surfaces; screen-anchored paper
  grain stays fixed — no per-frame random jitter, re-runs are bit-identical

Run:

```sh
go build -o wc . && ./wc
```

Outputs in `out/`: `frameN_original.png`, `frameN_watercolor.png`, and
`frame0_zoom.png` (side-by-side magnified crop, original | watercolor).
