package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func post(h http.Handler, token, body string) int {
	req := httptest.NewRequest(http.MethodPost, "/api/report", strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestReport(t *testing.T) {
	s := New("secret", time.Minute)
	h := s.Handler()

	if got := post(h, "", `{"hostname":"a"}`); got != http.StatusUnauthorized {
		t.Fatalf("no token: got %d", got)
	}
	if got := post(h, "wrong", `{"hostname":"a"}`); got != http.StatusUnauthorized {
		t.Fatalf("wrong token: got %d", got)
	}
	if got := post(h, "secret", `not json`); got != http.StatusBadRequest {
		t.Fatalf("bad json: got %d", got)
	}
	if got := post(h, "secret", `{"hostname":"a"}`); got != http.StatusNoContent {
		t.Fatalf("good report: got %d", got)
	}
	if v := s.views(); len(v) != 1 || !v[0].Up {
		t.Fatalf("unexpected views: %+v", v)
	}
}

func TestHostGoesDown(t *testing.T) {
	s := New("secret", 10*time.Millisecond)
	post(s.Handler(), "secret", `{"hostname":"a"}`)
	time.Sleep(30 * time.Millisecond)
	if v := s.views(); v[0].Up {
		t.Fatal("host should be down after missing heartbeats")
	}
}
