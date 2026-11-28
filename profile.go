package main

type opticalProfile struct {
	Size      int
	Stroke    int
	Tier      int
	Detail    string
	FocusCrop int
}

func (p opticalProfile) scale() float64 {
	return float64(p.Size) / designSize
}

func (p opticalProfile) snapOffset() float64 {
	if p.Stroke%2 == 1 {
		return 0.5
	}
	return 0
}

var opticalProfiles = []opticalProfile{
	{Size: 16, Stroke: 1, Tier: 0, Detail: "ESSENTIAL", FocusCrop: 6},
	{Size: 24, Stroke: 2, Tier: 1, Detail: "STRUCTURED", FocusCrop: 8},
	{Size: 48, Stroke: 3, Tier: 2, Detail: "FULL + ACCENTS", FocusCrop: 12},
}

func profileFor(size int) opticalProfile {
	for _, p := range opticalProfiles {
		if p.Size == size {
			return p
		}
	}
	panic("unsupported icon size")
}
