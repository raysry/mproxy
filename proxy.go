package main

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"
)

func newForwardProxy() http.Handler {
	transport := &http.Transport{
		DialContext:            (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodConnect {
			handleConnect(w, r)
		} else {
			handleHTTPForward(w, r, transport)
		}
	})
}

func handleConnect(w http.ResponseWriter, r *http.Request) {
	targetConn, err := net.DialTimeout("tcp", r.Host, 10*time.Second)
	if err != nil {
		slog.Error("CONNECT dial failed", "host", r.Host, "error", err)
		http.Error(w, "bad gateway", http.StatusBadGateway)
		return
	}

	hj, ok := w.(http.Hijacker)
	if !ok {
		targetConn.Close()
		http.Error(w, "hijack not supported", http.StatusInternalServerError)
		return
	}

	clientConn, buf, err := hj.Hijack()
	if err != nil {
		targetConn.Close()
		slog.Error("hijack failed", "error", err)
		return
	}

	clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	// Set a max lifetime for the tunnel to prevent resource exhaustion
	deadline := time.Now().Add(10 * time.Minute)
	clientConn.SetDeadline(deadline)
	targetConn.SetDeadline(deadline)

	go func() {
		defer targetConn.Close()
		defer clientConn.Close()
		if _, err := io.Copy(targetConn, buf); err != nil {
			slog.Debug("tunnel client->target closed", "host", r.Host, "error", err)
		}
	}()
	go func() {
		defer clientConn.Close()
		defer targetConn.Close()
		if _, err := io.Copy(clientConn, targetConn); err != nil {
			slog.Debug("tunnel target->client closed", "host", r.Host, "error", err)
		}
	}()
}

func handleHTTPForward(w http.ResponseWriter, r *http.Request, transport *http.Transport) {
	if !r.URL.IsAbs() {
		http.Error(w, "non-absolute request URI", http.StatusBadRequest)
		return
	}

	outReq, err := http.NewRequestWithContext(r.Context(), r.Method, r.URL.String(), r.Body)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	outReq.Header = r.Header.Clone()
	// Remove hop-by-hop headers
	for _, h := range []string{
		"Connection", "Proxy-Authorization", "Proxy-Connection",
		"Keep-Alive", "TE", "Trailer", "Upgrade",
	} {
		outReq.Header.Del(h)
	}

	resp, err := transport.RoundTrip(outReq)
	if err != nil {
		slog.Error("forward request failed", "url", r.URL.String(), "error", err)
		http.Error(w, "bad gateway", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	if _, err := io.Copy(w, resp.Body); err != nil {
		slog.Debug("response copy failed", "url", r.URL.String(), "error", err)
	}
}
