package projects

import (
	stdjson "encoding/json"
	"log"
	"net/http"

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

func (h *handler) CreateProject(w http.ResponseWriter, r *http.Request) {

	body := r.Body
	decoder := stdjson.NewDecoder(body)
	params := repo.CreateProjectParams{
		Title:       "",
		Description: "",
		Status:      "",
	}
	err := decoder.Decode(&params)
	if err != nil {
		log.Println(err)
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
