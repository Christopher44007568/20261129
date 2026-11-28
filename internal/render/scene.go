package render

import (
	"image/color"
	"strings"

	"occlusionaudit/internal/occlusion"
)

var (
	colBackground = RGB(0x07101d)
	colPanel      = RGB(0x0d1928)
	colPanelEdge  = RGB(0x1d344b)
	colGrid       = RGB(0x17283a)
	colInk        = RGB(0xf2f7fb)
	colMuted      = RGB(0x8192a6)
	colAccent     = RGB(0x62d9ff)
	colPass       = RGB(0x5bf0b0)
	colPending    = RGB(0xffd166)
	colStale      = RGB(0xf4c95d)
	colCull       = RGB(0xff5470)
	colNew        = RGB(0x6fe7ff)
)

type visualObject struct {
	ID    string
	Box   Rect
	Body  color.RGBA
	Light color.RGBA
}

var sceneObjects = []visualObject{
	{ID: "OBJ-01", Box: Rect{X: 80, Y: 270, W: 180, H: 290}, Body: RGB(0x4aaef0), Light: RGB(0x99e7ff)},
	{ID: "OBJ-02", Box: Rect{X: 435, Y: 370, W: 150, H: 195}, Body: RGB(0xe8a32f), Light: RGB(0xffd875)},
	{ID: "OBJ-05", Box: Rect{X: 615, Y: 290, W: 175, H: 270}, Body: RGB(0xb96fe7), Light: RGB(0xeab8ff)},
	{ID: "OBJ-03", Box: Rect{X: 790, Y: 390, W: 38, H: 72}, Body: RGB(0x59cf73), Light: RGB(0xa6ffb6)},
	{ID: "OBJ-04", Box: Rect{X: 805, Y: 415, W: 90, H: 145}, Body: RGB(0xed5e70), Light: RGB(0xffa0ad)},
	{ID: "OBJ-06", Box: Rect{X: 895, Y: 420, W: 125, H: 140}, Body: RGB(0x55d6cc), Light: RGB(0xa1fff5)},
}

func objectByID(id string) (visualObject, bool) {
	for _, object := range sceneObjects {
		if object.ID == id {
			return object, true
		}
	}
	return visualObject{}, false
}

func drawBackdrop(canvas *Canvas) {
	canvas.VGradient(Rect{X: 0, Y: 0, W: canvas.W, H: canvas.H}, RGB(0x0c1929), colBackground)
	canvas.FillRect(Rect{X: 0, Y: 300, W: canvas.W, H: canvas.H - 300}, RGB(0x091320))
	for y := 330; y < canvas.H; y += 42 {
		canvas.Line(0, y, canvas.W, y, 1, colGrid)
	}
	vanishX, vanishY := 600, 292
	for _, x := range []int{90, 175, 260, 345, 430, 515, 610, 705, 800, 895, 980, 1065, 1150} {
		canvas.Line(vanishX, vanishY, x, canvas.H, 1, RGB(0x142638))
	}
	canvas.FillRect(Rect{X: 0, Y: 296, W: canvas.W, H: 3}, RGB(0x30465c))
	canvas.FillRect(Rect{X: 640, Y: 60, W: 295, H: 522}, RGB(0x111e2c))
	canvas.FillRect(Rect{X: 640, Y: 60, W: 295, H: 6}, RGB(0x31475f))
	canvas.FillRect(Rect{X: 640, Y: 60, W: 6, H: 522}, RGB(0x2a4056))
	canvas.Text(648, 72, "WALL-B", 1, RGB(0x52677d))
}

func drawObject(canvas *Canvas, object visualObject) {
	box := object.Box
	canvas.FillRect(Rect{X: box.X + 8, Y: box.Y + 10, W: box.W, H: box.H}, RGB(0x02050a))
	canvas.FillRect(Rect{X: box.X - 5, Y: box.Y - 5, W: box.W + 10, H: box.H + 10}, RGB(0x03070c))
	canvas.FillRect(Rect{X: box.X, Y: box.Y, W: box.W, H: box.H}, object.Body)
	canvas.FillRect(Rect{X: box.X, Y: box.Y, W: box.W, H: 12}, object.Light)
	canvas.FillRect(Rect{X: box.X, Y: box.Y + 12, W: 8, H: box.H - 12}, mix(object.Light, object.Body, 0.45))
	canvas.FillRect(Rect{X: box.X + box.W - 5, Y: box.Y + 12, W: 5, H: box.H - 12}, mix(object.Body, RGB(0x000000), 0.28))

	labelW := canvas.TextWidth(object.ID, 2) + 18
	labelH := 28
	label := Rect{X: box.CenterX() - labelW/2, Y: box.CenterY() - labelH/2, W: labelW, H: labelH}
	canvas.FillRect(label, RGB(0x05080d))
	canvas.StrokeRect(label, 2, RGB(0x283844))
	canvas.CenterText(label.CenterX(), label.Y+7, object.ID, 2, colInk)
}

