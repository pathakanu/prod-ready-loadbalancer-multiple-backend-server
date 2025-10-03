package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"
	"github.com/pathakanu/multi-backend-balancer/server"
)

// reverseProxyBackend implements Backend using ReverseProxy
type reverseProxyBackend struct {
	url   *url.URL
	proxy *httputil.ReverseProxy
	alive bool
	mu    sync.RWMutex
}

func newReverseProxyBackend(rawurl string) *reverseProxyBackend {
	u, err := url.Parse(rawurl)
	if err != nil {
		panic(err)
	}
	return &reverseProxyBackend{
		url:   u,
		proxy: createProxy(u),
		alive: true, // assume alive initially
	}
}

func (b *reverseProxyBackend) Address() string {
	return b.url.String()
}

func (b *reverseProxyBackend) IsAlive() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.alive
}

func (b *reverseProxyBackend) SetAlive(alive bool) {
	b.mu.Lock()
	b.alive = alive
	b.mu.Unlock()
}

func (b *reverseProxyBackend) Serve(w http.ResponseWriter, r *http.Request) {
	b.proxy.ServeHTTP(w, r)
}

// LoadBalancer holds state for round-robin and backends
type LoadBalancer struct {
	backends        []server.Backend
	mu              sync.Mutex
	roundRobinCount int
}

// getNextBackend picks next alive backend
func (lb *LoadBalancer) getNextBackend() server.Backend {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	n := len(lb.backends)
	for i := 0; i < n; i++ {
		b := lb.backends[lb.roundRobinCount%n]
		lb.roundRobinCount++
		if b.IsAlive() {
			return b
		}
	}
	return nil // all dead
}

func (lb *LoadBalancer) ServeProxy(w http.ResponseWriter, r *http.Request) {
	b := lb.getNextBackend()
	if b == nil {
		http.Error(w, "No backend available", http.StatusServiceUnavailable)
		return
	}
	fmt.Printf("Forwarding request to %s\n", b.Address())
	b.Serve(w, r)
}

// createProxy constructs a ReverseProxy for a backend
func createProxy(target *url.URL) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.URL.Path = singleJoiningSlash(target.Path, req.URL.Path)
			req.Host = target.Host
			req.Header.Set("X-Forwarded-By", "Go-LoadBalancer")
		},
		ModifyResponse: func(resp *http.Response) error {
			resp.Header.Set("X-LoadBalancer", "Go-RoundRobin")
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			log.Println("Backend error:", err)
			http.Error(w, "Backend service unavailable", http.StatusBadGateway)
		},
	}
}

// singleJoiningSlash ensures paths join correctly
func singleJoiningSlash(a, b string) string {
	aslash := strings.HasSuffix(a, "/")
	bslash := strings.HasPrefix(b, "/")
	switch {
	case aslash && bslash:
		return a + b[1:]
	case !aslash && !bslash:
		return a + "/" + b
	default:
		return a + b
	}
}

// healthCheck periodically checks backend health
func (lb *LoadBalancer) healthCheck(interval time.Duration) {
	for {
		time.Sleep(interval)
		for _, b := range lb.backends {
			url := b.(*reverseProxyBackend).url
			resp, err := http.Get(url.String())
			if err != nil || resp.StatusCode >= 500 {
				b.(*reverseProxyBackend).SetAlive(false)
			} else {
				b.(*reverseProxyBackend).SetAlive(true)
			}
			if resp != nil {
				resp.Body.Close()
			}
		}
	}
}

func main() {
	targets := []string{
		"https://www.facebook.com",
		"https://www.bing.com",
	}

	var backends []server.Backend
	for _, t := range targets {
		backends = append(backends, newReverseProxyBackend(t))
	}

	lb := &LoadBalancer{backends: backends}

	// start health checks in background
	go lb.healthCheck(10 * time.Second)

	// handle all incoming requests
	http.HandleFunc("/", lb.ServeProxy)

	fmt.Println("Load balancer running on :8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}
