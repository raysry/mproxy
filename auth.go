package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
)

type authError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func proxyAuthMiddleware(validKeys map[string]struct{}, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Proxy-Authorization")
		if auth == "" {
			w.Header().Set("Proxy-Authenticate", `Basic realm="mproxy"`)
			writeAuthError(w, http.StatusProxyAuthRequired, "proxy_auth_required", "missing Proxy-Authorization header")
			return
		}

		encoded, ok := strings.CutPrefix(auth, "Basic ")
		if !ok {
			w.Header().Set("Proxy-Authenticate", `Basic realm="mproxy"`)
			writeAuthError(w, http.StatusProxyAuthRequired, "proxy_auth_required", "invalid Proxy-Authorization format")
			return
		}

		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			w.Header().Set("Proxy-Authenticate", `Basic realm="mproxy"`)
			writeAuthError(w, http.StatusProxyAuthRequired, "proxy_auth_required", "invalid base64 in Proxy-Authorization")
			return
		}

		// Format is username:password — we only check the password against api_keys
		_, password, _ := strings.Cut(string(decoded), ":")
		if _, valid := validKeys[password]; !valid {
			w.Header().Set("Proxy-Authenticate", `Basic realm="mproxy"`)
			writeAuthError(w, http.StatusProxyAuthRequired, "proxy_auth_required", "invalid proxy credentials")
			return
		}

		r.Header.Del("Proxy-Authorization")
		next.ServeHTTP(w, r)
	})
}

func writeAuthError(w http.ResponseWriter, status int, errCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(authError{Error: errCode, Message: message})
}
