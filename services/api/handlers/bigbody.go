package handlers

import (
	"bytes"
	"net/http"
)

var fakeBody = bytes.Repeat([]byte("@"), 1<<20)

func BigBody(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fakeBody))
}