func drawScene(canvas *Canvas, objectIDs []string, omitted map[string]bool) {
	wanted := make(map[string]bool, len(objectIDs))
	for _, id := range objectIDs {
		wanted[id] = true
	}
	for _, object := range sceneObjects {
		if wanted[object.ID] && !omitted[object.ID] {
			drawObject(canvas, object)
		}
	}
}

func drawHeader(canvas *Canvas, title, subtitle, right string) {
	canvas.FillRect(Rect{X: 28, Y: 24, W: 7, H: 44}, colAccent)
	canvas.Text(47, 25, title, 3, colInk)
	canvas.Text(49, 53, strings.ToUpper(subtitle), 1, colMuted)
	tagW := canvas.TextWidth(right, 1) + 22
	tag := Rect{X: canvas.W - tagW - 28, Y: 24, W: tagW, H: 22}
	canvas.FillRect(tag, RGB(0x05090f))
	canvas.StrokeRect(tag, 1, colPanelEdge)
	canvas.CenterText(tag.CenterX(), tag.Y+7, right, 1, colInk)
}

func drawFooter(canvas *Canvas, text string, warning string) {
	y := canvas.H - 32
	canvas.FillRect(Rect{X: 0, Y: y, W: canvas.W, H: 32}, RGB(0x050a11))
	canvas.FillRect(Rect{X: 0, Y: y, W: canvas.W, H: 1}, colPanelEdge)
	canvas.Text(14, y+11, text, 1, colMuted)
	if warning == "" {
		return
	}
	w := canvas.TextWidth(warning, 1) + 18
	box := Rect{X: canvas.W - w - 14, Y: y + 7, W: w, H: 17}
	canvas.FillRect(box, RGB(0x1c0b12))
	canvas.StrokeRect(box, 1, colCull)
	canvas.CenterText(box.CenterX(), box.Y+5, warning, 1, colCull)
}

func drawObjectTag(canvas *Canvas, object visualObject, text string, col color.RGBA) {
	tagW := canvas.TextWidth(text, 1) + 12
	tagY := object.Box.Y - 24
	switch object.ID {
	case "OBJ-03":
		tagY -= 16
	case "OBJ-04":
		tagY -= 17
	case "OBJ-06":
		tagY += 2
	}
	tag := Rect{X: object.Box.X, Y: tagY, W: tagW, H: 16}
	canvas.FillRect(tag, RGB(0x05080d))
	canvas.StrokeRect(tag, 1, col)
	canvas.Text(tag.X+6, tag.Y+5, text, 1, col)
}

func drawCornerOverlay(canvas *Canvas, object visualObject, text string, col color.RGBA) {
	box := Rect{X: object.Box.X - 10, Y: object.Box.Y - 10, W: object.Box.W + 20, H: object.Box.H + 20}
	canvas.CornerBox(box, 18, 2, col)
	drawObjectTag(canvas, object, text, col)
}

func drawEmptyBox(canvas *Canvas, object visualObject, label string) {
	box := Rect{X: object.Box.X - 10, Y: object.Box.Y - 10, W: object.Box.W + 20, H: object.Box.H + 20}
	canvas.DashedRect(box, 2, 8, colCull)
	textW := canvas.TextWidth(label, 1)
	canvas.Text(box.CenterX()-textW/2, box.Y-18, label, 1, colCull)
}

func candidateIndex(frame occlusion.Frame) map[string]occlusion.Candidate {
	out := make(map[string]occlusion.Candidate, len(frame.Candidates))
	for _, candidate := range frame.Candidates {
		out[candidate.ObjectID] = candidate
	}
	return out
}
