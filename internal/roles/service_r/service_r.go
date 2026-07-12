package service_r

import (
	"cmd/internal/roles/models_r"
	"cmd/internal/roles/repo_r"
	"context"
)

type RoleService struct {
	repo *repo_r.RoleStorage
}

func NewRoleService(r *repo_r.RoleStorage) *RoleService {
	return &RoleService{repo: r}
}

func (s *RoleService) GetAll(ctx context.Context) ([]models_r.Role, error) {
	return s.repo.GetAll(ctx)
}
