package repository

import "github.com/stevin29-kv/personal-life-orchestrator/services/user-service/internal/model"

// UserRepositoryInterface defines the contract for user repository operations
type UserRepositoryInterface interface {
	CreateUser(user *model.User) error
	GetUser(id string) (*model.User, error)
	GetUserByEmail(email string) (*model.User, error)
	SavePreferences(prefs *model.UserPreferences) error
	GetPreferences(userID string) (*model.UserPreferences, error)
}
