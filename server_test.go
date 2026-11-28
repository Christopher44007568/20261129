package impostor

import (
	"bytes"
	"encoding/json"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testDemo(t *testing.T) *Demo {
	t.Helper()
	atlas := CaptureAtlas(testBoxMesh(), AtlasSpec{
		Width: 160, Height: 120, YawCount: 8, Pitches: []float64{0},
		Distance: 6, Supersample: 2, Workers: 2,
	})
	return NewDemo(testBoxMesh(), atlas, 160, 120, 6)
}

func TestHTTPAPI(t *testing.T) {
	demo := testDemo(t)
	server := httptest.NewServer(NewAppServer(demo, t.TempDir()).Handler())
	defer server.Close()

	get := func(path string) (*http.Response, []byte) {
		t.Helper()
		resp, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		return resp, body
	}

	resp, body := get("/")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "多角度远景代理") {
		t.Fatalf("index response invalid: status=%d", resp.StatusCode)
	}
	if resp.Header.Get("Content-Security-Policy") == "" {
		t.Fatal("missing content security policy")
	}

	resp, body = get("/api/stats?yaw=12&pitch=0")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("stats status: %d", resp.StatusCode)
	}
	var stats statsResponse
	if err := json.Unmarshal(body, &stats); err != nil {
		t.Fatalf("stats json: %v", err)
	}
	if stats.PSNR <= 0 || stats.NearEdges <= 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	for _, kind := range []string{"near", "far", "diff"} {
		resp, body = get("/frame/" + kind + "?yaw=12&pitch=0")
		if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/png" {
			t.Fatalf("%s response invalid: status=%d type=%s", kind, resp.StatusCode, resp.Header.Get("Content-Type"))
		}
		img, err := png.Decode(bytes.NewReader(body))
		if err != nil {
			t.Fatalf("%s png: %v", kind, err)
		}
		if img.Bounds().Dx() != 160 || img.Bounds().Dy() != 120 {
			t.Fatalf("%s has unexpected size %v", kind, img.Bounds())
		}
	}

	resp, body = get("/healthz")
	if resp.StatusCode != http.StatusOK || string(body) != "ok\n" {
		t.Fatalf("health response invalid: %d %q", resp.StatusCode, body)
	}
}
