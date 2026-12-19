package main

import (
	"cmp"
	"crypto/rand"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Task struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type store struct {
	mu     sync.Mutex
	lastID int
	tasks  map[string]Task
}

// Prometheus metrics, labelled by HTTP method and status code.
var (
	labels          = []string{"method", "code"}
	requestCount    = promauto.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total", Help: "HTTP requests."}, labels)
	requestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{Name: "http_request_duration_seconds", Help: "HTTP request duration."}, labels)
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	port := cmp.Or(os.Getenv("PORT"), "8080")
	srv := &http.Server{Addr: ":" + port, Handler: newRouter(), ReadHeaderTimeout: 5 * time.Second}
	slog.Info("server starting", "port", port)
	slog.Error("server stopped", "error", srv.ListenAndServe())
	os.Exit(1)
}

func newRouter() http.Handler {
	s := &store{tasks: map[string]Task{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	mux.Handle("GET /metrics", promhttp.Handler())
	mux.HandleFunc("GET /tasks", s.list)
	mux.HandleFunc("POST /tasks", s.create)
	mux.HandleFunc("GET /tasks/{id}", s.task)
	mux.HandleFunc("PATCH /tasks/{id}", s.task)
	mux.HandleFunc("DELETE /tasks/{id}", s.task)
	return withTracing(promhttp.InstrumentHandlerCounter(requestCount, promhttp.InstrumentHandlerDuration(requestDuration, mux)))
}

// withTracing tags each request with a trace ID (X-Request-ID) and logs it as JSON.
func withTracing(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" || len(id) > 64 {
			id = rand.Text()
		}
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("X-Content-Type-Options", "nosniff") // security headers (fixes ZAP warnings)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		start := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("request", "trace_id", id, "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(start).Milliseconds())
	})
}

func (s *store) list(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tasks := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}
	writeJSON(w, http.StatusOK, tasks)
}

func (s *store) create(w http.ResponseWriter, r *http.Request) {
	var t Task
	if !readTask(w, r, &t) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastID++
	t.ID = strconv.Itoa(s.lastID)
	s.tasks[t.ID] = t
	writeJSON(w, http.StatusCreated, t)
}

// task serves GET, PATCH and DELETE for a single task.
func (s *store) task(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tasks[r.PathValue("id")]
	switch {
	case !ok:
		fail(w, http.StatusNotFound, "task not found")
	case r.Method == http.MethodDelete:
		delete(s.tasks, t.ID)
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPatch:
		if readTask(w, r, &t) {
			s.tasks[t.ID] = t
			writeJSON(w, http.StatusOK, t)
		}
	default:
		writeJSON(w, http.StatusOK, t)
	}
}

// readTask decodes a task from the body (max 1 MiB) and checks it has a title.
// The task ID is never taken from the body.
func readTask(w http.ResponseWriter, r *http.Request, t *Task) bool {
	id := t.ID
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(t)
	t.ID = id
	if err != nil || strings.TrimSpace(t.Title) == "" {
		fail(w, http.StatusBadRequest, "body must be JSON with a non-empty title")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// fail logs the error with the request's trace ID and returns it as JSON.
func fail(w http.ResponseWriter, code int, msg string) {
	slog.Warn("request failed", "trace_id", w.Header().Get("X-Request-ID"), "status", code, "error", msg)
	writeJSON(w, code, map[string]string{"error": msg})
}
