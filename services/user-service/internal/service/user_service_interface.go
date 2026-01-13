package service

import "github.com/stevin29-kv/personal-life-orchestrator/services/user-service/internal/model"

// UserServiceInterface defines the contract for user service operations
type UserServiceInterface interface {
	CreateUser(email, timezone string) (*model.User, error)
	GetUser(id string) (*model.User, error)
	GetPreferences(userID string) (*model.UserPreferences, error)
}
