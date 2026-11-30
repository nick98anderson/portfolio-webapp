package media

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	repo "github.com/nick98anderson/portfolio-webapp/backend/internal/db/sqlc"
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
	media, err := h.service.ListMedia(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.Write(w, http.StatusOK, media)
}

func (h *handler) GetMedia(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		log.Println(err)
		http.Error(w, "invalid media id", http.StatusBadRequest)
		return
	}
	media, err := h.service.GetMedia(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "media not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.Write(w, http.StatusOK, media)
}

func (h *handler) CreateMedia(w http.ResponseWriter, r *http.Request) {

	var params repo.CreateMediaParams

	if err := json.Read(w, r, &params); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if params.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}
	media, err := h.service.CreateMedia(r.Context(), params)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusCreated, media)
}
