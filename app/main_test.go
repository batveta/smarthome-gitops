package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer() *server {
	s := &server{cfg: settings{port: "8107", stuID: "230225", stuVariant: "27", podName: "test", threshold: 35, thresholdRaw: "35"}}
	s.ready.Store(true)
	return s
}

func do(s *server, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.routes().ServeHTTP(rec, req)
	return rec
}

func TestLiveAlwaysOK(t *testing.T) {
	s := newTestServer()
	s.ready.Store(false)
	if rec := do(s, http.MethodGet, "/health/live", ""); rec.Code != http.StatusOK {
		t.Fatalf("live: получен код %d", rec.Code)
	}
}

func TestReadyStates(t *testing.T) {
	s := newTestServer()
	if rec := do(s, http.MethodGet, "/health/ready", ""); rec.Code != http.StatusOK {
		t.Fatalf("ready: получен код %d", rec.Code)
	}
	s.shutting.Store(true)
	if rec := do(s, http.MethodGet, "/health/ready", ""); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("ready при остановке: получен код %d", rec.Code)
	}
}

func TestTelemetryAlert(t *testing.T) {
	s := newTestServer()
	rec := do(s, http.MethodPost, "/telemetry", `{"device_id":"d1","temperature_c":40}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"alert":true`) {
		t.Fatalf("ожидалось alert=true: %d %s", rec.Code, rec.Body.String())
	}
	rec = do(s, http.MethodPost, "/telemetry", `{"device_id":"d1","temperature_c":20}`)
	if !strings.Contains(rec.Body.String(), `"alert":false`) {
		t.Fatalf("ожидалось alert=false: %s", rec.Body.String())
	}
}

func TestTelemetryValidation(t *testing.T) {
	s := newTestServer()
	if rec := do(s, http.MethodPost, "/telemetry", `{"device_id":"d1"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("без temperature_c: получен код %d", rec.Code)
	}
	if rec := do(s, http.MethodGet, "/telemetry", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /telemetry: получен код %d", rec.Code)
	}
}

func TestVersionReportsBuildVersion(t *testing.T) {
	rec := do(newTestServer(), http.MethodGet, "/version", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"version":"`+version+`"`) {
		t.Fatalf("version: %d %s", rec.Code, rec.Body.String())
	}
}

func TestSeverityLevels(t *testing.T) {
	cases := map[float64]string{20: "normal", 35: "normal", 35.1: "warning", 44.9: "warning", 45: "critical"}
	for temperature, want := range cases {
		if got := severity(temperature, 35); got != want {
			t.Errorf("severity(%v): получено %q, ожидалось %q", temperature, got, want)
		}
	}
}
