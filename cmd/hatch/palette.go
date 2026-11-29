package main

const (
	skyR = 0xcf
	skyG = 0xdd
	skyB = 0xeb
)

func materialBase(m Material) [3]byte {
	switch m {
	case MatGrass:
		return [3]byte{0x8f, 0xa8, 0x76}
	case MatWall:
		return [3]byte{0xd8, 0xd0, 0xbc}
	case MatRoof:
		return [3]byte{0xa6, 0x5a, 0x4c}
	case MatDoor:
		return [3]byte{0x6b, 0x4a, 0x33}
	case MatTrunk:
		return [3]byte{0x75, 0x55, 0x3c}
	case MatFoliage:
		return [3]byte{0x57, 0x7d, 0x4a}
	case MatFence:
		return [3]byte{0x8d, 0x73, 0x54}
	default:
		return [3]byte{0xcc, 0xcc, 0xcc}
	}
}

// inkColor returns the stroke color per material, slightly darker than base.
func inkColor(m Material) [3]byte {
	switch m {
	case MatGrass:
		return [3]byte{0x3c, 0x52, 0x2e}
	case MatWall:
		return [3]byte{0x6f, 0x66, 0x56}
	case MatRoof:
		return [3]byte{0x5c, 0x2b, 0x24}
	case MatDoor:
		return [3]byte{0x2e, 0x1e, 0x14}
	case MatTrunk:
		return [3]byte{0x33, 0x24, 0x17}
	case MatFoliage:
		return [3]byte{0x24, 0x3d, 0x20}
	case MatFence:
		return [3]byte{0x40, 0x31, 0x20}
	default:
		return [3]byte{0x33, 0x33, 0x33}
	}
}
