package media

import (
	"log"
	"net/http"

	"github.com/nick98anderson/portfolio-webapp/backend/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListMedia(w http.ResponseWriter, r *http.Request) {
	// 1. call the service -> listMedia
	// 2. Return JSON in an HTTP Response
	err := h.service.ListMedia(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	media := struct {
		Media []string `json:"media"`
	}{}

	json.Write(w, http.StatusOK, media)

}
