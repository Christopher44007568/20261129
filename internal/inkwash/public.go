package inkwash

import (
	"fmt"
	"image"
	"io"
)

var sceneNames = []string{"landscape", "rocks", "mist"}

func SceneNames() []string {
	out := make([]string, len(sceneNames))
	copy(out, sceneNames)
	return out
}

func RenderScene(name string, w, h int) (*image.NRGBA, error) {
	if w < 64 || h < 64 {
		return nil, fmt.Errorf("image dimensions must be at least 64x64")
	}
	var s scene
	switch name {
	case "landscape":
		s = landscapeScene(w, h)
	case "rocks":
		s = rocksScene(w, h)
	case "mist":
		s = mistScene(w, h)
	default:
		return nil, fmt.Errorf("unknown scene %q", name)
	}
	return render(w, h, s), nil
}

func WritePNG(dst io.Writer, img image.Image) error {
	return encodePNG(dst, img)
}
