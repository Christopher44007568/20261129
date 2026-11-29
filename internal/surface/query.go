package surface

import "math"

// GrooveAt returns the nearest pressed groove affecting point p.
func (h *SpatialHash) GrooveAt(p Vec2) GrooveQuery {
	cx := int(math.Floor(p.X / h.cell))
	cy := int(math.Floor(p.Y / h.cell))
	best := GrooveQuery{Dist: 1e18, Hit: false}
	for dx := -2; dx <= 2; dx++ {
		for dy := -2; dy <= 2; dy++ {
			for _, gid := range h.gCells[cellKey(cx+dx, cy+dy)] {
				gi := h.gSegOf[gid]
				g := h.grooves[gi]
				seg := gid - grooveSegmentOffset(h, gi)
				a, b := g.Points[seg], g.Points[seg+1]
				dist, _, closest := segmentInfo(p, a, b)
				if dist < best.Dist {
					dir := b.Sub(a).Norm()
					normal := p.Sub(closest)
					if normal.Len() < 1e-9 {
						normal = dir.Perp()
					}
					normal = normal.Norm()
					best = GrooveQuery{
						Dist:     dist,
						Normal:   normal,
						Tangent:  dir,
						Arc:      g.arc[seg],
						Width:    g.Width,
						Depth:    g.Depth,
						Burr:     g.Burr,
						Hit:      true,
						GrooveID: gi,
					}
				}
			}
		}
	}
	return best
}

// grooveSegmentOffset counts how many polyline segments precede groove gi.
func grooveSegmentOffset(h *SpatialHash, gi int) int {
	n := 0
	for k := 0; k < gi; k++ {
		n += len(h.grooves[k].Points) - 1
	}
	return n
}

// ScratchAt returns the closest fine scratch whose influence band covers p.
func (h *SpatialHash) ScratchAt(p Vec2) ScratchQuery {
	cx := int(math.Floor(p.X / h.cell))
	cy := int(math.Floor(p.Y / h.cell))
	best := ScratchQuery{Dist: 1e18, Hit: false}
	for dx := -2; dx <= 2; dx++ {
		for dy := -2; dy <= 2; dy++ {
			for _, si := range h.sCells[cellKey(cx+dx, cy+dy)] {
				s := h.scratch[si]
				dist, t, _ := segmentInfo(p, s.A, s.B)
				band := s.Width*2.2 + s.Jag + 4
				if dist > band {
					continue
				}
				if dist < best.Dist {
					best = ScratchQuery{
						Dist:   dist,
						T:      t,
						Seg:    s,
						Hit:    true,
						Inside: dist <= s.Width,
					}
				}
			}
		}
	}
	return best
}

// WarpPoint bends planar coordinates toward the groove flow so that scratches
// never cross a trench as a pasted decal: inside the influence band the point
// is displaced along the groove normal by the local trench depth, and slightly
// dragged along the tangent, making each scratch drape into the groove.
func (h *SpatialHash) WarpPoint(p Vec2) Vec2 {
	q := h.GrooveAt(p)
	if !q.Hit {
		return p
	}
	band := q.Width + 46
	if q.Dist >= band {
		return p
	}
	falloff := 1 - smoothstep(q.Width-2, band, q.Dist)
	// push the point laterally as if the surface had slumped into the trench
	depthPull := q.Depth * 26 * falloff
	tangentDrag := 10 * falloff
	return p.
		Sub(q.Normal.Scale(depthPull)).
		Add(q.Tangent.Scale(tangentDrag * 0.25))
}
