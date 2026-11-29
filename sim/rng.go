package sim

// PCG implements a deterministic permuted congruential generator so every
// simulation run with the same seed produces byte-identical results.
type PCG struct {
	state uint64
	inc   uint64
}

func NewPCG(seed uint64) *PCG {
	p := &PCG{state: 0, inc: 1442695040888963407 | 1}
	p.Uint32()
	p.state += seed
	p.Uint32()
	return p
}

func (p *PCG) Uint32() uint32 {
	old := p.state
	p.state = old*6364136223846793005 + p.inc
	xorshifted := uint32(((old >> 18) ^ old) >> 27)
	rot := uint32(old >> 59)
	return (xorshifted >> rot) | (xorshifted << ((-rot) & 31))
}

// Float64 returns a pseudo-random number in [0, 1).
func (p *PCG) Float64() float64 {
	return float64(p.Uint32()>>8) / float64(1<<24)
}

// Range returns a pseudo-random number in [lo, hi).
func (p *PCG) Range(lo, hi float64) float64 {
	return lo + p.Float64()*(hi-lo)
}

// Intn returns a pseudo-random integer in [0, n).
func (p *PCG) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(p.Uint32() % uint32(n))
}
