package builders

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gagansingh3785/typio-service/domain"
	svcerrors "github.com/gagansingh3785/typio-service/errors"
	"github.com/gagansingh3785/typio-service/repository"
)

type ParagraphResponseAsync struct {
	Paragraph *domain.Paragraph
	Error     error
}

type ParagraphsBuilder interface {
	GetRandomParagraph(ctx context.Context) (*domain.Paragraph, error)
}

type paragraphsBuilder struct {
	paragraphsRepo repository.Repository
}

func NewParagraphsBuilder(paragraphsRepo repository.Repository) ParagraphsBuilder {
	return &paragraphsBuilder{
		paragraphsRepo: paragraphsRepo,
	}
}

func (b *paragraphsBuilder) GetRandomParagraph(ctx context.Context) (*domain.Paragraph, error) {
	paragraph, err := b.paragraphsRepo.GetRandomParagraph(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = svcerrors.NoParagraphsFoundError
		}

		return nil, err
	}

	return paragraph, nil
}
