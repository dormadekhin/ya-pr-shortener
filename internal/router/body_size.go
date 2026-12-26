package router

import (
	"errors"
	"net/http"
)

var ErrBodySize = errors.New("body size too large")

func limitBodySize(size int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		maxBodyFn := func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength > size {
				http.Error(w, ErrBodySize.Error(), http.StatusBadRequest)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, size)
			next.ServeHTTP(w, r)
		}
		return http.HandlerFunc(maxBodyFn)
	}
}
