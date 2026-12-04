package handlers

import "net/http"

// BigBody is a fake endpoint that returns a large response body, used to
// exercise the response-size histogram on the metrics dashboard.
// TODO: implement.
func BigBody(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
