package impostor

import (
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"strconv"
	"strings"

	"industrialimpostor/internal/ui"
)

type AppServer struct {
	Demo   *Demo
	OutDir string
}

func NewAppServer(demo *Demo, outDir string) *AppServer {
	return &AppServer{Demo: demo, OutDir: outDir}
}

func parseView(r *http.Request) (float64, float64) {
	yaw, pitch := 34.0, 6.0
	if v, err := strconv.ParseFloat(r.URL.Query().Get("yaw"), 64); err == nil {
		yaw = v
	}
	if v, err := strconv.ParseFloat(r.URL.Query().Get("pitch"), 64); err == nil {
		pitch = v
	}
	return normalizeView(yaw, pitch)
}

func writePNG(w http.ResponseWriter, img image.Image) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	_ = encoder.Encode(w, img)
}

func (s *AppServer) frameHandler(w http.ResponseWriter, r *http.Request, kind string) {
	yaw, pitch := parseView(r)
	result := s.Demo.Result(yaw, pitch)
	switch kind {
	case "near":
		writePNG(w, result.Near.NRGBA())
	case "far":
		writePNG(w, result.Far.NRGBA())
	case "diff":
		writePNG(w, result.Diff)
	default:
		http.NotFound(w, r)
	}
}

type statsResponse struct {
	Yaw              float64 `json:"yaw"`
	Pitch            float64 `json:"pitch"`
	PSNR             float64 `json:"psnr"`
	MeanColorError   float64 `json:"meanColorError"`
	CoverageMismatch float64 `json:"coverageMismatch"`
	NearEdges        int     `json:"nearEdges"`
	FarEdges         int     `json:"farEdges"`
}

func (s *AppServer) statsHandler(w http.ResponseWriter, r *http.Request) {
	yaw, pitch := parseView(r)
	result := s.Demo.Result(yaw, pitch)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(statsResponse{
		Yaw:              result.Yaw,
		Pitch:            result.Pitch,
		PSNR:             result.Stats.PSNR,
		MeanColorError:   result.Stats.MeanColorError,
		CoverageMismatch: result.Stats.CoverageMismatch,
		NearEdges:        result.Stats.NearEdgePixels,
		FarEdges:         result.Stats.FarEdgePixels,
	})
}

func (s *AppServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, err := ui.Files.ReadFile("index.html")
		if err != nil {
			http.Error(w, "ui unavailable", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(data)
	})
	static := http.StripPrefix("/static/", http.FileServer(http.FS(ui.Files)))
	mux.Handle("/static/", static)
	files := http.StripPrefix("/files/", http.FileServer(http.Dir(s.OutDir)))
	mux.Handle("/files/", files)
	mux.HandleFunc("/frame/near", func(w http.ResponseWriter, r *http.Request) {
		s.frameHandler(w, r, "near")
	})
	mux.HandleFunc("/frame/far", func(w http.ResponseWriter, r *http.Request) {
		s.frameHandler(w, r, "far")
	})
	mux.HandleFunc("/frame/diff", func(w http.ResponseWriter, r *http.Request) {
		s.frameHandler(w, r, "diff")
	})
	mux.HandleFunc("/api/stats", s.statsHandler)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", strings.Join([]string{
			"default-src 'self'",
			"img-src 'self' data:",
			"style-src 'self'",
			"script-src 'self'",
		}, "; "))
		next.ServeHTTP(w, r)
	})
}
