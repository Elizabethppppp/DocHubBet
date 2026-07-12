package service_v

import (
	"cmd/internal/views/models_v"
	"cmd/internal/views/repo_v"
	"context"
)

type ViewService struct {
	repo *repo_v.ViewStorage
}

func NewViewService(r *repo_v.ViewStorage) *ViewService {
	return &ViewService{repo: r}
}

func (s *ViewService) AddView(ctx context.Context, userID, docID int) error {
	return s.repo.AddView(ctx, userID, docID)
}

func (s *ViewService) CountViews(ctx context.Context, docID int) (int, error) {
	return s.repo.CountViews(ctx, docID)
}

// ВОТ ТАК — ИСПОЛЬЗУЕМ models_v.Viewer
func (s *ViewService) GetViewers(ctx context.Context, docID int) ([]models_v.Viewer, error) {
	return s.repo.GetViewers(ctx, docID)
}
