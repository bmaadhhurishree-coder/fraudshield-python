package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGateway(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		upstreamStatus int
		upstreamBody string
		want int
	}{
		{"success", "{}", 200, `{"decision":"approve"}`, 200},
		{"validation", "{}", 400, `{"error":"missing field"}`, 400},
		{"invalid JSON", "{", 200, "{}", 400},
		{"oversize", strings.Repeat("x", maxBody+1), 200, "{}", 413},
		{"upstream failure", "{}", 500, "{}", 502},
		{"bad upstream JSON", "{}", 200, "bad", 502},
	} {
		t.Run(tc.name, func(t *testing.T) {
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/score" || r.Method != "POST" { t.Error("unexpected upstream request") }
				w.WriteHeader(tc.upstreamStatus)
				_, _ = w.Write([]byte(tc.upstreamBody))
			}))
			defer up.Close()
			g := gateway{client: &http.Client{Timeout: time.Second}, scoreURL: up.URL+"/score"}
			w := httptest.NewRecorder()
			g.routes().ServeHTTP(w, httptest.NewRequest("POST", "/v1/transactions", strings.NewReader(tc.body)))
			if w.Code != tc.want { t.Fatalf("got %d want %d", w.Code, tc.want) }
		})
	}
}

func TestTimeout(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
	}))
	defer up.Close()
	g := gateway{client: &http.Client{Timeout: 30*time.Millisecond}, scoreURL: up.URL}
	w := httptest.NewRecorder()
	g.routes().ServeHTTP(w, httptest.NewRequest("POST", "/v1/transactions", strings.NewReader("{}")))
	if w.Code != 504 { t.Fatalf("got %d want 504", w.Code) }
}
