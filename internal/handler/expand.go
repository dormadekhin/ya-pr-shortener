package handler

import (
	"net/http"
)

func (h *Handler) Expand(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue(ExpandPathParam)
	url, ok := h.sh.GetURL(id)
	if !ok {
		http.Error(w, "short code not found", http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}
