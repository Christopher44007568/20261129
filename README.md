# 20261129

Repository initialized for 20261129.

## panocut

Equirectangular-to-perspective reprojection in pure Go (stdlib only).

- `synth.go` renders a procedural HDR city panorama (sky, sun, skyline, ground grid).
- `camera.go` cuts perspective views: per-pixel pinhole ray, yaw/pitch rotation,
  exact direction-to-equirect-UV inverse (`atan2`/`asin`). Vertical FOV is derived
  from horizontal FOV and aspect ratio, so pixels stay square and edges never stretch.
- `main.go` computes one global exposure from the whole panorama and reuses it for
  every view, so camera rotation never changes brightness.

Run:

```sh
go run .            # writes out/{panorama,front,up,down}.png
go test ./...       # round-trip, straight-line, square-pixel checks
```
