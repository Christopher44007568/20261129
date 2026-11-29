package surface

import "math"

// LightConfig fixes a view/light rig for one of the three rendered images.
type LightConfig struct {
	Name     string
	View     Vec2    // view direction projected on the surface plane
	ViewZ    float64 // view direction z component
	Light    Vec2    // light direction projected on the surface plane
	LightZ   float64
	Ambient  float64
	SpecGain float64
	Rough    float64 // base microfacet roughness
	Wet      bool
}

func norm3(x, y, z float64) (float64, float64, float64) {
	l := math.Sqrt(x*x + y*y + z*z)
	return x / l, y / l, z / l
}

// FrontLight is a near-top view with a moderately angled key light.
func FrontLight() LightConfig {
	vx, vy, vz := norm3(0.08, -0.12, 1)
	lx, ly, lz := norm3(-0.45, 0.38, 1.15)
	return LightConfig{
		Name: "front", View: Vec2{vx, vy}, ViewZ: vz,
		Light: Vec2{lx, ly}, LightZ: lz,
		Ambient: 0.22, SpecGain: 0.95, Rough: 0.30,
	}
}

// GrazingLight rakes the surface so scratch depth and burr edges cast glancing
// highlights that follow the local groove tangent.
func GrazingLight() LightConfig {
	vx, vy, vz := norm3(0.16, 0.05, 1)
	lx, ly, lz := norm3(0.98, -0.12, 0.10)
	return LightConfig{
		Name: "grazing", View: Vec2{vx, vy}, ViewZ: vz,
		Light: Vec2{lx, ly}, LightZ: lz,
		Ambient: 0.26, SpecGain: 1.35, Rough: 0.24,
	}
}

// WetLight uses a slightly oblique view to pick up Fresnel on the liquid.
func WetLight() LightConfig {
	vx, vy, vz := norm3(-0.18, 0.1, 1)
	lx, ly, lz := norm3(-0.4, 0.62, 0.72)
	return LightConfig{
		Name: "wet", View: Vec2{vx, vy}, ViewZ: vz,
		Light: Vec2{lx, ly}, LightZ: lz,
		Ambient: 0.20, SpecGain: 1.0, Rough: 0.28, Wet: true,
	}
}

func ggxNdotH(ndoth, rough float64) float64 {
	a2 := rough * rough * rough * rough
	d := ndoth*ndoth*(a2-1) + 1
	return a2 / (math.Pi * d * d)
}

func smithG(ndotv, ndotl, rough float64) float64 {
	k := (rough * rough) / 2
	gv := ndotv / (ndotv*(1-k) + k)
	gl := ndotl / (ndotl*(1-k) + k)
	return gv * gl
}

// fresnelSchlick with a metallic base reflectance around steel.
func fresnel(cosTheta, f0 float64) float64 {
	return f0 + (1-f0)*math.Pow(1-clamp(cosTheta, 0, 1), 5)
}

// Render shades one full image and returns linear RGB in [0,1].
func Render(hf *HeightField, nf *NormalField, wf *WetField, cfg LightConfig) [][3]float64 {
	n := hf.N
	img := make([][3]float64, n*n)
	baseAlbedo := [3]float64{0.46, 0.49, 0.54} // cool brushed steel
	f0Steel := 0.55

	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := hf.idx(x, y)
			nx, ny, nz := nf.NX[i], nf.NY[i], nf.NZ[i]

			rough := cfg.Rough
			// burrs and scratch cuts are micro-rough; flat brushed areas smoother
			rough += 0.18*hf.Burr[i] + 0.12*hf.Scratch[i]

			cover := 0.0
			if cfg.Wet && wf != nil {
				cover = wf.Water[i]
				nx, ny, nz = wf.WetNormal(i, nx, ny, nz)
				rough = lerp(rough, 0.045, cover)
			}

			// half vector
			hx, hy, hz := norm3(cfg.View.X+cfg.Light.X,
				cfg.View.Y+cfg.Light.Y, cfg.ViewZ+cfg.LightZ)
			ndotl := clamp(nx*cfg.Light.X+ny*cfg.Light.Y+nz*cfg.LightZ, 0, 1)
			ndotv := clamp(nx*cfg.View.X+ny*cfg.View.Y+nz*cfg.ViewZ, 1e-3, 1)
			ndoth := clamp(nx*hx+ny*hy+nz*hz, 0, 1)
			vdoth := clamp(cfg.View.X*hx+cfg.View.Y*hy+cfg.ViewZ*hz, 0, 1)

			D := ggxNdotH(ndoth, rough)
			G := smithG(ndotv, ndotl, rough)
			f0 := lerp(f0Steel, 0.02, cover) // dielectric water over metal
			F := fresnel(vdoth, f0)
			spec := (D * G * F) / maxF(4*ndotv*ndotl, 1e-3)
			spec *= cfg.SpecGain
			// wet free surface adds a broad dielectric Fresnel sheen and a
			// tight lens highlight, strongest toward grazing angles
			edge := 0.0
			if cover > 0.02 {
				edge = math.Pow(1-ndotv, 3)
				// droplet lens: tight bright blob; pooled film: broad sheen
				lens := math.Exp(-9 * (1 - ndoth) * (1 - ndoth))
				spec += cover * (0.35*edge + 0.6*ndotl*lens + 0.25*ndotl*ndotl*D)
			}

			// energy-conserving diffuse remainder; metal keeps a faint tint
			diffuse := (1 - F) * (1 - cover*0.85)
			albedo := baseAlbedo
			// darken the trench floor and deep cuts as they trap light
			darken := 1 - 0.45*hf.Groove[i] - 0.35*hf.Scratch[i]
			ao := clamp(0.55+0.45*nz, 0.25, 1) * darken

			// cool ambient fill plus a faint warm sky gradient
			amb := cfg.Ambient * ao
			var rgb [3]float64
			for c := 0; c < 3; c++ {
				lin := albedo[c]*(amb+0.10*ndotl*diffuse) +
					spec*ndotl*lerp(albedo[c], 1, 0.55)
				// pooled water cools the tint and lifts the dark trough floor
				lin = lerp(lin, lin*0.78+0.10*cover+0.16*cover*edge, cover*0.7)
				rgb[c] = lin
			}
			img[i] = rgb
		}
	}
	return img
}

func maxF(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
