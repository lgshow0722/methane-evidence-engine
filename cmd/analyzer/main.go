// Command analyzer serves read-only energy analysis built on Kepler metrics in Prometheus.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"carbon-aware-kubernetes/internal/energy"
	"carbon-aware-kubernetes/internal/prom"
)

func main() {
	listen := flag.String("listen", ":8080", "HTTP listen address")
	promURL := flag.String("prometheus-url", "http://localhost:9090", "Prometheus base URL")
	flag.Parse()

	client := prom.New(*promURL)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /api/v1/energy/namespaces", func(w http.ResponseWriter, r *http.Request) {
		window := r.URL.Query().Get("window")
		if window == "" {
			window = "1h"
		}
		result, err := energy.ByNamespace(r.Context(), client, window)
		if errors.Is(err, energy.ErrInvalidWindow) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err != nil {
			slog.Error("energy by namespace", "err", err)
			http.Error(w, "prometheus query failed", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"window": window, "namespaces": result})
	})

	srv := &http.Server{Addr: *listen, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()

	slog.Info("analyzer listening", "addr", *listen, "prometheus", *promURL)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}
