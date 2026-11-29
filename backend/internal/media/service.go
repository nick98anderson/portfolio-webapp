package media

import "context"

type Service interface {
	ListMedia(ctx context.Context) error
}

type svc struct {
	//repo
}

func NewService() Service {
	return &svc{}
}

func (s *svc) ListMedia(ctx context.Context) error {
	return nil
}
