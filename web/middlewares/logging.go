package middlewares

import (
	"log"
	"net/http"
	"time"
)

func Logging() Middleware {
	return func(f http.HandlerFunc) http.HandlerFunc {
		return func (w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			defer func() {log.Println(r.URL.Path, r.Method, time.Since(start))}()
			
			f(w, r)
		}
	}
}

func LoggingStatic(w http.ResponseWriter, r *http.Request) StaticMiddleware {
	return func(f http.Handler) http.Handler {
		
		start := time.Now()
		defer func() {log.Println(r.URL.Path, r.Method, time.Since(start))}()
		
		return f
	}
}