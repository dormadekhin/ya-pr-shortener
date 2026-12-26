package handler

import (
	"encoding/json/v2"
	"errors"
	"log"
	"net/http"
	"shortener/internal/model"
	"shortener/internal/service"
)

var (
	errEmptyURL = errors.New("'url' is empty or not found")
)

func (h *Handler) CreateAPI(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var body model.APIRequest
	if err := json.UnmarshalRead(r.Body, &body); err != nil {
		http.Error(w, errReadBody.Error(), http.StatusBadRequest)
		return
	}

	if len(body.URL) < 1 {
		http.Error(w, errEmptyURL.Error(), http.StatusBadRequest)
		return
	}

	code, err := h.sh.Shorten(body.URL)
	if err != nil {
		if errors.Is(err, service.ErrInvalidURL) {
			http.Error(w, service.ErrInvalidURL.Error(), http.StatusBadRequest)
			return
		}
		log.Printf("error shortening url: %v", err)
		http.Error(w, "internal error", http.StatusBadRequest)
		return
	}

	rs := model.APIResult{Result: h.FormatURL(code)}
	resultBytes, err := json.Marshal(&rs)
	if err != nil {
		log.Printf("error marshal write: %v", err)
		http.Error(w, "internal error", http.StatusBadRequest)
		return
	}

	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(resultBytes)
}
