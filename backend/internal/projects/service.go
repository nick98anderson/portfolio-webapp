package projects

import (
	"context"

	repo "github.com/nick98anderson/portfolio-webapp/backend/internal/db/sqlc"
)

type Service interface {
	ListProjects(ctx context.Context) ([]repo.Project, error)
	GetProject(ctx context.Context, id int64) (repo.Project, error)
	CreateProject(ctx context.Context, arg repo.CreateProjectParams) (repo.Project, error)
}

type svc struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{repo: repo}
}

func (s *svc) ListProjects(ctx context.Context) ([]repo.Project, error) {
	return s.repo.ListProjects(ctx)
}

func (s *svc) CreateProject(ctx context.Context, arg repo.CreateProjectParams) (repo.Project, error) {
	return s.repo.CreateProject(ctx, arg)
}

func (s *svc) GetProject(ctx context.Context, id int64) (repo.Project, error) {
	return s.repo.GetProject(ctx, id)
}
