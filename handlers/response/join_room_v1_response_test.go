package response

import (
	"net/http"
	"testing"

	"github.com/gagansingh3785/typio-service/domain"
	"github.com/stretchr/testify/suite"
)

type JoinRoomV1ResponseSuite struct {
	suite.Suite
}

func TestJoinRoomV1ResponseSuite(t *testing.T) {
	suite.Run(t, new(JoinRoomV1ResponseSuite))
}

func (s *JoinRoomV1ResponseSuite) TestNewJoinRoomV1Response() {
	player := &domain.Player{Username: "bob", Token: "bob-token"}

	resp := NewJoinRoomV1Response(player)

	s.NotNil(resp)
	s.Equal("bob-token", resp.Token)
}

func (s *JoinRoomV1ResponseSuite) TestGetStatus() {
	resp := NewJoinRoomV1Response(&domain.Player{})

	s.Equal(http.StatusOK, resp.GetStatus())
}
