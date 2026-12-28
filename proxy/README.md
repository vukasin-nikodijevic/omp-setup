**Build & run:**

```bash
go build -o proxy main.go
./proxy
```

**Test — target comes from `curl`:**

```bash
curl -x http://localhost:9090 https://www.google.com
curl -x http://localhost:9090 https://httpbin.org/get
curl -x http://localhost:9090 https://example.com
```

**`proxy.log`:**

```
[2026-12-28T10:30:01+00:00] 192.168.1.42 GET https://www.google.com/
---
[2026-12-28T10:30:05+00:00] 192.168.1.42 GET https://httpbin.org/get
---
[2026-12-28T10:30:09+00:00] 192.168.1.42 GET https://example.com/
---
```

**Key difference from before:**

|              | Reverse proxy                     | Forward proxy (this)                                 |
| ------------ | --------------------------------- | ---------------------------------------------------- |
| Target       | Hardcoded                         | From `r.URL` (client decides)                        |
| `curl` usage | `curl http://localhost:9090/path` | `curl -x http://localhost:9090 https://any-site.com` |
| Like         | nginx `proxy_pass`                | SOCKS / HTTP forward proxy                           |
