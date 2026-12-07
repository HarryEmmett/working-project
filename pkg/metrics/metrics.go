package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var httpRequests = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "http_requests_total",
	Help: "total requests tracked.",
}, []string{"method", "route", "status"})

var inflightRequests = promauto.NewGauge(prometheus.GaugeOpts{
	Name: "http_requests_in_flight",
	Help: "total inflight requests tracked.",
})

var requestDurationHist = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name:    "http_request_duration_seconds",
	Buckets: prometheus.DefBuckets,
	Help:    "request duration histogram",
}, []string{"method", "route", "status"})

var responseSizeHist = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name:    "http_response_size_bytes",
	Buckets: prometheus.ExponentialBuckets(100, 10, 6),
	Help:    "response size histogram",
}, []string{"method", "route"})

var requestSizeHist = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name:    "http_request_size_bytes",
	Buckets: prometheus.ExponentialBuckets(100, 10, 6),
	Help:    "request size histogram",
}, []string{"method", "route"})

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inflightRequests.Inc()
		defer inflightRequests.Dec()

		startTime := time.Now()

		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)

		method := r.Method
		route := chi.RouteContext(r.Context()).RoutePattern()
		status := strconv.Itoa(ww.Status())
		responseSize := float64(ww.BytesWritten())
		requestSize := float64(r.ContentLength)
		duration := time.Since(startTime)

		requestDurationHist.WithLabelValues(method, route, status).Observe(duration.Seconds())
		responseSizeHist.WithLabelValues(method, route).Observe(responseSize)
		if requestSize != -1 {
			requestSizeHist.WithLabelValues(method, route).Observe(requestSize)
		}
		httpRequests.WithLabelValues(method, route, status).Inc()
	})
}

func Handler() http.Handler {
	return promhttp.Handler()
}
