package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gagansingh3785/typio-service/domain"
	svcerrors "github.com/gagansingh3785/typio-service/errors"
	"github.com/gagansingh3785/typio-service/repository"
)

type ParagraphService interface {
	GetRandomParagraph(ctx context.Context) (*domain.Paragraph, error)
}

type paragraphService struct {
	paragraphRepository repository.Repository
}

func NewParagraphService(paragraphRepository repository.Repository) ParagraphService {
	return &paragraphService{
		paragraphRepository: paragraphRepository,
	}
}

func (s *paragraphService) GetRandomParagraph(ctx context.Context) (*domain.Paragraph, error) {
	paragraph, err := s.paragraphRepository.GetRandomParagraph(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, svcerrors.NoParagraphsFoundError
		}
		return nil, err
	}

	return paragraph, nil
}
