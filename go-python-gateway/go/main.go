package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const maxBody = 16 << 10

type gateway struct {
	client *http.Client
	scoreURL string
}

func reply(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func fail(w http.ResponseWriter, status int, message string) {
	reply(w, status, map[string]string{"error": message})
}

func (g gateway) score(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			fail(w, 413, "request too large")
		} else {
			fail(w, 400, "invalid request body")
		}
		return
	}
	if !json.Valid(body) {
		fail(w, 400, "invalid JSON")
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, g.scoreURL, bytes.NewReader(body))
	if err != nil {
		fail(w, 502, "scorer configuration error")
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.client.Do(req)
	if err != nil {
		var timeout interface{ Timeout() bool }
		if errors.As(err, &timeout) && timeout.Timeout() {
			fail(w, 504, "scorer timed out")
		} else {
			fail(w, 502, "scorer unavailable")
		}
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 && resp.StatusCode != 400 {
		fail(w, 502, "unexpected scorer response")
		return
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil || len(data) > maxBody || !json.Valid(data) {
		fail(w, 502, "invalid scorer response")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(data)
}

func (g gateway) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/transactions", g.score)
	return mux
}

func main() {
	scorer := os.Getenv("SCORER_URL")
	if scorer == "" { scorer = "http://127.0.0.1:8000" }
	addr := os.Getenv("GATEWAY_ADDR")
	if addr == "" { addr = "127.0.0.1:8080" }
	g := gateway{client: &http.Client{Timeout: 2*time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }},
		scoreURL: strings.TrimRight(scorer, "/")+"/score"}
	srv := &http.Server{Addr: addr, Handler: g.routes(), ReadHeaderTimeout: 3*time.Second,
		ReadTimeout: 5*time.Second, WriteTimeout: 5*time.Second, IdleTimeout: 30*time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		deadline, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(deadline)
	}()
	log.Printf("gateway listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) { log.Fatal(err) }
	<-shutdownDone
}
