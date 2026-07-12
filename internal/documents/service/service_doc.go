package service

import (
	"cmd/internal/documents/models"
	"cmd/internal/documents/repo"
	"context"
)

type Service struct {
	Repo *repo.Storage
}

func NewService(r *repo.Storage) *Service {
	return &Service{Repo: r}
}

func (s *Service) GetAllDocuments(ctx context.Context, roleID, viewerID int) ([]models.Document, error) {
	docsPtr, err := s.Repo.GetAllDocuments(ctx, roleID, viewerID)
	if err != nil {
		return nil, err
	}
	docs := make([]models.Document, len(docsPtr))
	for i := range docsPtr {
		docs[i] = *docsPtr[i]
	}

	return docs, nil
}

func (s *Service) GetDocumentByID(ctx context.Context, id, roleID, viewerID int) (*models.Document, error) {
	return s.Repo.GetDocumentByID(ctx, id, roleID, viewerID)
}

func (s *Service) CreateDocument(ctx context.Context, doc *models.Document) error {
	return s.Repo.Create(ctx, doc)
}

func (s *Service) DeleteDocument(ctx context.Context, id, roleID, viewerID int) error {
	if _, err := s.Repo.GetDocumentByID(ctx, id, roleID, viewerID); err != nil {
		return err
	}
	return s.Repo.Delete(ctx, id)
}
