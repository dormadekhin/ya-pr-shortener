package router

import (
	"fmt"
	"net/http"
	"shortener/internal/handler"
	"shortener/internal/model"

	"github.com/go-chi/chi/v5"
)

const maxCreateBodySize = 8192

type Handler interface {
	Create(http.ResponseWriter, *http.Request)
	CreateAPI(http.ResponseWriter, *http.Request)
	Expand(http.ResponseWriter, *http.Request)
	Fallback(http.ResponseWriter, *http.Request)
}

type Logger interface {
	Log(model.RequestLog)
}

type Dispatcher struct {
	Mux     *chi.Mux
	handler Handler
}

func NewDispatcher(h Handler) *Dispatcher {
	d := &Dispatcher{handler: h}
	d.Mux = chi.NewRouter()
	return d
}

func (d *Dispatcher) MountHandlers(logger Logger) {
	d.Mux.Use(withLogging(logger))

	d.Mux.Use(withGzip)

	d.Mux.
		With(allowContentType("application/json")).
		With(limitBodySize(maxCreateBodySize)).
		Post("/api/shorten", d.handler.CreateAPI)

	d.Mux.
		With(allowContentType("text/plain")).
		With(limitBodySize(maxCreateBodySize)).
		Post("/", d.handler.Create)

	d.Mux.Get(fmt.Sprintf("/{%s}", handler.ExpandPathParam), d.handler.Expand)

	d.Mux.MethodNotAllowed(d.handler.Fallback)

	d.Mux.NotFound(d.handler.Fallback)
}
