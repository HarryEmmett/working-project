package handlers

import "net/http"

// Health reports whether the service is up (and later, whether its
// dependencies are reachable).
// TODO: implement.
func Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
