package handlers

import "net/http"

// Fast is a fake endpoint that responds immediately, used as a latency
// baseline for the metrics dashboard.
// TODO: implement.
func Fast(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
