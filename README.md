# 20261129

Repository initialized for 20261129.

## Blueprint Exploded View Renderer

Pure Go (stdlib only) renderer for blueprint-style mechanical exploded views.

```
go build -o blueprint .
./blueprint [outputDir]   # default: ./artifacts
```

Outputs: `assembly.png`, `full_exploded.png`, `partial_exploded.png`,
`legend.png`, `blueprint_sheet.png` (4-panel sheet).

- Hidden-line removal via ray/triangle occlusion sampling per edge
- Line hierarchy: primary silhouette / secondary edge / dashed hidden edge
- Depth-quantized shading keeps overlapping edges at distinct gray levels
- Paper grid is drawn first, so it never covers outlines
