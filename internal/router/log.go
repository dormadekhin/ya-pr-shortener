package router

import (
	"net/http"
	"shortener/internal/model"
	"time"
)

type loggingWriter struct {
	http.ResponseWriter
	requestLog model.RequestLog
}

func (r *loggingWriter) Write(b []byte) (int, error) {
	size, err := r.ResponseWriter.Write(b)
	r.requestLog.Size += size
	return size, err
}

func (r *loggingWriter) WriteHeader(statusCode int) {
	r.ResponseWriter.WriteHeader(statusCode)
	r.requestLog.Status = statusCode
}

func newRequestLog(r *http.Request) model.RequestLog {
	return model.RequestLog{
		Status: http.StatusOK,
		URI:    r.RequestURI,
		Method: r.Method,
	}
}

func withLogging(logger Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		logFn := func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			lw := loggingWriter{
				ResponseWriter: w,
				requestLog:     newRequestLog(r),
			}
			next.ServeHTTP(&lw, r)
			lw.requestLog.Duration = time.Since(start)
			logger.Log(lw.requestLog)
		}
		return http.HandlerFunc(logFn)
	}
}
