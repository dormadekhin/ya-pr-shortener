package router

import (
	"net/http"
	"net/http/httptest"
	"shortener/internal/model"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type sliceLogger struct {
	logs []model.RequestLog
}

func (f *sliceLogger) Log(l model.RequestLog) {
	f.logs = append(f.logs, l)
}

func (f *sliceLogger) get() model.RequestLog {
	return f.logs[len(f.logs)-1]
}

func TestRouter_Log(t *testing.T) {
	tests := []struct {
		name        string
		uri         string
		method      string
		nextHandler func(http.ResponseWriter, *http.Request)
		want        model.RequestLog
	}{
		{
			name:   "default status code",
			uri:    "/hello",
			method: http.MethodGet,
			nextHandler: func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("hello"))
			},
			want: model.RequestLog{
				Status: http.StatusOK,
				Size:   len("hello"),
				URI:    "/hello",
				Method: http.MethodGet,
			},
		},
		{
			name:   "non default status code",
			uri:    "/create",
			method: http.MethodPost,
			nextHandler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusCreated)
			},
			want: model.RequestLog{
				Status: http.StatusCreated,
				URI:    "/create",
				Method: http.MethodPost,
			},
		},
		{
			name:   "empty handler",
			uri:    "/expand",
			method: http.MethodPost,
			nextHandler: func(w http.ResponseWriter, r *http.Request) {
			},
			want: model.RequestLog{
				Status: http.StatusOK,
				URI:    "/expand",
				Method: http.MethodPost,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lg := &sliceLogger{}
			request := httptest.NewRequest(tt.method, tt.uri, nil)
			w := httptest.NewRecorder()
			nextHandler := http.HandlerFunc(tt.nextHandler)
			handler := withLogging(lg)(nextHandler)
			handler.ServeHTTP(w, request)
			require.Len(t, lg.logs, 1)
			testLog := lg.get()
			assert.Greater(t, testLog.Duration, time.Duration(0))
			testLog.Duration = 0
			assert.Equal(t, tt.want, testLog)
		})
	}
}
