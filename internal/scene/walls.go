package scene

import (
	"math"
	"sort"

	"portalrender/internal/geom"
)

const WallThickness = 0.10

type WallBox struct {
	Bounds geom.AABB
	Rooms  []string
}

type edgeSpan struct {
	axis  WallAxis
	plane float64
	u0    float64
	u1    float64
	rooms map[string]struct{}
}

// BuildWalls merges coincident room boundaries, subtracts portal openings,
// and leaves lintels/sills in place. A shared wall is emitted once.
func (s *Scene) BuildWalls() []WallBox {
	spans := make([]*edgeSpan, 0, len(s.Rooms)*4)
	for _, room := range s.Rooms {
		b := room.Bounds
		spans = append(spans,
			newEdgeSpan(AxisX, b.Min.X, b.Min.Z, b.Max.Z, room.ID),
			newEdgeSpan(AxisX, b.Max.X, b.Min.Z, b.Max.Z, room.ID),
			newEdgeSpan(AxisZ, b.Min.Z, b.Min.X, b.Max.X, room.ID),
			newEdgeSpan(AxisZ, b.Max.Z, b.Min.X, b.Max.X, room.ID),
		)
	}
	merged := mergeEdgeSpans(spans)
	walls := make([]WallBox, 0, len(merged))
	for _, span := range merged {
		portals := portalsOnSpan(s.Portals, span)
		walls = append(walls, wallPieces(s.Rooms, span, portals)...)
	}
	return walls
}

func newEdgeSpan(axis WallAxis, plane, u0, u1 float64, room string) *edgeSpan {
	return &edgeSpan{
		axis:  axis,
		plane: plane,
		u0:    math.Min(u0, u1),
		u1:    math.Max(u0, u1),
		rooms: map[string]struct{}{room: {}},
	}
}

func mergeEdgeSpans(spans []*edgeSpan) []*edgeSpan {
	const eps = 1e-6
	sort.Slice(spans, func(i, j int) bool {
		if spans[i].axis != spans[j].axis {
			return spans[i].axis < spans[j].axis
		}
		if math.Abs(spans[i].plane-spans[j].plane) > eps {
			return spans[i].plane < spans[j].plane
		}
		return spans[i].u0 < spans[j].u0
	})

	result := make([]*edgeSpan, 0, len(spans))
	for _, span := range spans {
		if len(result) == 0 {
			result = append(result, span)
			continue
		}
		last := result[len(result)-1]
		samePlane := last.axis == span.axis && math.Abs(last.plane-span.plane) < eps
		touching := span.u0 <= last.u1+eps
		if samePlane && touching {
			last.u1 = math.Max(last.u1, span.u1)
			for room := range span.rooms {
				last.rooms[room] = struct{}{}
			}
			continue
		}
		result = append(result, span)
	}
	return result
}

func portalsOnSpan(portals []Portal, span *edgeSpan) []Portal {
	const eps = 1e-6
	result := make([]Portal, 0)
	for _, portal := range portals {
		if portal.Axis != span.axis || math.Abs(portal.Plane-span.plane) > eps {
			continue
		}
		if portal.U1 <= span.u0+eps || portal.U0 >= span.u1-eps {
			continue
		}
		result = append(result, portal)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].U0 < result[j].U0 })
	return result
}

func wallPieces(rooms []Room, span *edgeSpan, portals []Portal) []WallBox {
	const eps = 1e-6
	floorY, ceilingY := spanVerticalRange(rooms, span)
	roomIDs := spanRoomIDs(span)
	pieces := make([]WallBox, 0, 2+len(portals)*2)
	add := func(u0, u1, y0, y1 float64) {
		if u1 <= u0+eps || y1 <= y0+eps {
			return
		}
		pieces = append(pieces, WallBox{
			Bounds: wallBoxBounds(span.axis, span.plane, u0, u1, y0, y1),
			Rooms:  append([]string(nil), roomIDs...),
		})
	}

	cursor := span.u0
	for _, portal := range portals {
		lo := math.Max(span.u0, portal.U0)
		hi := math.Min(span.u1, portal.U1)
		if hi <= lo+eps || hi <= cursor+eps {
			continue
		}
		if lo > cursor+eps {
			add(cursor, lo, floorY, ceilingY)
		}
		if portal.Y0 > floorY+eps {
			add(lo, hi, floorY, portal.Y0)
		}
		if portal.Y1 < ceilingY-eps {
			add(lo, hi, portal.Y1, ceilingY)
		}
		cursor = math.Max(cursor, hi)
	}
	if cursor < span.u1-eps {
		add(cursor, span.u1, floorY, ceilingY)
	}
	return pieces
}

func spanVerticalRange(rooms []Room, span *edgeSpan) (float64, float64) {
	floorY := math.Inf(1)
	ceilingY := math.Inf(-1)
	for roomID := range span.rooms {
		for _, room := range rooms {
			if room.ID != roomID {
				continue
			}
			floorY = math.Min(floorY, room.Bounds.Min.Y)
			ceilingY = math.Max(ceilingY, room.Bounds.Max.Y)
		}
	}
	return floorY, ceilingY
}

func spanRoomIDs(span *edgeSpan) []string {
	ids := make([]string, 0, len(span.rooms))
	for room := range span.rooms {
		ids = append(ids, room)
	}
	sort.Strings(ids)
	return ids
}

func wallBoxBounds(axis WallAxis, plane, u0, u1, y0, y1 float64) geom.AABB {
	half := WallThickness * 0.5
	if axis == AxisX {
		return geom.NewAABB(
			geom.Vec3{X: plane - half, Y: y0, Z: u0},
			geom.Vec3{X: plane + half, Y: y1, Z: u1},
		)
	}
	return geom.NewAABB(
		geom.Vec3{X: u0, Y: y0, Z: plane - half},
		geom.Vec3{X: u1, Y: y1, Z: plane + half},
	)
}
