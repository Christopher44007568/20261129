# Fabric Material Balls

Pure-Go offline renderer for woven cloth material balls. The implementation
uses only the Go standard library: no graphics SDK, OpenGL, shader compiler,
or third-party module is required.

## Implemented Fabric Layers

- Yarn color: separate warp/weft dye colors, per-yarn tint, and linen slub
  variation driven by deterministic object-space noise.
- Period perturbation: longitude-periodic FBM moves yarn centers so threads
  wander continuously instead of forming a static screen grid.
- Weave height: warp and weft crowns plus alternating over/under interlacing
  generate a real height field; normals are derived from that height field,
  not from isolated normal noise.

The cloth is evaluated on the sphere's intrinsic longitude/latitude surface.
Yarn directions are sphere tangent vectors, so the texture remains attached
to the cloth when it bends or when the camera rotates. Longitude noise and
thread indices are periodic across the +/-pi seam; polar warp effects fade
out smoothly to avoid a latitude singularity.

## Materials

- `cotton_material_ball.png`: tight matte cotton weave with fine fuzz.
- `linen_material_ball.png`: coarser irregular yarns, strong slubs and bump.
- `silk_material_ball.png`: fine dense weave with anisotropic highlights and
  colored grazing sheen.

## Run

```bash
go run ./cmd/fabricball -size 512 -out artifacts
```

Optional camera parameters:

```bash
go run ./cmd/fabricball -yaw 1.2 -pitch 0.15 -size 512 -out artifacts
```

Validate:

```bash
go vet ./...
go test ./... -count=1
```
