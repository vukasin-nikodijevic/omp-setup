package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

func main() {
	logFile, err := os.OpenFile("proxy.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Resolve client IP
		ip := r.RemoteAddr
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			ip = strings.Split(xff, ",")[0]
		}
		ip = strings.Split(ip, ":")[0]

		// Log every request
		fmt.Fprintf(logFile, "[%s] %s %s %s\n",
			time.Now().Format(time.RFC3339), ip, r.Method, r.URL.String())
		fmt.Fprintln(logFile, "---")

		// Handle CONNECT (HTTPS tunnel)
		if r.Method == http.MethodConnect {
			handleConnect(w, r)
			return
		}

		// Reject non-GET (plaintext HTTP only)
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		// Strip body
		r.Body = http.NoBody
		r.ContentLength = 0

		// Forward plaintext HTTP
		target, err := url.Parse(r.URL.String())
		if err != nil {
			http.Error(w, "Bad URL", http.StatusBadRequest)
			return
		}
		proxy := httputil.NewSingleHostReverseProxy(target)
		proxy.ErrorHandler = func(w http.ResponseWriter, req *http.Request, err error) {
			http.Error(w, "Proxy error: "+err.Error(), http.StatusBadGateway)
		}
		proxy.ServeHTTP(w, r)
	})

	log.Println("Forward proxy listening on :9090")
	log.Fatal(http.ListenAndServe(":9090", handler))
}

func handleConnect(w http.ResponseWriter, r *http.Request) {
	// Dial the target
	targetConn, err := net.Dial("tcp", r.Host)
	if err != nil {
		http.Error(w, "Connect failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer targetConn.Close()

	// Hijack the client connection
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}
	clientConn, _, err := hj.Hijack()
	if err != nil {
		return
	}
	defer clientConn.Close()

	// Tell client the tunnel is open
	clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	// Bidirectional copy
	done := make(chan struct{})
	go func() {
		io.Copy(targetConn, clientConn)
		close(done)
	}()
	io.Copy(clientConn, targetConn)
	<-done
}   
