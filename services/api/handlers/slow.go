package handlers

import "net/http"

// Slow is a fake endpoint with an artificial delay, used to produce visible
// p95/p99 separation on the metrics dashboard.
// TODO: implement.
func Slow(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
