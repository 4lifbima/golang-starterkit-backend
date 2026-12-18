package routes

import (
	"log"
	"net/http"
	"time"

	"golang-starterkit-backend/internal/handlers"
)

const apiV1Prefix = "/api/v1"

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/{$}", allowGET(handlers.GetRoot))
	mux.HandleFunc(apiV1Prefix+"/docs", allowGET(handlers.GetDocs))
	mux.HandleFunc(apiV1Prefix+"/guides", allowGET(handlers.GetGuides))
	mux.HandleFunc(apiV1Prefix+"/http-methods", allowGET(handlers.GetHTTPMethods))
	mux.HandleFunc(apiV1Prefix+"/status-codes", allowGET(handlers.GetStatusCodes))
	mux.HandleFunc(apiV1Prefix+"/about", allowGET(handlers.GetAbout))
	mux.HandleFunc("/", handlers.NotFound)

	return loggingMiddleware(recoveryMiddleware(mux))
}

func allowGET(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			handlers.MethodNotAllowed(w, r)
			return
		}
		next(w, r)
	}
}

type statusResponseWriter struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
}

func (w *statusResponseWriter) WriteHeader(code int) {
	if w.wroteHeader {
		return
	}
	w.statusCode = code
	w.wroteHeader = true
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusResponseWriter) Write(data []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}

func (w *statusResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusResponseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(sw, r)

		log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.statusCode, time.Since(start))
	})
}

func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic tertangani pada %s %s: %v", r.Method, r.URL.Path, rec)
				if sw, ok := w.(*statusResponseWriter); !ok || !sw.wroteHeader {
					handlers.InternalServerError(w, r)
				}
			}
		}()

		next.ServeHTTP(w, r)
	})
}

