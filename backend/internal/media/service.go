package media

import (
	"context"

	repo "github.com/nick98anderson/portfolio-webapp/backend/internal/db/sqlc"
)

type Service interface {
	ListMedia(ctx context.Context) ([]repo.Media, error)
	GetMedia(ctx context.Context, id int64) (repo.Media, error)
	CreateMedia(ctx context.Context, arg repo.CreateMediaParams) (repo.Media, error)
}

type svc struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{
		repo: repo,
	}
}

func (s *svc) GetMedia(ctx context.Context, id int64) (repo.Media, error) {
	return s.repo.GetMedia(ctx, id)
}

func (s *svc) ListMedia(ctx context.Context) ([]repo.Media, error) {
	media, err := s.repo.ListMedia(ctx)
	return media, err
}

func (s *svc) CreateMedia(ctx context.Context, arg repo.CreateMediaParams) (repo.Media, error) {
	return s.repo.CreateMedia(ctx, arg)
}
