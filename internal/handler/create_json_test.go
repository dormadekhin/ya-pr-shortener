package handler

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"shortener/internal/service"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandler_CreateJson(t *testing.T) {
	type fields struct {
		code string
		err  error
	}

	type want struct {
		contentType string
		statusCode  int
		result      string
	}

	tests := []struct {
		name   string
		fields fields
		body   io.Reader
		want   want
	}{
		{
			name: "success",
			fields: fields{
				code: "vhbs1dFn",
			},
			body: strings.NewReader(`{"url":"https://practicum.yandex.ru"}`),
			want: want{
				contentType: "application/json",
				statusCode:  http.StatusCreated,
				result:      `{"result":"http://localhost:8080/vhbs1dFn"}`,
			},
		},
		{
			name: "error empty url",
			body: strings.NewReader(`{"url":""}`),
			want: want{
				contentType: "text/plain",
				statusCode:  http.StatusBadRequest,
				result:      errEmptyURL.Error() + "\n",
			},
		},
		{
			name: "error internal error",
			fields: fields{
				err: errors.New("service error"),
			},
			body: strings.NewReader(`{"url":"https://practicum.yandex.ru"}`),
			want: want{
				contentType: "text/plain",
				statusCode:  http.StatusBadRequest,
				result:      "internal error\n",
			},
		},
		{
			name: "error invalid URL",
			fields: fields{
				err: service.ErrInvalidURL,
			},
			body: strings.NewReader(`{"url":"practicumyandex-ru"}`),
			want: want{
				contentType: "text/plain",
				statusCode:  http.StatusBadRequest,
				result:      service.ErrInvalidURL.Error() + "\n",
			},
		},
		{
			name: "error unmarshal body JSON",
			body: strings.NewReader(`{"url":"practicumyandex-ru}`),
			want: want{
				contentType: "text/plain",
				statusCode:  http.StatusBadRequest,
				result:      errReadBody.Error() + "\n",
			},
		},
		{
			name: "error marshal response JSON",
			fields: fields{
				code: "Xbgh\xff",
			},
			body: strings.NewReader(`{"url":"https://practicum.yandex.ru"}`),
			want: want{
				contentType: "text/plain",
				statusCode:  http.StatusBadRequest,
				result:      "internal error\n",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(&stubCreateShortener{code: tt.fields.code, err: tt.fields.err}, testBaseURL)
			request := httptest.NewRequest(http.MethodPost, "/api/shorten", tt.body)
			w := httptest.NewRecorder()
			handler.CreateAPI(w, request)
			result := w.Result()
			defer func() {
				err := result.Body.Close()
				assert.NoError(t, err)
			}()
			assert.Equal(t, tt.want.statusCode, result.StatusCode)
			contentType, _, err := mime.ParseMediaType(result.Header.Get("Content-Type"))
			require.NoError(t, err)
			assert.Equal(t, tt.want.contentType, contentType)
			bodyBytes, err := io.ReadAll(result.Body)
			require.NoError(t, err)
			if tt.want.contentType == "application/json" {
				assert.JSONEq(t, tt.want.result, string(bodyBytes))
			} else {
				assert.Equal(t, tt.want.result, string(bodyBytes))
			}
		})
	}
}
