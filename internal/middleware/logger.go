package middleware

import (
	"log"
	"net/http"
	"time"
)


type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		
		wrapped := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// আসল রাউট/হ্যান্ডলার চালানো
		next.ServeHTTP(wrapped, r)

		// কত সময় লাগল তা হিসাব করে লগ করা
		duration := time.Since(start)
		log.Printf("%s %s | Status: %d | Time: %v", r.Method, r.URL.Path, wrapped.statusCode, duration)
	})
}