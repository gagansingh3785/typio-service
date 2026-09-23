package response

import (
	"net/http"
	"testing"

	"github.com/gagansingh3785/typio-service/domain"
	"github.com/stretchr/testify/suite"
)

type CreateRoomV1ResponseSuite struct {
	suite.Suite
}

func TestCreateRoomV1ResponseSuite(t *testing.T) {
	suite.Run(t, new(CreateRoomV1ResponseSuite))
}

func (s *CreateRoomV1ResponseSuite) TestNewCreateRoomV1Response() {
	room := &domain.Room{
		UUID: "11111111-1111-1111-1111-111111111111",
	}

	resp := NewCreateRoomV1Response(room)

	s.NotNil(resp)
	s.Equal(room.UUID, resp.UUID)
}

func (s *CreateRoomV1ResponseSuite) TestGetStatus() {
	resp := NewCreateRoomV1Response(&domain.Room{})

	s.Equal(http.StatusOK, resp.GetStatus())
}
