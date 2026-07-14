package handler

import "net/http"

type HealthcheckHandler struct {
}

func NewHealthcheckHandler() *HealthcheckHandler {
	return &HealthcheckHandler{}
}

func (h *HealthcheckHandler) Handle(w http.ResponseWriter, r *http.Request) {

	w.WriteHeader(http.StatusOK)
}
