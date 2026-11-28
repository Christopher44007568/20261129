package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testOBJ = `v 0 0 0
v 1 0 0
v 1 1 0
v 0 1 0
vt 0 0
vt 1 0
vt 1 1
vt 0 1
f 1/1 2/2 3/3
f 1/1 4/4 3/3
`

func TestAnalyzeEndpoint(t *testing.T) {
	handler := New(nil, "")
	req := httptest.NewRequest(http.MethodPost, "/api/analyze", strings.NewReader(testOBJ))
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-Obj-Name", "quad.obj")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var response AnalyzeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Name != "quad.obj" {
		t.Errorf("name = %q, want quad.obj", response.Name)
	}
	if response.Stats.WindingIssues != 1 {
		t.Errorf("WindingIssues = %d, want 1", response.Stats.WindingIssues)
	}
	if len(response.View.OriginalTriangles) != 2 || len(response.View.CorrectedTriangles) != 2 {
		t.Errorf("view triangle counts = %d/%d", len(response.View.OriginalTriangles), len(response.View.CorrectedTriangles))
	}
	if !strings.Contains(response.CorrectedOBJ, "f ") {
		t.Errorf("corrected OBJ has no faces: %q", response.CorrectedOBJ)
	}
}

func TestDemoAndCorrectedEndpoints(t *testing.T) {
	handler := New(nil, "")
	demo := httptest.NewRecorder()
	handler.ServeHTTP(demo, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	if demo.Code != http.StatusOK {
		t.Fatalf("demo status = %d", demo.Code)
	}
	if !strings.Contains(demo.Body.String(), "f ") {
		t.Fatal("demo response is not an OBJ")
	}

	req := httptest.NewRequest(http.MethodPost, "/api/corrected", strings.NewReader(testOBJ))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("corrected status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Errorf("Content-Type = %q", got)
	}
}

func TestAnalyzeRejectsBrokenOBJ(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/analyze", strings.NewReader("v 0 0 0\nf 1 2 3\n"))
	rec := httptest.NewRecorder()
	New(nil, "").ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var payload map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if payload["error"] == "" {
		t.Fatal("error response is empty")
	}
}
