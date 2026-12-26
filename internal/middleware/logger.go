// package middleware

// import (
// 	"bufio"
// 	"log"
// 	"net"
// 	"net/http"
// 	"time"
// )

// type responseWriter struct {
// 	http.ResponseWriter
// 	statusCode int
// }

// func (rw *responseWriter) WriteHeader(code int) {
// 	rw.statusCode = code
// 	rw.ResponseWriter.WriteHeader(code)
// }

// // WebSocket upgrade (Hijack) সাপোর্ট করার জন্য
// func (rw *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
// 	hj, ok := rw.ResponseWriter.(http.Hijacker)
// 	if !ok {
// 		return nil, nil, http.ErrNotSupported
// 	}
// 	return hj.Hijack()
// }

// // Go-এর আধুনিক ResponseController / standard library এর জন্য
// func (rw *responseWriter) Unwrap() http.ResponseWriter {
// 	return rw.ResponseWriter
// }

// func Logger(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		start := time.Now()

// 		wrapped := &responseWriter{
// 			ResponseWriter: w,
// 			statusCode:     http.StatusOK,
// 		}

// 		// আসল রাউট/হ্যান্ডলার চালানো
// 		next.ServeHTTP(wrapped, r)

// 		// কত সময় লাগল তা হিসাব করে লগ করা
// 		duration := time.Since(start)
// 		log.Printf("%s %s | Status: %d | Time: %v", r.Method, r.URL.Path, wrapped.statusCode, duration)
// 	})
// }

package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// আসল রাউট/হ্যান্ডলার চালানো (WebSocket Hijack-ও সরাসরি কাজ করবে)
		c.Next()

		duration := time.Since(start)
		status := c.Writer.Status()

		log.Printf("%s %s | Status: %d | Time: %v",
			c.Request.Method,
			c.Request.URL.Path,
			status,
			duration,
		)
	}
}
