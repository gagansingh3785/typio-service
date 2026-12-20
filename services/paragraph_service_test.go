package services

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

type ParagraphServiceSuite struct {
	suite.Suite

	ctx           context.Context
	mockRepo      *mocks.Repository
	service       ParagraphService
	testParagraph *domain.Paragraph
}

func (s *ParagraphServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.mockRepo = &mocks.Repository{}
	s.service = NewParagraphService(s.mockRepo)
	s.testParagraph = &domain.Paragraph{
		Content: "This is a sample paragraph!",
	}
}

func (s *ParagraphServiceSuite) TestGetRandomParagraph_Success() {
	s.mockRepo.
		On("GetRandomParagraph", s.ctx).
		Return(s.testParagraph, nil).
		Once()

	paragraph, err := s.service.GetRandomParagraph(s.ctx)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), s.testParagraph, paragraph)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *ParagraphServiceSuite) TestGetRandomParagraph_NoParagraphs() {
	s.mockRepo.
		On("GetRandomParagraph", s.ctx).
		Return((*domain.Paragraph)(nil), sql.ErrNoRows).
		Once()

	paragraph, err := s.service.GetRandomParagraph(s.ctx)

	assert.Equal(s.T(), svcerrors.NoParagraphsFoundError, err)
	assert.Nil(s.T(), paragraph)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *ParagraphServiceSuite) TestGetRandomParagraph_Error() {
	expectedErr := errors.New("repo failed")
	s.mockRepo.
		On("GetRandomParagraph", s.ctx).
		Return((*domain.Paragraph)(nil), expectedErr).
		Once()

	paragraph, err := s.service.GetRandomParagraph(s.ctx)

	assert.Equal(s.T(), expectedErr, err)
	assert.Nil(s.T(), paragraph)
	s.mockRepo.AssertExpectations(s.T())
}

func TestParagraphServiceSuite(t *testing.T) {
	suite.Run(t, new(ParagraphServiceSuite))
}
