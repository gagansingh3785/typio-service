package services

import (
	"context"
	"errors"
	"testing"

	"github.com/gagansingh3785/typio-service/builders/mocks"
	"github.com/gagansingh3785/typio-service/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type ParagraphServiceSuite struct {
	suite.Suite

	ctx           context.Context
	mockBuilder   *mocks.ParagraphsBuilder
	service       ParagraphService
	testParagraph *domain.Paragraph
}

func (s *ParagraphServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.mockBuilder = &mocks.ParagraphsBuilder{}
	s.service = NewParagraphService(s.mockBuilder)
	s.testParagraph = &domain.Paragraph{
		Content: "This is a sample paragraph!",
	}
}

func (s *ParagraphServiceSuite) TestGetRandomParagraph_Success() {
	s.mockBuilder.
		On("GetRandomParagraph", s.ctx).
		Return(s.testParagraph, nil).
		Once()

	paragraph, err := s.service.GetRandomParagraph(s.ctx)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), s.testParagraph, paragraph)
	s.mockBuilder.AssertExpectations(s.T())
}

func (s *ParagraphServiceSuite) TestGetRandomParagraph_Error() {
	expectedErr := errors.New("builder failed")
	s.mockBuilder.
		On("GetRandomParagraph", s.ctx).
		Return((*domain.Paragraph)(nil), expectedErr).
		Once()

	paragraph, err := s.service.GetRandomParagraph(s.ctx)

	assert.Equal(s.T(), expectedErr, err)
	assert.Nil(s.T(), paragraph)
	s.mockBuilder.AssertExpectations(s.T())
}

func TestParagraphServiceSuite(t *testing.T) {
	suite.Run(t, new(ParagraphServiceSuite))
}
