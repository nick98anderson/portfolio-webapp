package projects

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

func (h *handler) ListProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := h.service.ListProjects(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.Write(w, http.StatusOK, projects)
}

func (h *handler) GetProject(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		log.Println(err)
		http.Error(w, "invalid project id", http.StatusBadRequest)
		return
	}
	project, err := h.service.GetProject(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "project not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.Write(w, http.StatusOK, project)
}

func (h *handler) CreateProject(w http.ResponseWriter, r *http.Request) {

	var params repo.CreateProjectParams

	if err := json.Read(w, r, &params); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if params.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}
	//project, err := h.service.CreateProject(r.Context(), body)
	project, err := h.service.CreateProject(r.Context(), params)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusCreated, project)
}
