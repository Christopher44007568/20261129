# 20261129

Repository initialized for 20261129.

## Reflection Probe Gallery

Pure-Go (zero external dependencies) renderer demonstrating local
reflection probe blending in an annular indoor gallery:

- Per-eye (stereo) probe weights along a circular camera path
- Parallax-corrected cubemap lookups with normal correction
- Soft boundary blending across the two-probe junction
- Visibility rejection: probes that would sample through-wall pixels
  are discarded and the reflection falls back to the environment map

Run:

```sh
go run .
```

Outputs (in `artifacts/preview/`):

- `ring_path.png` - six-stop walkthrough of the ring path (left eye)
- `reflection_features.png` - both eyes plus probe weight, normal
  correction, boundary blend/fallback and per-eye delta maps
- `render_stats.json` - probe and per-eye reflection statistics
