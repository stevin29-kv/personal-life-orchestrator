package controller

import (
	"context"

	"go.uber.org/zap"
	"gorm.io/gorm"

	commonpb "github.com/stevin29-kv/personal-life-orchestrator/gen/common"
	habitpb "github.com/stevin29-kv/personal-life-orchestrator/gen/habit"
	"github.com/stevin29-kv/personal-life-orchestrator/services/habit-service/internal/repository"
	"github.com/stevin29-kv/personal-life-orchestrator/services/habit-service/internal/service"
)

// HabitController handles gRPC requests for habit operations
type HabitController struct {
	habitpb.UnimplementedHabitServiceServer
	habitService service.HabitServiceInterface
}

// NewHabitController creates a new HabitController instance
func NewHabitController(db *gorm.DB, logger *zap.Logger) *HabitController {
	repo := repository.NewHabitRepository(db, logger)
	habitService := service.NewHabitService(repo)

	return &HabitController{
		habitService: habitService,
	}
}

// CreateHabit creates a new habit
func (c *HabitController) CreateHabit(ctx context.Context, req *habitpb.CreateHabitRequest) (*habitpb.Habit, error) {
	// TODO: Implement business logic
	return &habitpb.Habit{
		Id:     "habit-123",
		UserId: req.UserId,
		Name:   req.Name,
		Effort: req.Effort,
	}, nil
}

// LogHabit logs a habit completion
func (c *HabitController) LogHabit(ctx context.Context, req *habitpb.LogHabitRequest) (*commonpb.Empty, error) {
	// TODO: Implement business logic
	return &commonpb.Empty{}, nil
}

// GetHabitStats retrieves habit statistics
func (c *HabitController) GetHabitStats(ctx context.Context, req *habitpb.GetHabitStatsRequest) (*habitpb.HabitStats, error) {
	// TODO: Implement business logic
	return &habitpb.HabitStats{
		HabitId:    "habit-123",
		CurrentStreak: 5,
		MissedDays:    2,
	}, nil
}
