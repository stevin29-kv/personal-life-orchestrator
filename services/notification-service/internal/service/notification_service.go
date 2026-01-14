package service

import (
	"github.com/stevin29-kv/personal-life-orchestrator/services/notification-service/internal/repository"
)

// NotificationServiceInterface defines the contract for notification service operations
type NotificationServiceInterface interface {
	// TODO: Add service methods when implementing Phase 2
}

// NotificationService contains business logic for notification operations
// Phase 1: Placeholder - will be implemented in Phase 2
type NotificationService struct {
	repo repository.NotificationRepositoryInterface
}

// NewNotificationService creates a new notification service
func NewNotificationService(repo repository.NotificationRepositoryInterface) NotificationServiceInterface {
	return &NotificationService{
		repo: repo,
	}
}

// TODO: Implement business logic methods in Phase 2
