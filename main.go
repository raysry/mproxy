package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/crypto/acme/autocert"
)

var version = "dev"

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := LoadConfig(*configPath)
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	setupLogging(cfg.LogLevel)
	slog.Info("mproxy starting", "version", version)

	var handler http.Handler
	proxy := newForwardProxy()
	validKeys := cfg.APIKeySet()
	if len(validKeys) > 0 {
		handler = loggingMiddleware(proxyAuthMiddleware(validKeys, proxy))
	} else {
		slog.Warn("no api_keys configured, running without authentication")
		handler = loggingMiddleware(proxy)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var servers []*http.Server

	if cfg.TLSEnabled() {
		manager := &autocert.Manager{
			Prompt:     autocert.AcceptTOS,
			HostPolicy: autocert.HostWhitelist(cfg.TLS.Domain),
			Cache:      autocert.DirCache(cfg.TLS.CacheDir),
			Email:      cfg.TLS.Email,
		}

		// HTTP: ACME challenges only
		httpSrv := &http.Server{
			Addr:              cfg.ListenHTTP,
			Handler:           manager.HTTPHandler(nil),
			ReadHeaderTimeout: 10 * time.Second,
			IdleTimeout:       120 * time.Second,
		}
		servers = append(servers, httpSrv)
		go func() {
			slog.Info("starting HTTP server (ACME only)", "addr", httpSrv.Addr)
			if err := httpSrv.ListenAndServe(); err != http.ErrServerClosed {
				slog.Error("HTTP server error", "error", err)
			}
		}()

		// HTTPS: proxy handler
		tlsSrv := &http.Server{
			Addr:              cfg.ListenHTTPS,
			Handler:           handler,
			TLSConfig:         &tls.Config{GetCertificate: manager.GetCertificate},
			ReadHeaderTimeout: 10 * time.Second,
			IdleTimeout:       120 * time.Second,
		}
		servers = append(servers, tlsSrv)
		go func() {
			slog.Info("starting HTTPS server", "addr", tlsSrv.Addr, "domain", cfg.TLS.Domain)
			if err := tlsSrv.ListenAndServeTLS("", ""); err != http.ErrServerClosed {
				slog.Error("HTTPS server error", "error", err)
			}
		}()
	} else {
		srv := &http.Server{
			Addr:              cfg.ListenHTTP,
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
			IdleTimeout:       120 * time.Second,
		}
		servers = append(servers, srv)
		go func() {
			slog.Info("starting server", "addr", srv.Addr)
			if err := srv.ListenAndServe(); err != http.ErrServerClosed {
				slog.Error("server error", "error", err)
			}
		}()
	}

	<-ctx.Done()
	slog.Info("shutting down")
	for _, srv := range servers {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("shutdown error", "error", err)
		}
		cancel()
	}
	slog.Info("shutdown complete")
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r)
		target := r.URL.Path
		if r.Method == http.MethodConnect {
			target = r.Host
		}
		slog.Info("request",
			"method", r.Method,
			"target", target,
			"status", rw.status,
			"duration", time.Since(start),
			"remote", r.RemoteAddr,
		)
	})
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Unwrap() http.ResponseWriter {
	return rw.ResponseWriter
}

func (rw *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hj, ok := rw.ResponseWriter.(http.Hijacker); ok {
		return hj.Hijack()
	}
	return nil, nil, fmt.Errorf("underlying ResponseWriter does not support hijacking")
}

func setupLogging(level string) {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lvl})))
}
