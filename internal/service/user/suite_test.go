package user

import (
	"testing"

	repositoryMocks "backend/internal/repository/mocks"
	"github.com/stretchr/testify/suite"
)

type ServiceSuite struct {
	suite.Suite
	userRepository *repositoryMocks.MockUserRepository
	service        *Service
}

func (s *ServiceSuite) SetupTest() {
	s.userRepository = repositoryMocks.NewMockUserRepository(s.T())
	s.service = NewService(s.userRepository)
}

func (s *ServiceSuite) TearDownTest() {
}

func TestServiceIntegration(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}
