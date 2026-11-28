package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const galleryCSS = `
:root {
  --ink: #080b18;
  --night: #101b2d;
  --navy: #183047;
  --deep: #244c59;
  --teal: #356f72;
  --sage: #84b49a;
  --mint: #c4d9b6;
  --bone: #e9e3bc;
  --cream: #f7d99a;
  --coral: #e96d55;
  --line: rgba(196, 217, 182, .18);
}
* { box-sizing: border-box; }
html { background: var(--ink); color: var(--bone); }
body {
  margin: 0;
  min-height: 100vh;
  font-family: "SFMono-Regular", "Cascadia Code", "Liberation Mono", monospace;
  background:
    radial-gradient(circle at 78% 6%, rgba(53,111,114,.22), transparent 33rem),
    radial-gradient(circle at 8% 36%, rgba(233,109,85,.08), transparent 28rem),
    linear-gradient(180deg, #080b18 0%, #0b1423 60%, #080b18 100%);
}
body::before {
  content: "";
  position: fixed;
  inset: 0;
  pointer-events: none;
  opacity: .15;
  background-image: repeating-linear-gradient(0deg, transparent 0 3px, rgba(196,217,182,.08) 3px 4px);
  mix-blend-mode: soft-light;
}
a { color: inherit; }
.shell { width: min(1520px, calc(100% - 56px)); margin: 0 auto; padding: 38px 0 64px; }
.masthead {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 28px;
  padding-bottom: 28px;
  border-bottom: 1px solid var(--line);
}
.stamp { color: var(--coral); font-size: 11px; letter-spacing: .24em; text-transform: uppercase; }
h1 {
  margin: 10px 0 0;
  max-width: 880px;
  font-size: clamp(38px, 6.2vw, 92px);
  line-height: .88;
  letter-spacing: -.075em;
  font-weight: 700;
}
h1 em { color: var(--cream); font-style: normal; }
.lede { max-width: 390px; margin: 0 0 4px; color: var(--sage); font-size: 12px; line-height: 1.7; }
.lede strong { color: var(--mint); font-weight: 500; }
.hero {
  display: grid;
  grid-template-columns: minmax(0, 1.7fr) minmax(280px, .7fr);
  gap: 22px;
  margin-top: 26px;
}
.panel { border: 1px solid var(--line); background: rgba(16,27,45,.58); }
.source { margin: 0; padding: 12px; }
.source img { display: block; width: 100%; height: auto; border: 1px solid rgba(196,217,182,.10); }
figcaption, .micro { color: var(--sage); font-size: 10px; letter-spacing: .13em; text-transform: uppercase; }
figcaption { display: flex; justify-content: space-between; gap: 16px; padding: 11px 2px 1px; }
.pipeline { padding: 20px; display: flex; flex-direction: column; }
.pipeline h2 { margin: 0 0 16px; font-size: 12px; letter-spacing: .2em; color: var(--cream); text-transform: uppercase; }
.step { display: grid; grid-template-columns: 28px 1fr; gap: 12px; padding: 13px 0; border-top: 1px solid var(--line); }
.step b { color: var(--coral); font-size: 10px; font-weight: 500; }
.step span { color: var(--mint); font-size: 11px; line-height: 1.45; }
.step small { display: block; color: var(--sage); margin-top: 4px; font-size: 9px; line-height: 1.45; }
.swatches { display: grid; grid-template-columns: repeat(8, 1fr); gap: 4px; margin-top: auto; padding-top: 18px; }
.swatches i { height: 13px; background: var(--c); }
.section-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 24px;
  margin: 42px 0 14px;
}
.section-head h2 { margin: 0; font-size: 13px; letter-spacing: .2em; color: var(--cream); text-transform: uppercase; }
.section-head p { margin: 0; color: var(--sage); font-size: 10px; }
.grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 18px; }
.card { position: relative; border: 1px solid var(--line); background: var(--night); }
.card::before {
  content: ""; position: absolute; inset: 0; pointer-events: none;
  background: linear-gradient(135deg, rgba(233,109,85,.28), transparent 20%);
  clip-path: polygon(0 0, 32px 0, 0 32px);
}
.card-head { display: flex; align-items: flex-start; justify-content: space-between; padding: 16px 16px 13px; }
.card-title { font-size: 18px; letter-spacing: -.04em; color: var(--bone); }
.card-title span { color: var(--coral); }
.card-scale { color: var(--cream); font-size: 10px; letter-spacing: .14em; }
.card img { display: block; width: 100%; height: auto; image-rendering: pixelated; border-top: 1px solid var(--line); border-bottom: 1px solid var(--line); }
.card-foot { display: flex; justify-content: space-between; gap: 12px; padding: 11px 16px 13px; color: var(--sage); font-size: 9px; letter-spacing: .08em; text-transform: uppercase; }
.card-foot a { color: var(--mint); text-decoration: none; border-bottom: 1px solid rgba(196,217,182,.3); }
.card-foot a:hover { color: var(--cream); border-color: var(--cream); }
.method {
  display: grid;
  grid-template-columns: .9fr 1.1fr 1.1fr;
  gap: 1px;
  margin-top: 36px;
  border: 1px solid var(--line);
  background: var(--line);
}
.method article { padding: 22px; background: rgba(8,11,24,.88); }
.method h3 { margin: 0 0 12px; color: var(--cream); font-size: 11px; letter-spacing: .16em; text-transform: uppercase; }
.method p { margin: 0; color: var(--sage); font-size: 11px; line-height: 1.7; }
.method code { color: var(--mint); }
.footer {
  display: flex;
  justify-content: space-between;
  gap: 24px;
  margin-top: 34px;
  padding-top: 17px;
  border-top: 1px solid var(--line);
  color: var(--sage);
  font-size: 10px;
}
.footer b { color: var(--mint); font-weight: 500; }
@media (max-width: 1060px) {
  .hero { grid-template-columns: 1fr; }
  .grid { grid-template-columns: 1fr; }
  .method { grid-template-columns: 1fr; }
}
@media (max-width: 620px) {
  .shell { width: min(100% - 28px, 1520px); padding-top: 24px; }
  .masthead { display: block; }
  .lede { margin-top: 18px; }
  .section-head { display: block; }
  .section-head p { margin-top: 8px; }
}
`

