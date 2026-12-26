package router

import (
	"io"
	"net/http"
	"net/http/httptest"
	"shortener/internal/handler"
	"shortener/internal/model"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRouterHandler struct {
}

func (f *fakeRouterHandler) Create(w http.ResponseWriter, _ *http.Request) {
	w.Write([]byte("Create"))
}

func (f *fakeRouterHandler) CreateAPI(w http.ResponseWriter, _ *http.Request) {
	w.Write([]byte(`{method:"Create"}`))
}

func (f *fakeRouterHandler) Expand(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue(handler.ExpandPathParam)
	w.Write([]byte("Expand " + id))
}

func (f *fakeRouterHandler) Fallback(w http.ResponseWriter, _ *http.Request) {
	w.Write([]byte("Fallback"))
}

type fakeLogger struct {
}

func (f *fakeLogger) Log(_ model.RequestLog) {
}

func TestRouter(t *testing.T) {
	type send struct {
		method  string
		request string
		headers map[string]string
	}
	tests := []struct {
		name string
		send send
		want string
		code int
	}{
		{
			name: "POST root to Create text/plain",
			send: send{
				method:  http.MethodPost,
				request: "/",
				headers: map[string]string{
					"Content-Type": "text/plain",
				},
			},
			want: "Create",
			code: http.StatusCreated,
		},
		{
			name: "POST root to middleware application/json",
			send: send{
				method:  http.MethodPost,
				request: "/",
				headers: map[string]string{
					"Content-Type": "application/json",
				},
			},
			want: "Only text/plain requests are allowed!\n",
			code: http.StatusBadRequest,
		},
		{
			name: "GET root to Fallback",
			send: send{
				method:  http.MethodGet,
				request: "/",
			},
			want: "Fallback",
		},
		{
			name: "GET id to Expand",
			send: send{
				method:  http.MethodGet,
				request: "/Vhgt",
			},
			want: "Expand Vhgt",
		},
		{
			name: "POST id to Fallback",
			send: send{
				method:  http.MethodPost,
				request: "/Vhgt",
			},
			want: "Fallback",
		},
		{
			name: "GET nested path to Fallback",
			send: send{
				method:  http.MethodGet,
				request: "/a/b",
			},
			want: "Fallback",
		},
		{
			name: "POST nested path to Fallback",
			send: send{
				method:  http.MethodPost,
				request: "/a/b",
			},
			want: "Fallback",
		},
		{
			name: "DELETE nested path to Fallback",
			send: send{
				method:  http.MethodDelete,
				request: "/a/b",
			},
			want: "Fallback",
		},
		{
			name: "DELETE root to Fallback",
			send: send{
				method:  http.MethodDelete,
				request: "/",
			},
			want: "Fallback",
		},
		{
			name: "POST To CreateAPI",
			send: send{
				method:  http.MethodPost,
				request: "/api/shorten",
				headers: map[string]string{
					"Content-Type": "application/json",
				},
			},
			want: `{method:"Create"}`,
		},
		{
			name: "POST to CreateAPI middleware text/plain",
			send: send{
				method:  http.MethodPost,
				request: "/api/shorten",
				headers: map[string]string{
					"Content-Type": "text/plain",
				},
			},
			want: "Only application/json requests are allowed!\n",
			code: http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDispatcher(&fakeRouterHandler{})
			d.MountHandlers(&fakeLogger{})
			request := httptest.NewRequest(tt.send.method, tt.send.request, nil)
			for k, v := range tt.send.headers {
				request.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			d.Mux.ServeHTTP(w, request)
			result := w.Result()
			defer func() {
				err := result.Body.Close()
				assert.NoError(t, err)
			}()
			bodyBytes, err := io.ReadAll(result.Body)
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(bodyBytes))
		})
	}
}
