package router

import (
	"compress/gzip"
	"errors"
	"io"
	"mime"
	"net/http"
	"slices"
	"strings"
)

var compressedTypes = []string{"application/json", "text/html"}
var errInvalidGzipBody = errors.New("invalid gzip body")

type compressWriter struct {
	http.ResponseWriter
	gw          *gzip.Writer
	wroteHeader bool
}

func (cw *compressWriter) Write(b []byte) (int, error) {
	if !cw.wroteHeader {
		cw.WriteHeader(http.StatusOK)
	}
	if cw.gw != nil {
		return cw.gw.Write(b)
	}
	return cw.ResponseWriter.Write(b)
}

func (cw *compressWriter) WriteHeader(statusCode int) {
	if !cw.wroteHeader {
		ct, _, _ := mime.ParseMediaType(cw.Header().Get("Content-Type"))
		cw.wroteHeader = true
		if slices.Contains(compressedTypes, ct) {
			cw.gw = gzip.NewWriter(cw.ResponseWriter)
			cw.Header().Set("Content-Encoding", "gzip")
		}
	}
	cw.ResponseWriter.WriteHeader(statusCode)
}

func (cw *compressWriter) Close() error {
	if cw.gw != nil {
		return cw.gw.Close()
	}
	return nil
}

func newCompressWriter(w http.ResponseWriter) *compressWriter {
	return &compressWriter{
		ResponseWriter: w,
	}
}

type compressReader struct {
	rc io.ReadCloser
	zr *gzip.Reader
}

func newCompressReader(r io.ReadCloser) (*compressReader, error) {
	zr, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}

	return &compressReader{
		rc: r,
		zr: zr,
	}, nil
}

func (c *compressReader) Read(p []byte) (n int, err error) {
	return c.zr.Read(p)
}

func (c *compressReader) Close() error {
	crErr := c.rc.Close()
	zrErr := c.zr.Close()
	return errors.Join(crErr, zrErr)
}

func withGzip(next http.Handler) http.Handler {
	compressFn := func(w http.ResponseWriter, r *http.Request) {
		ow := w
		acceptEncoding := r.Header.Get("Accept-Encoding")
		supportsGzip := strings.Contains(acceptEncoding, "gzip")
		if supportsGzip {
			cw := newCompressWriter(w)
			defer cw.Close()
			ow = cw
		}

		contentEncoding := r.Header.Get("Content-Encoding")
		sendsGzip := strings.Contains(contentEncoding, "gzip")
		if sendsGzip {
			cr, err := newCompressReader(r.Body)
			if err != nil {
				http.Error(w, errInvalidGzipBody.Error(), http.StatusBadRequest)
				return
			}
			r.Body = cr
			defer cr.Close()
		}

		next.ServeHTTP(ow, r)
	}
	return http.HandlerFunc(compressFn)
}
