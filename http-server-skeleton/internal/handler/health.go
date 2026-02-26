package handler

import (
	"net/http"

	"http-server-skeleton/internal/httpjson"
)

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	_ = httpjson.WriteJSON(w, http.StatusOK, httpjson.Envelope{
		"status": "ok",
	})
}
