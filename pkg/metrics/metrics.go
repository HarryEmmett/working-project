package metrics

import "net/http"

// Middleware wraps an http.Handler and records request duration, request
// size, response size, status code, and in-flight requests, labeled by
// method and route pattern (not raw path).
// TODO: implement using prometheus/client_golang.
func Middleware(next http.Handler) http.Handler {
	return next
}

// Handler returns the /metrics endpoint for Prometheus to scrape.
// TODO: implement (promhttp.Handler()).
func Handler() http.Handler {
	return nil
}
