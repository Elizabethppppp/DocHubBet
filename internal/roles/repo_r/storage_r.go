package repo_r

import (
	"cmd/internal/roles/models_r"
	"context"
	"database/sql"
	"fmt"
)

type RoleStorage struct {
	DB *sql.DB
}

func NewRoleStorage(db *sql.DB) *RoleStorage {
	return &RoleStorage{DB: db}
}

// 1. Получить все роли
func (s *RoleStorage) GetAll(ctx context.Context) ([]models_r.Role, error) {
	const query = `SELECT id, name FROM roles ORDER BY id`

	rows, err := s.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("db query error: %w", err)
	}
	defer rows.Close()

	var roles []models_r.Role
	for rows.Next() {
		var r models_r.Role
		if err := rows.Scan(&r.ID, &r.Name); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		roles = append(roles, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return roles, nil
}
