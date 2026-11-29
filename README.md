# 20261129

Repository initialized for 20261129.

## Ferrous Weathering Study

Pure-Go (standard library only, no graphics SDK) simulation and CPU ray
tracer that renders three groups of steel spheres weathering from new metal
through half-rusted to fully corroded states.

### What it models

- **Directional growth, not random recoloring.** Corrosion nucleates only on
  damaged coating (micro-scratches, pits, and the lifted "edge shoulders"
  beside weld seams) and then spreads with a gravity-led bias plus a two-cell
  downwind drip term, producing vertical streaks rather than uniform speckle.
- **Humidity mask.** A static FBM field combined with a north-dry/south-wet
  drainage gradient drives a dynamic moisture film that recharges, diffuses
  and advects downhill. Initiation and spread rates both scale with moisture.
- **Sealed seams block spread.** Two longitude and two latitude weld bands
  are absolute barriers: moisture, rust and flaking sheets can never cross or
  even directly touch a sealed cell.
- **Coherent flaking.** Mature saturated crust detaches in irregular sheets
  grown by BFS inside a low-frequency stress field. A flake exposes pitted
  carbon steel with an oxide rim, and the exposed steel re-rusts only slowly.

### Layout

- `sim/` — grid surface, PCG RNG, 3D value/FBM noise, structure building,
  moisture/rust dynamics, flaking and material sampling.
- `render/` — vector math, sphere/plane/cylinder intersection, GGX shading,
  hemisphere ambient, soft shadows, one-bounce floor reflection and a
  parallel 2x2 supersampled ray caster.
- `cmd/render/` — assembles the three-stage scene, built-in 5x7 font and
  PNG output.
- `cmd/dump/` — writes albedo/humidity/moisture maps for inspection.

### Run

```sh
go test ./...
go run ./cmd/render -out artifacts/ferrous-weathering.png
go run ./cmd/dump artifacts
```

Output is a deterministic 1600x900 PNG for a fixed seed (override with
`-seed`).
