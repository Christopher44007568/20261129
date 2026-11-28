package main

type iconDef struct {
	Number string
	Name   string
	Note   string
	Focus  point
	Build  func(opticalProfile) []iconShape
}

var iconSet = []iconDef{
	{
		Number: "01",
		Name:   "SEARCH",
		Note:   "LENS + HANDLE",
		Focus:  p(14.4, 14.4),
		Build:  buildSearch,
	},
	{
		Number: "02",
		Name:   "HOME",
		Note:   "ROOF + DOOR",
		Focus:  p(13.2, 16.6),
		Build:  buildHome,
	},
	{
		Number: "03",
		Name:   "BELL",
		Note:   "DOME + CLAPPER",
		Focus:  p(12, 18.2),
		Build:  buildBell,
	},
	{
		Number: "04",
		Name:   "CALENDAR",
		Note:   "BINDING + GRID",
		Focus:  p(12.5, 10.5),
		Build:  buildCalendar,
	},
	{
		Number: "05",
		Name:   "CHAT",
		Note:   "TAIL + MESSAGE",
		Focus:  p(8.5, 17.5),
		Build:  buildChat,
	},
	{
		Number: "06",
		Name:   "SLIDERS",
		Note:   "TRACKS + KNOBS",
		Focus:  p(16, 12),
		Build:  buildSliders,
	},
}

func buildSearch(prof opticalProfile) []iconShape {
	shapes := []iconShape{strokeShape(
		circlePath(9.5, 9.5, 5.5),
		linePath(13.45, 13.45, 20.4, 20.4),
	)}
	if prof.Tier >= 2 {
		shapes = append(shapes, fillShape(palette.Accent, circlePath(9.5, 9.5, 1.0)))
	}
	return shapes
}

func buildHome(prof opticalProfile) []iconShape {
	shapes := []iconShape{
		strokeShape(
			polyPath(false, p(2.9, 11.0), p(12.0, 3.25), p(21.1, 11.0)),
			polyPath(false, p(4.55, 9.8), p(4.55, 20.0), p(19.45, 20.0), p(19.45, 9.8)),
		),
	}
	if prof.Tier >= 2 {
		shapes = append(shapes, fillShape(palette.Soft, polyPath(true,
			p(9.35, 20.0), p(9.35, 15.1), p(14.65, 15.1), p(14.65, 20.0),
		)))
	}
	if prof.Tier == 0 {
		shapes = append(shapes, fillShape(palette.Ink, polyPath(true,
			p(9.35, 20.0), p(9.35, 15.1), p(14.65, 15.1), p(14.65, 20.0),
		)))
	} else {
		shapes = append(shapes, strokeShape(polyPath(true,
			p(9.35, 20.0), p(9.35, 15.1), p(14.65, 15.1), p(14.65, 20.0),
		)))
	}
	if prof.Tier >= 2 {
		shapes = append(shapes,
			strokeShape(linePath(16.4, 6.4, 16.4, 9.5)),
			fillShape(palette.Accent, circlePath(13.25, 17.7, 0.62)),
		)
	}
	return shapes
}

func buildBell(prof opticalProfile) []iconShape {
	body := iconPath{
		moveTo(6.0, 16.35),
		lineTo(18.0, 16.35),
		cubicTo(16.25, 14.9, 15.5, 13.35, 15.5, 11.0),
		lineTo(15.5, 8.8),
		cubicTo(15.5, 5.9, 14.1, 4.35, 12.0, 4.35),
		cubicTo(9.9, 4.35, 8.5, 5.9, 8.5, 8.8),
		lineTo(8.5, 11.0),
		cubicTo(8.5, 13.35, 7.75, 14.9, 6.0, 16.35),
		closePath(),
	}
	shapes := []iconShape{strokeShape(body)}
	if prof.Tier >= 1 {
		shapes = append(shapes, strokeShape(linePath(12.0, 2.6, 12.0, 4.35)))
	}
	if prof.Tier == 0 {
		shapes = append(shapes, fillShape(palette.Ink, circlePath(12.0, 18.75, 1.35)))
	} else if prof.Tier == 1 {
		shapes = append(shapes, strokeShape(circlePath(12.0, 18.55, 1.35)))
	} else {
		shapes = append(shapes, fillShape(palette.Accent, circlePath(12.0, 18.55, 1.35)))
	}
	return shapes
}

func buildCalendar(prof opticalProfile) []iconShape {
	shapes := []iconShape{strokeShape(
		roundedRectPath(3.4, 5.35, 20.6, 20.15, 2.35),
		linePath(3.55, 9.45, 20.45, 9.45),
		linePath(8.35, 2.7, 8.35, 6.35),
		linePath(15.65, 2.7, 15.65, 6.35),
	)}
	if prof.Tier >= 1 {
		for _, x := range []float64{8.2, 12.0, 15.8} {
			shapes = append(shapes, fillShape(palette.Ink, circlePath(x, 12.75, 0.82)))
		}
	}
	if prof.Tier >= 2 {
		for _, x := range []float64{8.2, 12.0} {
			shapes = append(shapes, fillShape(palette.Ink, circlePath(x, 16.45, 0.82)))
		}
		shapes = append(shapes, fillShape(palette.Accent, circlePath(15.8, 16.45, 1.05)))
	} else if prof.Tier == 0 {
		shapes = append(shapes, fillShape(palette.Ink, circlePath(15.8, 12.75, 1.0)))
	}
	return shapes
}

func buildChat(prof opticalProfile) []iconShape {
	shapes := []iconShape{
		strokeShape(roundedRectPath(3.0, 4.05, 21.0, 16.85, 3.15)),
		strokeShape(polyPath(false, p(7.3, 16.45), p(7.55, 20.95), p(12.45, 16.7))),
	}
	if prof.Tier == 0 {
		shapes = append(shapes, fillShape(palette.Ink, circlePath(12.0, 10.45, 1.05)))
	} else {
		for _, x := range []float64{8.25, 12.0, 15.75} {
			shapes = append(shapes, fillShape(palette.Ink, circlePath(x, 10.45, 0.92)))
		}
		if prof.Tier >= 2 {
			shapes = append(shapes, fillShape(palette.Accent, circlePath(12.0, 10.45, 1.12)))
		}
	}
	return shapes
}

func buildSliders(prof opticalProfile) []iconShape {
	knobRadius := 1.55
	if prof.Tier == 0 {
		knobRadius = 2.15
	}
	shapes := []iconShape{
		strokeShape(
			linePath(3.4, 6.5, 20.6, 6.5),
			linePath(3.4, 12.0, 20.6, 12.0),
			linePath(3.4, 17.5, 20.6, 17.5),
		),
		fillShape(palette.Ink,
			circlePath(9.0, 6.5, knobRadius),
			circlePath(11.4, 17.5, knobRadius),
		),
	}
	if prof.Tier >= 2 {
		shapes = append(shapes, fillShape(palette.Accent, circlePath(16.1, 12.0, knobRadius)))
	} else {
		shapes = append(shapes, fillShape(palette.Ink, circlePath(16.1, 12.0, knobRadius)))
	}
	return shapes
}
