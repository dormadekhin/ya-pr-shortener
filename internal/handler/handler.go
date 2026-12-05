package handler

import (
	"fmt"
	"strings"
)

const ExpandPathParam = "id"
const maxCreateBodySize = 8192

type Shortener interface {
	Shorten(string) (string, error)
	GetURL(string) (string, bool)
}

type Handler struct {
	sh      Shortener
	baseURL string
}

func NewHandler(shortener Shortener, baseURL string) *Handler {
	return &Handler{
		sh:      shortener,
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

func (h *Handler) FormatURL(code string) string {
	return fmt.Sprintf("%s/%s", h.baseURL, code)
}
