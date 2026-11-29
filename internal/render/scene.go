package render

import (
	"image/color"
	"math"

	"cullingdemo/internal/cull"
)

// Projector converts world points into screen pixels.
type Projector struct {
	Matrix        cull.Mat4
	Width         int
	Height        int
	Eye           cull.Vec3
	frustumPlanes [6]cull.Plane
}

func NewProjector(matrix cull.Mat4, width, height int, eye cull.Vec3) *Projector {
	return &Projector{Matrix: matrix, Width: width, Height: height, Eye: eye}
}

// SetFrustumPlanes attaches world-space planes for ground intersection lines.
func (p *Projector) SetFrustumPlanes(planes cull.Frustum) {
	p.frustumPlanes = planes
}

// Project returns screen coordinates and view-space depth. Behind-camera
// points report ok=false.
func (p *Projector) Project(point cull.Vec3) (x, y, depth float64, ok bool) {
	xClip := p.Matrix[0]*point.X + p.Matrix[4]*point.Y + p.Matrix[8]*point.Z + p.Matrix[12]
	yClip := p.Matrix[1]*point.X + p.Matrix[5]*point.Y + p.Matrix[9]*point.Z + p.Matrix[13]
	wClip := p.Matrix[3]*point.X + p.Matrix[7]*point.Y + p.Matrix[11]*point.Z + p.Matrix[15]
	if wClip <= 0.05 {
		return 0, 0, 0, false
	}
	ndcX := xClip / wClip
	ndcY := yClip / wClip
	x = (ndcX + 1) * 0.5 * float64(p.Width)
	y = (1 - ndcY) * 0.5 * float64(p.Height)
	return x, y, point.Sub(p.Eye).Length(), true
}

// DrawGrid renders a faint world grid on the ground plane.
func (c *Canvas) DrawGrid(p *Projector) {
	gridColor := unpack(GridLine)
	for value := -200; value <= 200; value += 40 {
		c.line3D(p, cull.Vec3{X: -200, Y: 0, Z: float64(value)}, cull.Vec3{X: 200, Y: 0, Z: float64(value)}, gridColor)
		c.line3D(p, cull.Vec3{X: float64(value), Y: 0, Z: -200}, cull.Vec3{X: float64(value), Y: 0, Z: 200}, gridColor)
	}
}

func (c *Canvas) line3D(p *Projector, a, b cull.Vec3, stroke color.Color) {
	ax, ay, _, okA := p.Project(a)
	bx, by, _, okB := p.Project(b)
	if okA && okB {
		c.DrawLine(int(ax), int(ay), int(bx), int(by), stroke)
	}
}

// DrawBox draws the 12 edges of a world-space AABB.
func (c *Canvas) DrawBox(p *Projector, box cull.BBox, stroke color.Color) {
	corners := box.Corners()
	edges := [12][2]int{
		{0, 1}, {1, 2}, {2, 3}, {3, 0},
		{4, 5}, {5, 6}, {6, 7}, {7, 4},
		{0, 4}, {1, 5}, {2, 6}, {3, 7},
	}
	for _, edge := range edges {
		c.line3D(p, corners[edge[0]], corners[edge[1]], stroke)
	}
}

// ClusterColor uses the golden angle so adjacent cluster IDs differ strongly.
func ClusterColor(id int) color.RGBA {
	hue := math.Mod(float64(id)*0.618033988749895, 1)
	return HSV(hue, 0.62, 0.72)
}

func markerRadius(depth float64) int {
	radius := int(math.Round(26 / (depth*0.045 + 1)))
	if radius < 2 {
		return 2
	}
	if radius > 7 {
		return 7
	}
	return radius
}

// DrawFrustumOutline projects the eight normalized frustum corners derived
// from the camera matrices.
func (c *Canvas) DrawFrustumOutline(p *Projector) {
	stroke := unpack(FrustumLine)
	// The side edges project onto the viewport border for this camera, so the
	// most informative visible boundary is the far plane's intersection with
	// the ground plane y=0.
	plane := p.frustumPlanes[5]
	a, b, ok := groundPlaneLine(plane, 600)
	if !ok {
		return
	}
	ax, ay, _, okA := p.Project(a)
	bx, by, _, okB := p.Project(b)
	if okA && okB {
		cx0, cy0, cx1, cy1, inside := cohenSutherland(
			int(ax), int(ay), int(bx), int(by),
			0, 0, p.Width-1, p.Height-1,
		)
		if inside {
			c.DrawLine(cx0, cy0, cx1, cy1, stroke)
		}
	}
}

// groundPlaneLine intersects an outward frustum plane with y=0 and returns
// two points on the resulting line, extended by radius around the origin.
func groundPlaneLine(plane cull.Plane, radius float64) (cull.Vec3, cull.Vec3, bool) {
	n := plane.N
	if math.Abs(n.X) < 1e-9 && math.Abs(n.Z) < 1e-9 {
		return cull.Vec3{}, cull.Vec3{}, false
	}
	var point cull.Vec3
	if math.Abs(n.X) >= math.Abs(n.Z) {
		point = cull.Vec3{X: -plane.D / n.X, Y: 0, Z: 0}
	} else {
		point = cull.Vec3{X: 0, Y: 0, Z: -plane.D / n.Z}
	}
	direction := cull.Vec3{X: -n.Z, Y: 0, Z: n.X}.Normalized()
	a := point.Add(direction.Scale(-radius))
	b := point.Add(direction.Scale(radius))
	return a, b, true
}

// cohenSutherland clips a line to the screen rectangle and reports whether a
// visible segment remains.
func cohenSutherland(x0, y0, x1, y1, minX, minY, maxX, maxY int) (int, int, int, int, bool) {
	const (
		left = 1 << iota
		right
		bottom
		top
	)
	code := func(x, y int) int {
		value := 0
		if x < minX {
			value |= left
		}
		if x > maxX {
			value |= right
		}
		if y < minY {
			value |= top
		}
		if y > maxY {
			value |= bottom
		}
		return value
	}
	accept := false
	for {
		code0 := code(x0, y0)
		code1 := code(x1, y1)
		if code0 == 0 && code1 == 0 {
			accept = true
			break
		}
		if code0&code1 != 0 {
			break
		}
		outside := code0
		if outside == 0 {
			outside = code1
		}
		nx, ny := x0, y0
		switch {
		case outside&top != 0:
			nx = x0 + (x1-x0)*(minY-y0)/(y1-y0)
			ny = minY
		case outside&bottom != 0:
			nx = x0 + (x1-x0)*(maxY-y0)/(y1-y0)
			ny = maxY
		case outside&right != 0:
			ny = y0 + (y1-y0)*(maxX-x0)/(x1-x0)
			nx = maxX
		default:
			ny = y0 + (y1-y0)*(minX-x0)/(x1-x0)
			nx = minX
		}
		if outside == code0 {
			x0, y0 = nx, ny
		} else {
			x1, y1 = nx, ny
		}
	}
	return x0, y0, x1, y1, accept
}
