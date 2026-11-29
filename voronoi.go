package main

import (
	"math"
)

type Cell struct {
	ID       int
	Center   Vec2
	Color    V3
	Transmit float64
	Seed     uint64
}

type splitMix struct {
	state uint64
}

func newSplitMix(seed uint64) *splitMix {
	return &splitMix{state: seed + 0x9e3779b97f4a7c15}
}

func (r *splitMix) next() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

func (r *splitMix) float() float64 {
	return float64(r.next()>>11) / float64(uint64(1)<<53)
}

func (r *splitMix) intn(n int) int {
	return int(r.next() % uint64(n))
}

type paletteEntry struct {
	Color V3
	Key   byte
}

var glassPalette = []paletteEntry{
	{hex(0xb3162f), 'r'}, // ruby
	{hex(0x7e1029), 'r'}, // deep red
	{hex(0x183fb8), 'b'}, // cobalt
	{hex(0x102b78), 'b'}, // sapphire
	{hex(0x0c8439), 'g'}, // emerald
	{hex(0x087f72), 'g'}, // teal
	{hex(0xe77b09), 'a'}, // amber
	{hex(0xf0ab17), 'a'}, // gold
	{hex(0xf4d849), 'a'}, // canary
	{hex(0x612bad), 'v'}, // violet
	{hex(0x922589), 'v'}, // amethyst
	{hex(0xce326b), 'r'}, // rose
	{hex(0x138fbe), 'b'}, // sky
	{hex(0x2aa96a), 'g'}, // mint
}

func generateCells(arch Arch, seed int64, target int) []Cell {
	rng := newSplitMix(uint64(seed) ^ 0xd1b54a32d192ed03)
	cells := make([]Cell, 0, target)

	for len(cells) < target {
		bestU, bestV, bestDist := 0.0, 0.0, -1.0
		for attempt := 0; attempt < 28; attempt++ {
			u := (rng.float()*2 - 1) * arch.Half * 0.985
			v := mix(arch.Bottom, arch.Apex, rng.float())
			if !arch.ContainsMargin(u, v, 0.014) {
				continue
			}
			nearest := math.Inf(1)
			for _, cell := range cells {
				dx := u - cell.Center.X
				dy := v - cell.Center.Y
				nearest = math.Min(nearest, dx*dx+dy*dy)
			}
			if nearest > bestDist {
				bestU, bestV, bestDist = u, v, nearest
			}
		}
		if bestDist < 0 {
			continue
		}
		cell := Cell{
			ID:     len(cells),
			Center: Vec2{X: bestU, Y: bestV},
			Seed:   rng.next(),
			Color:  chooseGlassColor(bestU, bestV, rng),
		}
		cell.Transmit = 0.60 + 0.22*rng.float()
		cells = append(cells, cell)
	}
	return cells
}

func chooseGlassColor(u, v float64, rng *splitMix) V3 {
	ex := u / 1.02
	ey := (v - 0.08) / 1.30
	radius := math.Hypot(ex, ey)
	texture := fbm(u*2.1+8.2, v*2.1-3.7, 3, 0x62a9)
	radius += (texture - 0.5) * 0.12

	var keys string
	switch {
	case radius < 0.31:
		keys = "aaarrv"
	case radius < 0.60:
		keys = "rrgbbvaa"
	default:
		keys = "bbvggaarr"
	}
	key := keys[rng.intn(len(keys))]
	options := make([]int, 0, 4)
	for i := range glassPalette {
		if glassPalette[i].Key == key {
			options = append(options, i)
		}
	}
	entry := glassPalette[options[rng.intn(len(options))]]
	tint := 0.88 + 0.22*rng.float()
	glaze := 0.94 + 0.12*texture
	c := entry.Color.Mul(tint * glaze)
	return vec(clamp01(c.X), clamp01(c.Y), clamp01(c.Z))
}

type cellGrid struct {
	minX, minY float64
	size       float64
	nx, ny     int
	buckets    [][]int
	cells      []Cell
}

func newCellGrid(cells []Cell) *cellGrid {
	g := &cellGrid{
		minX: -1.10, minY: -1.36, size: 0.16,
		nx: 14, ny: 17, cells: cells,
	}
	g.buckets = make([][]int, g.nx*g.ny)
	for i := range cells {
		bx := int((cells[i].Center.X - g.minX) / g.size)
		by := int((cells[i].Center.Y - g.minY) / g.size)
		if bx < 0 || bx >= g.nx || by < 0 || by >= g.ny {
			continue
		}
		g.buckets[by*g.nx+bx] = append(g.buckets[by*g.nx+bx], i)
	}
	return g
}

func (g *cellGrid) twoNearest(u, v float64) (int, int, float64, float64) {
	bx := int((u - g.minX) / g.size)
	by := int((v - g.minY) / g.size)
	best, second := -1, -1
	bestD, secondD := math.Inf(1), math.Inf(1)
	maxRing := g.nx
	if g.ny > maxRing {
		maxRing = g.ny
	}

	for ring := 0; ring <= maxRing; ring++ {
		for yy := by - ring; yy <= by+ring; yy++ {
			if yy < 0 || yy >= g.ny {
				continue
			}
			for xx := bx - ring; xx <= bx+ring; xx++ {
				if xx < 0 || xx >= g.nx {
					continue
				}
				if ring > 0 && xx != bx-ring && xx != bx+ring &&
					yy != by-ring && yy != by+ring {
					continue
				}
				for _, idx := range g.buckets[yy*g.nx+xx] {
					dx := u - g.cells[idx].Center.X
					dy := v - g.cells[idx].Center.Y
					d := dx*dx + dy*dy
					if d < bestD {
						second, secondD = best, bestD
						best, bestD = idx, d
					} else if d < secondD {
						second, secondD = idx, d
					}
				}
			}
		}
		if best >= 0 && ring >= 1 {
			limit := float64(ring-1) * g.size
			if math.Sqrt(bestD) <= limit {
				break
			}
		}
	}
	return best, second, math.Sqrt(bestD), math.Sqrt(secondD)
}
