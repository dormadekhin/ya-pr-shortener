package router

import (
	"fmt"
	"net/http"
	"shortener/internal/handler"

	"github.com/go-chi/chi/v5"
)

type Handler interface {
	Create(http.ResponseWriter, *http.Request)
	Expand(http.ResponseWriter, *http.Request)
	Fallback(http.ResponseWriter, *http.Request)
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

func (d *Dispatcher) MountHandlers() {
	d.Mux.With(allowContentType("text/plain")).Post("/", d.handler.Create)
	d.Mux.Get(fmt.Sprintf("/{%s}", handler.ExpandPathParam), d.handler.Expand)
	d.Mux.MethodNotAllowed(d.handler.Fallback)
	d.Mux.NotFound(d.handler.Fallback)
}
