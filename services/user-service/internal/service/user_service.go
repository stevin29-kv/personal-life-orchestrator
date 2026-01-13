package service

import (
	"time"

	"github.com/google/uuid"
	"github.com/stevin29-kv/personal-life-orchestrator/services/user-service/internal/model"
	"github.com/stevin29-kv/personal-life-orchestrator/services/user-service/internal/repository"
)

// UserService contains business logic for user operations
type UserService struct {
	repo repository.UserRepositoryInterface
}

// NewUserService creates a new user service
func NewUserService(repo repository.UserRepositoryInterface) UserServiceInterface {
	return &UserService{
		repo: repo,
	}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(email, timezone string) (*model.User, error) {
	// Validate inputs
	if email == "" {
		return nil, ErrInvalidEmail
	}
	if timezone == "" {
		timezone = "UTC"
	}

	user := &model.User{
		ID:        uuid.New().String(),
		Email:     email,
		Timezone:  timezone,
		CreatedAt: time.Now(),
	}

	if err := s.repo.CreateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}

// GetUser retrieves a user by ID
func (s *UserService) GetUser(id string) (*model.User, error) {
	return s.repo.GetUser(id)
}

// GetPreferences retrieves user preferences
func (s *UserService) GetPreferences(userID string) (*model.UserPreferences, error) {
	return s.repo.GetPreferences(userID)
}

// Errors
var (
	ErrInvalidEmail = &ServiceError{Message: "email is required"}
)

type ServiceError struct {
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}
