package service

import (
	"github.com/stevin29-kv/personal-life-orchestrator/services/habit-service/internal/repository"
)

// HabitServiceInterface defines the contract for habit service operations
type HabitServiceInterface interface {
	// TODO: Add service methods when implementing Phase 2
}

// HabitService contains business logic for habit operations
// Phase 1: Placeholder - will be implemented in Phase 2
type HabitService struct {
	repo repository.HabitRepositoryInterface
}

// NewHabitService creates a new habit service
func NewHabitService(repo repository.HabitRepositoryInterface) HabitServiceInterface {
	return &HabitService{
		repo: repo,
	}
}

// TODO: Implement business logic methods in Phase 2
