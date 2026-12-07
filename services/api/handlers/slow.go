package handlers

import (
	"math/rand/v2"
	"net/http"
	"time"
)

func Slow(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	ms := 100 + rand.IntN(1000)
	time.Sleep(time.Duration(ms * int(time.Millisecond)))
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{}`))
}
