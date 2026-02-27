# mproxy

Lightweight HTTP forward proxy with API key authentication. Supports HTTP and HTTPS (CONNECT tunneling).

## Build

```bash
make build          # current platform
make build-linux    # cross-compile for linux/amd64
```

## Config

```yaml
listen_http: ":8080"
api_keys:
  - "my-secret"
log_level: "info"
```

All fields can be overridden with env vars: `MPROXY_LISTEN_HTTP`, `MPROXY_LISTEN_HTTPS`, `MPROXY_API_KEYS`, `MPROXY_LOG_LEVEL`, `MPROXY_TLS_DOMAIN`, `MPROXY_TLS_EMAIL`, `MPROXY_TLS_CACHE_DIR`.

## Usage

```bash
./mproxy -config config.yaml
```

Client:

```bash
curl --proxy http://x:my-secret@localhost:8080 http://example.com
curl --proxy http://x:my-secret@localhost:8080 https://example.com
```

Auth is optional. If `api_keys` is configured, the password in the proxy URL must match one of them (username is ignored). If `api_keys` is empty or omitted, the proxy runs without authentication.

## TLS (Let's Encrypt)

To accept HTTPS connections from clients, add TLS config:

```yaml
listen_http: ":80"
listen_https: ":443"
tls:
  domain: "proxy.example.com"
  email: "admin@example.com"
  cache_dir: "certs"
```

When enabled, the HTTP port handles ACME challenges only. All proxy traffic goes through HTTPS:

```bash
curl --proxy https://x:my-secret@proxy.example.com:443 https://example.com
```
