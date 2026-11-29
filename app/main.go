// Сервис оповещений alerts платформы «СмартДом» (вариант 27).
// Принимает показания температуры устройства и сообщает, превышен ли порог.
// Состояние между запросами не хранится, внешние зависимости отсутствуют.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"
)

// version задаётся при сборке образа: -ldflags "-X main.version=<SHA коммита>".
var version = "dev"

const maxBodyBytes = 1 << 16

type settings struct {
	port         string
	stuID        string
	stuVariant   string
	podName      string
	threshold    float64
	thresholdRaw string
	warmup       time.Duration
	drainDelay   time.Duration
}

type server struct {
	cfg      settings
	ready    atomic.Bool
	shutting atomic.Bool
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	sec, err := strconv.ParseFloat(raw, 64)
	if err != nil || sec < 0 {
		log.Printf("WARN %s=%q не является неотрицательным числом секунд, используется %s", key, raw, fallback)
		return fallback
	}
	return time.Duration(sec * float64(time.Second))
}

func loadSettings() settings {
	host, _ := os.Hostname()
	raw := env("ALERT_THRESHOLD_C", "35")
	thr, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		log.Printf("WARN ALERT_THRESHOLD_C=%q не является числом, используется 35", raw)
		thr = 35
		raw = "35"
	}
	return settings{
		port:         env("PORT", "8107"),
		stuID:        env("STU_ID", "unknown"),
		stuVariant:   env("STU_VARIANT", "unknown"),
		podName:      env("POD_NAME", host),
		threshold:    thr,
		thresholdRaw: raw,
		warmup:       durationEnv("WARMUP_SECONDS", 2*time.Second),
		drainDelay:   durationEnv("DRAIN_DELAY_SECONDS", 3*time.Second),
	}
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("ERROR запись ответа: %v", err)
	}
}

func (s *server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"service":     "smarthome-alerts",
		"version":     version,
		"pod":         s.cfg.podName,
		"stu_id":      s.cfg.stuID,
		"stu_variant": s.cfg.stuVariant,
		"endpoints": []string{
			"GET /health/live",
			"GET /health/ready",
			"GET /version",
			"GET /config",
			"POST /telemetry",
		},
	})
}

// Liveness проверяет только сам процесс и не зависит от готовности и внешних систем.
func (s *server) handleLive(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "alive"})
}

func (s *server) handleReady(w http.ResponseWriter, _ *http.Request) {
	if s.shutting.Load() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "shutting down"})
		return
	}
	if !s.ready.Load() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "warming up"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *server) handleVersion(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"version": version, "pod": s.cfg.podName})
}

func (s *server) handleConfig(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"alert_threshold_c": s.cfg.threshold,
		"version":           version,
		"pod":               s.cfg.podName,
	})
}

type telemetryIn struct {
	DeviceID     string   `json:"device_id"`
	TemperatureC *float64 `json:"temperature_c"`
}

// Превышение порога на criticalMarginC и более градусов считается критическим.
const criticalMarginC = 10

func severity(temperature, threshold float64) string {
	switch {
	case temperature <= threshold:
		return "normal"
	case temperature < threshold+criticalMarginC:
		return "warning"
	default:
		return "critical"
	}
}

func (s *server) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var in telemetryIn
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	if in.DeviceID == "" || in.TemperatureC == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "fields device_id and temperature_c are required"})
		return
	}
	alert := *in.TemperatureC > s.cfg.threshold
	level := severity(*in.TemperatureC, s.cfg.threshold)
	log.Printf("INFO telemetry device=%s temperature_c=%v threshold_c=%v alert=%t severity=%s", in.DeviceID, *in.TemperatureC, s.cfg.threshold, alert, level)
	writeJSON(w, http.StatusOK, map[string]any{
		"device_id":     in.DeviceID,
		"temperature_c": *in.TemperatureC,
		"threshold_c":   s.cfg.threshold,
		"alert":         alert,
		"severity":      level,
		"version":       version,
		"pod":           s.cfg.podName,
	})
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleRoot)
	mux.HandleFunc("GET /health/live", s.handleLive)
	mux.HandleFunc("GET /health/ready", s.handleReady)
	mux.HandleFunc("GET /version", s.handleVersion)
	mux.HandleFunc("GET /config", s.handleConfig)
	mux.HandleFunc("/telemetry", s.handleTelemetry)
	return mux
}

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)
	s := &server{cfg: loadSettings()}

	log.Printf("=== SmartHome alerts service, version %s ===", version)
	log.Printf("STU_ID=%s", s.cfg.stuID)
	log.Printf("STU_VARIANT=%s", s.cfg.stuVariant)
	log.Printf("PORT=%s", s.cfg.port)
	log.Printf("POD_NAME=%s", s.cfg.podName)
	log.Printf("ALERT_THRESHOLD_C=%s", s.cfg.thresholdRaw)

	srv := &http.Server{
		Addr:              ":" + s.cfg.port,
		Handler:           s.routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		log.Printf("Старт: сервер слушает 0.0.0.0:%s", s.cfg.port)
		serveErr <- srv.ListenAndServe()
	}()

	go func() {
		time.Sleep(s.cfg.warmup)
		s.ready.Store(true)
		log.Printf("Готовность: сервис принимает трафик (прогрев %s)", s.cfg.warmup)
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("ERROR сервер остановлен с ошибкой: %v", err)
		}
	case sig := <-stop:
		log.Printf("Остановка: получен сигнал %s", sig)
		s.shutting.Store(true)
		log.Printf("Готовность снята, ожидание %s перед закрытием соединений", s.cfg.drainDelay)
		time.Sleep(s.cfg.drainDelay)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("ERROR корректное завершение не удалось: %v", err)
			os.Exit(1)
		}
		log.Printf("Остановка: активные запросы завершены, процесс завершается")
	}
}
