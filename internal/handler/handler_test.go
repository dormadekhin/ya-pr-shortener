package handler

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const testBaseURL = "http://localhost:8080"

type stubCreateShortener struct {
	code string
	err  error
}

func (s *stubCreateShortener) Shorten(_ string) (string, error) {
	return s.code, s.err
}

func (s *stubCreateShortener) GetURL(_ string) (string, bool) {
	return "", true
}

func TestHandler_FormatURL(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		code    string
		want    string
	}{
		{
			name:    "base url without slash",
			baseURL: "http://localhost:8080",
			code:    "vhgt1Rnh",
			want:    "http://localhost:8080/vhgt1Rnh",
		},
		{
			name:    "base url with one slash",
			baseURL: "http://localhost:8080/",
			code:    "vhgt1Rnh",
			want:    "http://localhost:8080/vhgt1Rnh",
		},
		{
			name:    "base url with multiple slashes",
			baseURL: "http://localhost:8080//",
			code:    "vhgt1Rnh",
			want:    "http://localhost:8080/vhgt1Rnh",
		},
		{
			name:    "base url with path",
			baseURL: "http://localhost:8080/s",
			code:    "vhgt1Rnh",
			want:    "http://localhost:8080/s/vhgt1Rnh",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(nil, tt.baseURL)
			assert.Equal(t, tt.want, h.FormatURL(tt.code))
		})
	}
}
