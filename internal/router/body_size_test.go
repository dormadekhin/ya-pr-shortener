package router

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRouter_BodySize(t *testing.T) {
	tests := []struct {
		name               string
		size               int64
		body               io.Reader
		resetContentLength bool
		nextHandler        func(http.ResponseWriter, *http.Request)
		response           string
		code               int
	}{
		{
			name: "correct body size",
			size: maxCreateBodySize,
			body: strings.NewReader("correct"),
			nextHandler: func(w http.ResponseWriter, _ *http.Request) {
				w.Write([]byte("correct"))
			},
			code:     http.StatusOK,
			response: "correct",
		},
		{
			name: "error content length greater limit",
			size: int64(len("greater") - 1),
			body: strings.NewReader("greater"),
			nextHandler: func(w http.ResponseWriter, _ *http.Request) {
				w.Write([]byte("greater"))
			},
			code:     http.StatusBadRequest,
			response: ErrBodySize.Error() + "\n",
		},
		{
			name: "content length equal limit",
			size: int64(len("equal")),
			body: strings.NewReader("equal"),
			nextHandler: func(w http.ResponseWriter, _ *http.Request) {
				w.Write([]byte("equal"))
			},
			code:     http.StatusOK,
			response: "equal",
		},
		{
			name: "error max bytes reader",
			size: int64(len("max bytes") - 1),
			body: strings.NewReader("max bytes"),
			nextHandler: func(w http.ResponseWriter, r *http.Request) {
				_, err := io.ReadAll(r.Body)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				w.Write([]byte("skip max bytes error"))
			},
			code:               http.StatusBadRequest,
			resetContentLength: true,
			response:           (&http.MaxBytesError{}).Error() + "\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", tt.body)
			if tt.resetContentLength {
				request.ContentLength = -1
			}
			w := httptest.NewRecorder()
			handler := limitBodySize(tt.size)(http.HandlerFunc(tt.nextHandler))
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
