package controller

import (
	"context"

	commonpb "github.com/stevin29-kv/personal-life-orchestrator/gen/common"
	habitpb "github.com/stevin29-kv/personal-life-orchestrator/gen/habit"
)

// HabitController handles gRPC requests for habit operations
type HabitController struct {
	habitpb.UnimplementedHabitServiceServer
	// TODO: Add service dependency
}

// NewHabitController creates a new HabitController instance
func NewHabitController() *HabitController {
	return &HabitController{}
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
