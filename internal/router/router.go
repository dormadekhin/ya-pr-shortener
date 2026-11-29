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

type MyRouter struct {
	Router  *chi.Mux
	handler Handler
}

func NewRouter(h Handler) *MyRouter {
	s := &MyRouter{handler: h}
	s.Router = chi.NewRouter()
	return s
}

func (s *MyRouter) MountHandlers() {
	s.Router.With(allowContentType("text/plain")).Post("/", s.handler.Create)
	s.Router.Get(fmt.Sprintf("/{%s}", handler.ExpandPathParam), s.handler.Expand)
	s.Router.MethodNotAllowed(s.handler.Fallback)
	s.Router.NotFound(s.handler.Fallback)
}
