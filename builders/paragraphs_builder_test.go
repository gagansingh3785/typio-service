package builders

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/gagansingh3785/typio-service/domain"
	svcerrors "github.com/gagansingh3785/typio-service/errors"
	"github.com/gagansingh3785/typio-service/repository/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type ParagraphsBuilderSuite struct {
	suite.Suite

	ctx context.Context

	mockRepo      *mocks.Repository
	builder       ParagraphsBuilder
	testParagraph *domain.Paragraph
}

func (s *ParagraphsBuilderSuite) SetupTest() {
	s.ctx = context.Background()
	s.mockRepo = &mocks.Repository{}
	s.builder = NewParagraphsBuilder(s.mockRepo)
	s.testParagraph = &domain.Paragraph{
		Content: "Hello world!",
	}
}

func (s *ParagraphsBuilderSuite) TestGetRandomParagraphSuccess() {
	s.mockRepo.
		On("GetRandomParagraph", s.ctx).
		Return(s.testParagraph, nil).
		Once()

	paragraph, err := s.builder.GetRandomParagraph(s.ctx)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), s.testParagraph, paragraph)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *ParagraphsBuilderSuite) TestGetRandomParagraphError() {
	mockErr := errors.New("repo error")
	s.mockRepo.
		On("GetRandomParagraph", s.ctx).
		Return((*domain.Paragraph)(nil), mockErr).
		Once()

	paragraph, err := s.builder.GetRandomParagraph(s.ctx)

	assert.Equal(s.T(), mockErr, err)
	assert.Nil(s.T(), paragraph)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *ParagraphsBuilderSuite) TestGetRandomParagraphNoParagraphs() {
	s.mockRepo.
		On("GetRandomParagraph", s.ctx).
		Return((*domain.Paragraph)(nil), sql.ErrNoRows).
		Once()

	paragraph, err := s.builder.GetRandomParagraph(s.ctx)

	assert.Equal(s.T(), svcerrors.NoParagraphsFoundError, err)
	assert.Nil(s.T(), paragraph)
	s.mockRepo.AssertExpectations(s.T())
}

func TestParagraphsBuilderSuite(t *testing.T) {
	suite.Run(t, new(ParagraphsBuilderSuite))
}