func writeGallery(outputDir string, results []renderResult) error {
	var b strings.Builder
	b.WriteString("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\">")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">")
	b.WriteString("<title>Multiscale Pixel Study</title><style>")
	b.WriteString(galleryCSS)
	b.WriteString("</style></head><body><main class=\"shell\">")
	writeGalleryHeader(&b)
	writeGalleryHero(&b)
	writeGalleryCards(&b, results)
	writeGalleryMethod(&b)
	b.WriteString("<footer class=\"footer\"><span>SAME SOURCE / <b>THREE GRIDS</b> / NO NEAREST-NEIGHBOUR SHRINK</span>")
	b.WriteString("<span>GO STANDARD LIBRARY ONLY</span></footer>")
	b.WriteString("</main></body></html>")
	return os.WriteFile(filepath.Join(outputDir, "index.html"), []byte(b.String()), 0o644)
}

func writeGalleryHeader(b *strings.Builder) {
	b.WriteString(`<header class="masthead">
<div><div class="stamp">Pixel reconstruction / 2026-11-29</div>
<h1>Edge-locked<br><em>pixel study.</em></h1></div>
<p class="lede">A high-resolution night scene pushed through <strong>multi-scale area sampling</strong>, a fixed 16-colour palette and semantic contour masks. The coat, hat, scarf and platform lip survive every grid.</p>
</header>`)
}

func writeGalleryHero(b *strings.Builder) {
	b.WriteString(`<section class="hero">
<figure class="panel source">
  <img src="source.png" alt="High resolution source scene: a courier with a coral scarf crossing a floating platform at night">
  <figcaption><span>High-resolution source / 960 x 540</span><a href="source.png">OPEN PNG</a></figcaption>
</figure>
<aside class="panel pipeline">
  <h2>Reconstruction pipeline</h2>
  <div class="step"><b>01</b><span>Render at 960 x 540<small>Anti-aliased geometry with separate character, outline, platform and fine-line coverage.</small></span></div>
  <div class="step"><b>02</b><span>Build a mip chain<small>Fine / mid / coarse estimates are fused against each target footprint, never sampled from one nearest pixel.</small></span></div>
  <div class="step"><b>03</b><span>Resolve coverage<small>Thin outlines and platform lips are promoted to a whole output pixel before colour reduction.</small></span></div>
  <div class="step"><b>04</b><span>Constrain the palette<small>Every final pixel maps into the same 16-colour set, with character-aware quantisation.</small></span></div>
  <div class="swatches">`)
	for _, c := range palette {
		fmt.Fprintf(b, `<i style="--c:#%02x%02x%02x" title="#%02x%02x%02x"></i>`,
			uint8(c.R*255+.5), uint8(c.G*255+.5), uint8(c.B*255+.5),
			uint8(c.R*255+.5), uint8(c.G*255+.5), uint8(c.B*255+.5))
	}
	b.WriteString(`</div></aside></section>`)
}

func writeGalleryCards(b *strings.Builder, results []renderResult) {
	b.WriteString(`<div class="section-head"><h2>Same scene / three grids</h2><p>Native pixels shown at integer magnification</p></div>`)
	b.WriteString(`<section class="grid">`)
	for _, result := range results {
		fmt.Fprintf(b, `<article class="card">
<div class="card-head"><div class="card-title">%d <span>x</span> %d</div><div class="card-scale">%dX VIEW</div></div>
<img src="%s" alt="Pixel art scene at %d by %d pixels, magnified %d times">
<div class="card-foot"><span>%d colours / edge-locked</span><a href="%s">%d x %d PNG</a></div>
</article>`, result.target.w, result.target.h, result.target.scale,
			result.magnified, result.target.w, result.target.h, result.target.scale,
			result.colors, result.native, result.target.w, result.target.h)
	}
	b.WriteString(`</section>`)
}

func writeGalleryMethod(b *strings.Builder) {
	b.WriteString(`<section class="method">
<article><h3>Multi-scale sampling</h3><p>A source-footprint area integral supplies the centre estimate. <code>mip</code> levels four times finer and roughly one target-cell wide supply detail and stability; local variance shifts the blend without ever reverting to nearest-neighbour output.</p></article>
<article><h3>Contour ownership</h3><p>Character fill, outside outline, platform surface and platform lip are rasterised into independent coverage masks. A cell with enough mask energy claims a solid palette index before colour quantisation, so a sub-pixel silhouette cannot dissolve into sky.</p></article>
<article><h3>Palette discipline</h3><p>The 16 swatches above are the complete output vocabulary. Character and platform regions use narrowed palette subsets, removing stray hues while the isolated-pixel pass only touches unprotected background cells.</p></article>
</section>`)
}
