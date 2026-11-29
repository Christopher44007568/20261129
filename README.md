# 20261129

Repository initialized for 20261129.

## Light-field view interpolation (Go, zero dependencies)

Layered 2.5D light-field reconstruction. Occlusion layers are re-sorted
per camera and per pixel (tilted glass layers flip order across the
frame), novel views are reconstructed by multi-view sampling with
view-distance x parallax weights, and sparse sampling is flagged by a
per-pixel confidence map. Specular highlights keep their chroma because
each layer is warped and blended independently before compositing.

Run:

    go run .

Outputs (written to `artifacts/`): `left.png`, `right.png`,
`interpolated.png`, `groundtruth_center.png`, `error.png`,
`confidence.png`, `lightfield_sheet.png`, `metrics.json`.
