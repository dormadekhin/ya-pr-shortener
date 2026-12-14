package router

import (
	"fmt"
	"net/http"
	"strings"
)

func allowContentType(contentType string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		allowFn := func(w http.ResponseWriter, r *http.Request) {
			s, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";")
			s = strings.ToLower(strings.TrimSpace(s))
			if s == strings.ToLower(strings.TrimSpace(contentType)) {
				next.ServeHTTP(w, r)
				return
			}
			http.Error(w, fmt.Sprintf("Only %s requests are allowed!", contentType), http.StatusBadRequest)
		}
		return http.HandlerFunc(allowFn)
	}
}
