package server

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"objcheck/internal/obj"
)

//go:embed web/*
var webFiles embed.FS

const maxUpload = 64 << 20

type server struct {
	defaultOBJ  []byte
	defaultName string
	handler     http.Handler
}

// New returns an HTTP handler serving the audit UI. When defaultOBJ is nil the
// embedded torus demo is used.
func New(defaultOBJ []byte, defaultName string) http.Handler {
	s := &server{defaultOBJ: defaultOBJ, defaultName: defaultName}
	mux := http.NewServeMux()
	assets, err := fs.Sub(webFiles, "web")
	if err != nil {
		panic(err)
	}
	mux.HandleFunc("/", s.index)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(assets))))
	mux.HandleFunc("/api/demo", s.demo)
	mux.HandleFunc("/api/analyze", s.analyze)
	mux.HandleFunc("/api/corrected", s.corrected)
	mux.HandleFunc("/api/health", s.health)
	s.handler = securityHeaders(mux)
	return s
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

func (s *server) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	data, err := webFiles.ReadFile("web/index.html")
	if err != nil {
		http.Error(w, "UI unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (s *server) demo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	data, name := s.defaultOBJ, s.defaultName
	if len(data) == 0 {
		data, name = demoOBJ(), "demo-torus.obj"
	}
	if name == "" {
		name = "model.obj"
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Obj-Name", url.QueryEscape(filepath.Base(name)))
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", filepath.Base(name)))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (s *server) analyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	data, name, err := readUpload(w, r)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	resp, err := Analyze(data, name)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) corrected(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	data, name, err := readUpload(w, r)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	audit, err := auditBytes(data)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err)
		return
	}
	var out bytes.Buffer
	if err := obj.Write(&out, audit.Corrected); err != nil {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	if name == "" || name == "model.obj" {
		name = "fixed.obj"
	} else {
		name = strings.TrimSuffix(name, filepath.Ext(name)) + "-fixed.obj"
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(name)))
	_, _ = w.Write(out.Bytes())
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "service": "objcheck", "time": time.Now().UTC().Format(time.RFC3339),
	})
}

func auditBytes(data []byte) (*obj.Audit, error) {
	mesh, err := obj.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return obj.Analyze(mesh), nil
}

// Analyze parses and repairs an OBJ, returning both the compact audit report
// and the corrected OBJ text.
func Analyze(data []byte, name string) (*AnalyzeResponse, error) {
	audit, err := auditBytes(data)
	if err != nil {
		return nil, err
	}
	var corrected bytes.Buffer
	if err := obj.Write(&corrected, audit.Corrected); err != nil {
		return nil, err
	}
	if name == "" {
		name = "model.obj"
	}
	return &AnalyzeResponse{
		Name: name, Stats: audit.Stats, UVIslands: audit.UVIslands,
		Warnings: audit.Warnings, Triangles: audit.Triangles,
		View: buildView(audit), CorrectedOBJ: corrected.String(),
	}, nil
}

func readUpload(w http.ResponseWriter, r *http.Request) ([]byte, string, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	name := decodeName(r.Header.Get("X-Obj-Name"))
	contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	var data []byte
	var err error
	if strings.HasPrefix(contentType, "multipart/") {
		if parseErr := r.ParseMultipartForm(maxUpload); parseErr != nil {
			return nil, name, fmt.Errorf("read multipart upload: %w", parseErr)
		}
		if r.MultipartForm != nil {
			defer r.MultipartForm.RemoveAll()
		}
		file, header, openErr := r.FormFile("file")
		if openErr != nil {
			file, header, openErr = r.FormFile("model")
		}
		if openErr != nil {
			return nil, name, errors.New("multipart upload needs a file or model field")
		}
		defer file.Close()
		if name == "" {
			name = header.Filename
		}
		data, err = io.ReadAll(file)
	} else {
		data, err = io.ReadAll(r.Body)
	}
	if err != nil {
		return nil, name, err
	}
	if len(data) == 0 {
		return nil, name, errors.New("empty OBJ upload")
	}
	if name == "" {
		name = "model.obj"
	}
	return data, filepath.Base(name), nil
}

func decodeName(value string) string {
	if value == "" {
		return ""
	}
	if decoded, err := url.QueryUnescape(value); err == nil {
		return decoded
	}
	return value
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value)
}

func apiError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func methodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	apiError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
}
