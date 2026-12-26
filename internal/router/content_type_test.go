package router

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRouter_ContentType(t *testing.T) {
	tests := []struct {
		name        string
		allowedType string
		headers     map[string]string
		response    string
		code        int
	}{
		{
			name:        "correct content-type",
			allowedType: "application/json",
			headers: map[string]string{
				"Content-Type": "application/json",
			},
			response: "next",
			code:     http.StatusOK,
		},
		{
			name:        "wrong content-type",
			allowedType: "text/plain",
			headers: map[string]string{
				"Content-Type": "application/json",
			},
			response: "Only text/plain requests are allowed!\n",
			code:     http.StatusBadRequest,
		},
		{
			name:        "empty content-type",
			allowedType: "text/plain",
			response:    "Only text/plain requests are allowed!\n",
			code:        http.StatusBadRequest,
		},
		{
			name:        "uppercase content-type",
			allowedType: "text/plain",
			headers: map[string]string{
				"Content-Type": "TEXT/PLAIN",
			},
			response: "next",
			code:     http.StatusOK,
		},
		{
			name:        "content-type with charset",
			allowedType: "text/plain",
			headers: map[string]string{
				"Content-Type": "text/plain; charset=utf-8",
			},
			response: "next",
			code:     http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", nil)
			for k, v := range tt.headers {
				request.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("next"))
			})
			handler := allowContentType(tt.allowedType)(nextHandler)
			handler.ServeHTTP(w, request)
			result := w.Result()
			defer func() {
				err := result.Body.Close()
				assert.NoError(t, err)
			}()
			assert.Equal(t, tt.code, result.StatusCode)
			bodyBytes, err := io.ReadAll(result.Body)
			require.NoError(t, err)
			assert.Equal(t, tt.response, string(bodyBytes))
		})
	}
}
