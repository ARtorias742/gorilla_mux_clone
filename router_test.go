package mux

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouterParamRoute(t *testing.T) {
	r := NewRouter()
	r.HandleFunc("GET", "/users/:id", func(w http.ResponseWriter, req *http.Request) {
		w.Write([]byte("user:" + Param(req, "id")))
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/users/42", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if rec.Body.String() != "user:42" {
		t.Fatalf("body = %q", rec.Body.String())
	}
	if rec.Header().Get("X-Request-Id") == "" {
		t.Fatal("missing X-Request-Id header")
	}
}

func TestRouterNotFound(t *testing.T) {
	r := NewRouter()
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}
