package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func call(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestTaskLifecycle(t *testing.T) {
	h := newRouter()

	if got := call(h, "POST", "/tasks", `{"title":"  "}`).Code; got != http.StatusBadRequest {
		t.Fatalf("blank title: got %d, want 400", got)
	}
	if got := call(h, "POST", "/tasks", `not json`).Code; got != http.StatusBadRequest {
		t.Fatalf("invalid JSON: got %d, want 400", got)
	}

	rec := call(h, "POST", "/tasks", `{"title":"ship API"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: got %d: %s", rec.Code, rec.Body)
	}
	var task Task
	if err := json.Unmarshal(rec.Body.Bytes(), &task); err != nil || task.ID == "" {
		t.Fatalf("bad create response: %+v, %v", task, err)
	}

	if got := call(h, "GET", "/tasks/"+task.ID, "").Code; got != http.StatusOK {
		t.Fatalf("get: got %d", got)
	}
	rec = call(h, "PATCH", "/tasks/"+task.ID, `{"id":"999","title":"ship API","done":true}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"done":true`) {
		t.Fatalf("update: got %d: %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"id":"`+task.ID+`"`) {
		t.Fatalf("update must not change the ID: %s", rec.Body)
	}
	if got := call(h, "DELETE", "/tasks/"+task.ID, "").Code; got != http.StatusNoContent {
		t.Fatalf("delete: got %d", got)
	}
	if got := call(h, "GET", "/tasks/"+task.ID, "").Code; got != http.StatusNotFound {
		t.Fatalf("get deleted: got %d, want 404", got)
	}
}

func TestRequestIDIsReturned(t *testing.T) {
	h := newRouter()
	if call(h, "GET", "/healthz", "").Header().Get("X-Request-ID") == "" {
		t.Fatal("missing generated X-Request-ID")
	}
	req := httptest.NewRequest("GET", "/healthz", nil)
	req.Header.Set("X-Request-ID", "abc123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("X-Request-ID"); got != "abc123" {
		t.Fatalf("X-Request-ID not propagated: got %q", got)
	}
}

func TestMetricsEndpoint(t *testing.T) {
	h := newRouter()
	call(h, "GET", "/tasks", "")
	body := call(h, "GET", "/metrics", "").Body.String()
	for _, m := range []string{"http_requests_total", "http_request_duration_seconds_bucket"} {
		if !strings.Contains(body, m) {
			t.Errorf("metrics missing %q", m)
		}
	}
}
