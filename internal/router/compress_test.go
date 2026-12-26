package router

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithCompress_Response(t *testing.T) {
	tests := []struct {
		name           string
		acceptEncoding string
		body           string
		contentType    string
		wantGzip       bool
	}{
		{
			name:           "json gzip",
			acceptEncoding: "gzip",
			contentType:    "application/json",
			body:           `{"result":"ok"}`,
			wantGzip:       true,
		},
		{
			name:        "json no gzip",
			contentType: "application/json",
			body:        `{"result":"ok"}`,
		},
		{
			name:           "text/html gzip",
			acceptEncoding: "gzip",
			contentType:    "text/html",
			body:           `<html><body><p>text</p></body></html>`,
			wantGzip:       true,
		},
		{
			name:        "text/html no gzip",
			contentType: "text/html",
			body:        `<html><body><p>text</p></body></html>`,
		},
		{
			name:           "text/plain",
			acceptEncoding: "gzip",
			contentType:    "text/plain",
			body:           `sample text`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tt.contentType)
				w.Write([]byte(tt.body))
			})

			request := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.acceptEncoding != "" {
				request.Header.Set("Accept-Encoding", tt.acceptEncoding)
			}
			w := httptest.NewRecorder()
			handler := withGzip(next)
			handler.ServeHTTP(w, request)
			result := w.Result()
			defer result.Body.Close()
			if tt.wantGzip {
				assert.Equal(t, "gzip", result.Header.Get("Content-Encoding"))
				gr, err := gzip.NewReader(result.Body)
				require.NoError(t, err)
				defer gr.Close()
				bodyBytes, err := io.ReadAll(gr)
				require.NoError(t, err)
				assert.Equal(t, tt.body, string(bodyBytes))
			} else {
				assert.Empty(t, result.Header.Get("Content-Encoding"))
				bodyBytes, err := io.ReadAll(result.Body)
				require.NoError(t, err)
				assert.Equal(t, tt.body, string(bodyBytes))
			}
		})
	}
}

func TestWithCompress_Request(t *testing.T) {
	t.Run("gzip body is decompressed", func(t *testing.T) {
		buf := &bytes.Buffer{}
		gw := gzip.NewWriter(buf)
		_, _ = gw.Write([]byte(`text for compress`))
		gw.Close()
		request := httptest.NewRequest(http.MethodGet, "/", buf)
		request.Header.Set("Content-Encoding", "gzip")
		var nextProcessed bool
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextProcessed = true
			bodyBytes, err := io.ReadAll(r.Body)
			assert.NoError(t, err)
			assert.Equal(t, `text for compress`, string(bodyBytes))
		})
		handler := withGzip(next)
		handler.ServeHTTP(httptest.NewRecorder(), request)
		assert.True(t, nextProcessed)
	})

	t.Run("invalid gzip body", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/", strings.NewReader("text without compress"))
		request.Header.Set("Content-Encoding", "gzip")
		var nextProcessed bool
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextProcessed = true
		})
		w := httptest.NewRecorder()
		handler := withGzip(next)
		handler.ServeHTTP(w, request)
		result := w.Result()
		defer result.Body.Close()
		assert.False(t, nextProcessed)
		assert.Equal(t, http.StatusBadRequest, result.StatusCode)
	})
}
